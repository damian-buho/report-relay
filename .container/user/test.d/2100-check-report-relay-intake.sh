#!/usr/bin/env bash

# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT

set -eou pipefail

# shellcheck source=/dev/null
. b19-i18n

REPORT_RELAY_URL="http://localhost:${REPORT_RELAY_HTTP_PORT}"
ADMIN_URL="http://localhost:${REPORT_RELAY_ADMIN_PORT}"
CSP_BODY='{"csp-report":{"document-uri":"https://beta.example.com/","violated-directive":"script-src","blocked-uri":"https://evil.example/x.js","effective-directive":"script-src","original-policy":"default-src '"'"'self'"'"'"}}'
REPORTING_BODY='[{"type":"csp-violation","age":5,"url":"https://beta.example.com/","body":{"documentURL":"https://beta.example.com/","effectiveDirective":"script-src","blockedURL":"https://evil.example/x.js"}}]'
TLSRPT_BODY='{"organization-name":"example.net","contact-info":"tls-reports@example.net","report-id":"2026-09-25T00:00:00Z","result-type":"aggregate","failure-info":{"result-type":"cancelled"}}'

fail() {
  echo "FATAL: $1" >&2
  exit 1
}

curl -sf "${ADMIN_URL}/healthz" > /dev/null || fail "healthz not answering on ${ADMIN_URL}"
curl -sf "${ADMIN_URL}/readyz" > /dev/null || fail "readyz not answering on ${ADMIN_URL}"

# healthcheck.d exports _e/_p into its checks, so a direct run of the script needs them exported too
export -f _e _p
if ! bash "${B19_HEALTH_PATH:-/healthcheck.d}/1100-check-report-relay-health.sh" 2>&1; then
  fail "the image healthcheck script failed while the admin API is ready"
fi

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/csp-report' --data "${CSP_BODY}")
[ "${code}" = "204" ] || fail "legacy CSP report answered ${code}, expected 204"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/reports+json' --data "${REPORTING_BODY}")
[ "${code}" = "204" ] || fail "Reporting API batch answered ${code}, expected 204"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/tlsrpt+json' --data "${TLSRPT_BODY}")
[ "${code}" = "204" ] || fail "TLS-RPT report answered ${code}, expected 204"

gzip -c <<< "${TLSRPT_BODY}" | curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/tlsrpt+gzip' -H 'Content-Encoding: gzip' --data-binary @- > "${B19_TEMP_PATH}/gz.code"
[ "$(cat "${B19_TEMP_PATH}/gz.code")" = "204" ] || fail "gzipped TLS-RPT report was not accepted"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: text/plain' --data 'not a report')
[ "${code}" = "415" ] || fail "unknown content type answered ${code}, expected 415"

code=$(curl -s -o /dev/null -w '%{http_code}' -X OPTIONS "${REPORT_RELAY_URL}/" \
  -H 'Origin: https://beta.example.com' -H 'Access-Control-Request-Method: POST' -H 'Access-Control-Request-Headers: content-type')
[ "${code}" = "204" ] || fail "CORS preflight answered ${code}, expected 204"

echo "Report Relay intake answered every wire format and every guard"

# ── End to end: the record must survive the real collector and the real store ──
#
# The point is not that the intake accepts the report — 2100 proved that — but
# that the RECORD lands in Loki with the labels the fleet's queries rely on. A
# record that arrives unlabelled is a silent failure for every dashboard, so the
# assertion is on the labels, not merely on a line existing.

# Skip the Loki half when no OTLP endpoint is set, as the service then writes to stdout
if [ -z "${OTEL_EXPORTER_OTLP_ENDPOINT:-}${OTEL_EXPORTER_OTLP_LOGS_ENDPOINT:-}" ]; then
  b19-log warn "E2E" "$(_p "OTLP endpoint unset (OTEL_EXPORTER_OTLP_ENDPOINT=%s), skipping the Loki check" "${OTEL_EXPORTER_OTLP_ENDPOINT:-}")"
  exit 0
fi

LOKI_URL="http://${O9S_LOKI_HOST:-o9s-loki}:${O9S_LOKI_PORT:-8080}"
TENANT="${O9S_LOKI_TENANT_ID:-o9s}"
MARKER="probe-$(date +%s%N)"
E2E_BODY='{"csp-report":{"document-uri":"https://beta.example.com/'"$MARKER"'","violated-directive":"script-src","blocked-uri":"https://evil.example/x.js","effective-directive":"script-src"}}'

# await_marker polls Loki for one marker and says how long it took. The
# exporter batches on an interval, so the line is not there the instant the
# intake answered. The window is epoch NANOSECONDS: a relative "0s" is
# rejected by this Loki.
await_marker() {
  local marker="$1" attempt response
  START=$(( ($(date +%s) - 600) * 1000000000 ))
  for attempt in $(seq 1 30); do
    # A poll that times out is a poll that found nothing yet, not a reason to
    # abort: the exporter and the collector are both still batching.
    response=$(curl -s -m 10 -H "X-Scope-OrgID: ${TENANT}" \
      -G "${LOKI_URL}/loki/api/v1/query_range" \
      --data-urlencode "query={service_name=\"report-relay\"} |= \"${marker}\"" \
      --data-urlencode "start=${START}" || true)
    if grep -q "${marker}" <<<"${response}"; then
      b19-log good "E2E" "$(_p "marker %s reached Loki after %s attempt(s)" "${marker}" "${attempt}")"
      return 0
    fi
    b19-log info "E2E" "$(_p "marker %s not in Loki yet, attempt %s of 30" "${marker}" "${attempt}")"
    sleep 1
  done
  return 1
}

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/csp-report' --data "${E2E_BODY}")
[ "${code}" = "204" ] || fail "end-to-end probe answered ${code}, expected 204"

await_marker "${MARKER}" || fail "the report never reached Loki under marker ${MARKER} after 30 attempts"

# The label contract, proved the way an operator uses it: the report type must
# be SELECTABLE. event.name is only a Loki label because the record carries it
# as an attribute — the first-class OTLP field of the same name is invisible to
# the collector's label promotion, and a type no query can select is a report
# nobody ever reads.
LABELLED=$(curl -s -m 10 -H "X-Scope-OrgID: ${TENANT}" \
  -G "${LOKI_URL}/loki/api/v1/query_range" \
  --data-urlencode "query={service_name=\"report-relay\", event_name=\"csp-violation\", event_domain=\"browser\"} |= \"${MARKER}\"" \
  --data-urlencode "start=${START}" || true)
grep -q "${MARKER}" <<<"${LABELLED}" \
  || fail "the line landed but is not selectable by {event_name, event_domain}; a query for the report type would return nothing"

echo "Report Relay record reached Loki labelled as the fleet queries expect"

# ── End to end, the clipped value: a result type past the clip ──
#
# The label charset refuses this type, so the raw value rides the log body and
# the clip shortens it at a rune boundary. A byte-count cut would emit half a
# rune inside an OTLP string, and a collector entitled to valid UTF-8 may
# refuse the whole export, so the marker not arriving is the failure here.

UTF8_MARKER="${MARKER}-utf8"
UTF8_TYPE="${UTF8_MARKER}u$(printf '€%.0s' $(seq 1 100))"
UTF8_BODY='{"organization-name":"example.net","report-id":"utf8","result-type":"'"${UTF8_TYPE}"'","failure-info":{"result-type":"'"${UTF8_TYPE}"'"}}'
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/tlsrpt+json' --data "${UTF8_BODY}")
[ "${code}" = "204" ] || fail "non-ASCII result type answered ${code}, expected 204"

await_marker "${UTF8_MARKER}" || fail "the clipped non-ASCII result type never reached Loki under marker ${UTF8_MARKER} after 30 attempts"

echo "Report Relay clipped value survived the real collector into Loki"



# ── End to end, a typo report: the content domain is promoted like the browser one ──

TYPO_MARKER="${MARKER}-typo"
TYPO_BODY='[{"type":"typo","age":0,"url":"https://beta.example.com/","body":{"selection":"'"${TYPO_MARKER}"'","prefix":"a","suffix":"b","lang":"uk"}}]'
code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/reports+json' --data "${TYPO_BODY}")
[ "${code}" = "204" ] || fail "typo report answered ${code}, expected 204"

await_marker "${TYPO_MARKER}" || fail "the typo report never reached Loki under marker ${TYPO_MARKER} after 30 attempts"

TYPO_LABELLED=$(curl -s -m 10 -H "X-Scope-OrgID: ${TENANT}" \
  -G "${LOKI_URL}/loki/api/v1/query_range" \
  --data-urlencode "query={service_name=\"report-relay\", event_name=\"typo\", event_domain=\"content\"} |= \"${TYPO_MARKER}\"" \
  --data-urlencode "start=${START}" || true)
grep -q "${TYPO_MARKER}" <<<"${TYPO_LABELLED}" \
  || fail "the typo line landed but is not selectable by {event_name=\"typo\", event_domain=\"content\"}"

echo "Report Relay typo record reached Loki labelled as content/typo"

# ── End to end, a 20-report batch: one marker per report, so a dropped tail or a repeated report fails the count below ──

BATCH_REPORTS=""
for i in $(seq -w 1 20); do
  printf -v batch_report '{"type":"deprecation","age":%s,"url":"https://beta.example.com/","body":{"id":"websql","message":"%s"}}' "$((10#${i}))" "${MARKER}-b${i}"
  BATCH_REPORTS+="${batch_report},"
done
BATCH_BODY="[${BATCH_REPORTS%,}]"

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "${REPORT_RELAY_URL}/" \
  -H 'Content-Type: application/reports+json' --data "${BATCH_BODY}")
[ "${code}" = "204" ] || fail "the 20-report batch answered ${code}, expected 204"

# One awaited marker proves the exporter flushed; the query below then proves every marker landed.
await_marker "${MARKER}-b01" || fail "the 20-report batch never reached Loki under its first marker after 30 attempts"

BATCH_LABELLED=$(curl -s -m 10 -H "X-Scope-OrgID: ${TENANT}" \
  -G "${LOKI_URL}/loki/api/v1/query_range" \
  --data-urlencode "query={service_name=\"report-relay\", event_name=\"deprecation\"} |= \"${MARKER}-b\"" \
  --data-urlencode "start=${START}" || true)
for i in $(seq -w 1 20); do
  grep -q "${MARKER}-b${i}" <<<"${BATCH_LABELLED}" \
    || fail "report ${i} of the 20-report batch is missing from Loki under marker ${MARKER}-b${i}"
done

echo "Report Relay 20-report batch reached Loki with every marker and the deprecation label"
