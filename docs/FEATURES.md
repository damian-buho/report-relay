<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT
-->

[Español](es/FEATURES.md) · [Українська](uk/FEATURES.md)

# Features

## Project Features

### A slow collector never slows a browser

- The intake answers as soon as a report is validated and queued, never after the export, so a stalled collector costs reports rather than page loads.
- The export queue is bounded: a full queue drops and counts instead of growing without limit.
- Exports retry with exponential backoff and jitter under a total deadline, so a dead collector delays shutdown by a bounded amount and no more.
- A graceful shutdown drains the queue within a configured deadline; `/healthz` and `/readyz` sit on a separate admin port from the public intake.

### CAA IODEF incident reports

- Accepts RFC 7970 IODEF incident reports, the kind certification authorities send to a CAA `iodef` address, as XML on `application/iodef+xml`, `application/xml` or `text/xml`.
- One incident becomes one record in the `cert` domain, keyed by its incident identifier.
- XML bodies with DTD declarations are refused, and the depth and size limits apply to XML as they do to JSON.

### Cross-Origin-Embedder-Policy reports

- Accepts `coep` reports, enforced and report-only alike, one record per report.
- The `coep` and `coep-violation` spellings browsers have used are folded into one type, so a query never has to know which one was sent.

### Dropped into an OpenTelemetry setup unchanged

- Configuration is environment-first under `REPORT_RELAY_*`, and the exporter reads the standard `OTEL_EXPORTER_OTLP_*` variables, so no custom client block is needed.
- With no `OTEL_EXPORTER_OTLP_*` endpoint set, every record goes to standard output as JSON, so the relay runs with no collector at all.
- The service reports on itself over the same channel: reports received, accepted and dropped, each drop labelled with the reason that caused it.
- Structured JSON logs carry the variable behind every decision, so an operator reads why a report was dropped from the log line itself.
- Ships as a prebuilt Linux binary for amd64, arm64 and riscv64 beside the image, so it runs on a host with no container runtime.

### Cross-Origin-Opener-Policy reports

- Accepts `coop` reports, enforced and report-only alike, one record per report.
- A report without its disposition, effective policy or type is refused and counted instead of exported half-empty.

### Browser crash reports

- Accepts `crash` reports from the Reporting API, one record per crash.
- The body arrives intact, so the crash reason a browser chooses to disclose is queryable as it was sent.

### Legacy CSP report-uri reports

- Accepts the `application/csp-report` bodies sent by browsers that predate the Reporting API.
- The legacy body is normalised to the Reporting API shape and the same `csp-violation` type, so one query covers both mechanisms.
- The page URL is taken from the report itself, so records stay selectable by site.

### Content Security Policy violation reports

- Accepts the `csp-violation` reports current browsers send through the Reporting API, one record per violation.
- A report that names no document, directive or blocked resource is refused and counted, so a malformed sender never reaches the collector.
- Query strings and fragments are stripped from the URLs it carries, because a report URL routinely holds a token.

### Deprecation reports

- Accepts `deprecation` reports, which tell you which deprecated browser feature your pages still call.
- A report without its identifier and message is refused and counted, so every record is one you can act on.

### Document Policy violation reports

- Accepts `document-policy-violation` reports, one record per violation.
- A report without its policy identifier and disposition is refused and counted, so a record always says which policy fired and whether it was enforced.

### Expect-CT violation reports

- Accepts RFC 9163 Expect-CT reports, which tell you when a certificate failed a browser’s Certificate Transparency check.
- The failing hostname is the record’s site, so a report that names none is refused and counted.

### A public intake, guarded by default

- Every guard is on by default: a body cap, a per-client rate limit, a content-type allow-list, JSON depth and array limits, and per-type schema validation.
- Query strings and fragments are stripped from the URLs a report carries, because a report URL routinely holds a token; a switch keeps them when you need the whole value.
- Nothing unvalidated is ever exported: a report the service cannot read is counted with its reason and dropped.
- The CORS preflight is answered for the reporting methods, with an optional origin allow-list; unset means any origin, because reporting is cross-origin by nature.
- Behind a reverse proxy, the forwarded chain is honored only from trusted proxy networks (`REPORT_RELAY_TRUST_PROXY` plus `REPORT_RELAY_TRUSTED_PROXIES`), so a direct caller cannot pick its own rate-limit bucket by forging a header.

### HPKP pin validation failure reports

- Accepts RFC 7469 public key pin failure reports, which have no media type of their own and arrive as plain `application/json`.
- Only a body carrying the full pin failure shape is admitted, so the JSON endpoint is not an open door for arbitrary payloads.

### Subresource Integrity violation reports

- Accepts `integrity-violation` reports, which tell you when a script or style sheet failed its integrity check and was blocked.
- A report that names no document or blocked resource is refused and counted.
- Query strings and fragments are stripped from the URLs it carries, because a report URL routinely holds a token.

### Browser intervention reports

- Accepts `intervention` reports, which tell you when a browser overrode your page for performance, security or user-experience reasons.
- A report without its identifier and message is refused and counted, so every record is one you can act on.

### Network Error Logging reports

- Accepts `network-error` reports, which tell you when real visitors failed to reach your site: DNS, TCP, TLS and HTTP failures seen from their side.
- The `nel` and `networkerror` spellings are folded into one type, so a query never has to know which one was sent.
- A report without its phase and error type is refused and counted.

### One endpoint for every report a site can send

- Every format listed here arrives on a single endpoint and is routed by its content type, so no per-report-type collector has to be deployed.
- One POST becomes one log record per report, ready for the Loki, Tempo and Grafana stack you already run — a query never sees a whole batch as a single line.
- Every record is selectable by its report type and by the site it came from, so a dashboard filters on `event_name` and `report.url_host` without touching a line.
- Each format has its own switch, so an intake you do not use can be refused while the rest keeps running.

### Permissions Policy violation reports

- Accepts `permissions-policy-violation` reports, the older `feature-policy-violation` name, and `potential-permissions-policy-violation` reports.
- A report without its policy identifier and disposition is refused and counted, so a record always says which policy fired and whether it was enforced.

### SMTP TLS reports

- Accepts RFC 8460 TLS-RPT reports from mail servers, plain JSON or gzip, and files them in the `mail` domain beside the browser reports.
- An individual report becomes one record per failure; an aggregate report becomes one record per result type, with its failing session counts.
- A gzip body is capped after decompression, so a small upload cannot expand past the body limit.

### Typo reports from your readers

- Readers report a typo on your site with Ctrl+Enter, and it arrives beside your security reports in the `content` domain.
- Each report links straight to the highlighted typo on the page, so a click in Grafana shows it in context.
- Free reader text is held to a fixed set of short fields, so it cannot grow your labels or your storage.
- One switch turns the intake off, and the rest of the relay keeps running. See [Collect typo reports from your site](how-to/typo-reports.md).

### A report type nobody has defined yet is still kept

- The Reporting API is an open list, so a type this build has never heard of is accepted with its body intact instead of being thrown away.
- A type that is not safe to use as a label is bucketed as `unknown`, and the sender’s own spelling stays in the record body.

## Inherited from B19 / Ubuntu

### Persistent APT cache across builds

- Package downloads and index caches persist across builds, so repeated builds skip redundant downloads.
- Cache is keyed by Ubuntu series and architecture, avoiding cross-contamination.
- Optional LAN APT cacher proxy can be enabled for faster local builds.

### Service process management with log routing (b19-exec)

- Long-running processes (daemons, servers) have stdout and stderr automatically routed through the structured logger.
- Every signal reaches the service exactly once, so `docker stop` ends it gracefully and its last log lines are kept.
- Log levels for stdout and stderr streams are independently configurable.
- Several daemons share one container: each line is tagged with its daemon, they stop in reverse start order, and a crashed required daemon stops the container so the restart policy acts.
- Passthrough mode hands a service’s own log to the collector byte for byte, so parsers built for that daemon still match.

### Cached artifact downloads with integrity verification

- Downloads are cached locally and in BuildKit persistent storage, so repeated fetches are served from cache.
- SHA-512 hash verification runs at every tier; mismatches fall through to the next source rather than failing.
- Offgrid mode blocks all downloads entirely, failing fast with a clear error on cache miss.
- Supports a near-cache proxy for LAN-only builds that route through a caching proxy.

### Timed command execution with failure reporting (b19-run)

- Any command can be wrapped to get automatic elapsed-time measurement and success/failure reporting.
- Success output is visible only at higher verbosity levels; failure output is always shown.
- In debug mode, command output streams live instead of being buffered.

### Run-once initialization (bootstrap.d)

- One-time setup tasks (database migrations, admin user creation, directory init) run on first container start only.
- Automatic idempotency: completed scripts are never re-run, even across container restarts.
- Failed scripts are retried on next start; successful ones stay locked.
- State can be reset by clearing a volume, triggering a full re-bootstrap.
- Downstream images add their own init scripts by dropping them into a directory.

### Modular build hooks (build.d)

- Build logic lives in composable hook scripts instead of inline Dockerfile commands, making it easy to read, test, and reuse.
- Cross-cutting setup (CA trust, locale, shared installs) is written once and runs on every stage automatically.
- Downstream images inherit parent build logic through the layer overlay — no duplication needed.
- Non-inheritable one-off setup is cleaned up after execution to avoid leaking into later stages.

### Compromised certificate authorities distrusted ahead of upstream

- Certificates listed by SHA-256 fingerprint are removed from the system trust store at build time, before the distribution ships its own fix.
- One list serves the whole image lineage, and `b19-ca-distrust bundle` cuts any vendored PEM bundle from it too.
- Ships distrusting the eMudhra intermediates whose private keys can be recovered (October 2026), together with their cross-signs and roots.
- Downstream images add fingerprints with one variable or one file, and `B19_CA_DISTRUST_ENABLED=false` turns the cut off. [How-to](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-ca-distrust.md)

### Automatic CPU count detection

- CPU count is detected automatically across Docker, Kubernetes, and CI environments without manual configuration.
- Eliminates hardcoded job counts — parallel compilation, template rendering, and tests use the right parallelism everywhere.
- The detected count is available throughout build and runtime for any tool that needs it.

### Declarative dependency management (b19-deps)

- External dependency metadata (URL, version, SHA-512 hash) stored as plain text files, completely separate from build scripts.
- Supports architecture-specific downloads, multi-version series, and nested component paths.
- Dependencies are auto-discovered at Makefile parse time — add files to the right directory and the build picks them up without manual declarations.
- `make fetch` pre-downloads everything for offline builds; version bumps trigger automatic re-fetch and hash updates.

### Pluggable startup system (entrypoint.d)

- Composable hook chain handles signal setup, secrets loading, CPU detection, port validation, template rendering, bootstrap, and service start in order.
- Ad-hoc commands bypass the startup chain automatically and execute directly.
- Individual hooks or the entire entrypoint can be skipped at runtime via environment variables, no image rebuild needed.
- Downstream images override a single hook to launch their service; everything else is inherited.

### Feature toggles for all subsystems

- Every major subsystem (entrypoint, healthchecks, bootstrap, tests, secrets, port validation, i18n, shell hooks) can be disabled at runtime via environment variables.
- Individual entrypoint, bootstrap and health-check hooks can be skipped by name without disabling the whole subsystem.
- No image rebuild required — toggles are runtime-only.

### Built-in health monitoring (healthcheck.d)

- Docker-native healthcheck inherited by every downstream image with no extra configuration, plus a separate liveness answer for Kubernetes: a slow dependency only takes the container out of rotation, and only a dead process restarts it.
- Egress checks are opt-in: a container that never reaches the internet carries no check a third party can fail, while one whose job is the internet reports unhealthy the moment the outside is gone.
- Works the same offline as online — egress checks stand down automatically under offgrid mode.
- Adding a check is dropping a script in a directory, not writing Docker plumbing.
- Heavy or rate-limited checks run hourly in the background, so a slow scan never times out the probe or burns a rate limit.

See [use-healthcheck.d](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-healthcheck.d.md) for the check list, slot numbering, and configuration.

### Multilingual shell output (b19-i18n)

- All user-facing log messages and script output are translatable via GNU gettext.
- Ships with English, Spanish (`es_CL`), and Ukrainian (`uk_UA`) out of the box.
- Downstream images inherit all parent translations automatically; only new or overridden strings need translating.
- Translations are compiled at build time with no runtime overhead.

### Image lineage tracking

- Every image records its build metadata (namespace, project, version, base image) into a lineage file during build.
- Downstream images chain lineage from their parent, producing a full base-to-current provenance chain.
- The full lineage chain is logged at startup (debug verbosity) and readable from the file at any time, making it easy to trace what a running container was built from.

### Structured, level-filtered logging (b19-log)

- All container output goes through a leveled logger with four thresholds: error, warn, info, debug.
- Messages below the configured verbosity are silently discarded, keeping production logs clean.
- Colors auto-detect terminal support and respect `NO_COLOR=1`.
- Pipable: command output can be routed through the logger to apply level filtering and tags.
- `B19_LOG_FORMAT=json` turns every line into one JSON object a log pipeline reads without a parser; a service’s own lines become fields too, and the native line stays beside them.

### Non-root container by default

- The container runs as a non-root user (`ubuntu`, UID/GID 1000) with all runtime files owned by that user.
- A two-stage build separates root-level system installation from user-level runtime setup.
- User identity is configurable at build time, and an opt-in root start remaps it to the host user so bind mounts keep their ownership.

### Air-gapped / offline build and runtime support

- A single environment variable (`B19_OFFGRID_MODE=Y`) cuts all internet access at build time and runtime.
- Build-time: downloads are blocked, APT updates are skipped, SSH keyscans are skipped. All artifacts must come from cache tiers.
- Runtime: network healthchecks automatically skip with a healthy result, so containers stay green on isolated networks.
- APT package lists can be snapshotted and injected for fully offline image builds.
- LAN services (caching proxies, registries) remain reachable — offgrid blocks internet, not all networking.

### Runtime overlay injection

- Configuration or data files can be injected at container startup by setting `B19_OVERLAY` to a directory name.
- Overlay contents are recursively copied to the container root, overwriting existing files — no image rebuild needed.
- Skipped in immutable mode, preventing runtime modification of production-locked images.

### Reproducible base image (pinned by digest)

- The Ubuntu base image is pinned by SHA-256 digest, not by tag, ensuring deterministic builds.
- Supports multiple Ubuntu series (resolute, noble, jammy) selectable at build time.
- APT mirrors are configurable per architecture for LAN mirrors or air-gapped environments.

### Port validation

- Every environment variable whose name ends in `PORT` is validated at startup against the WHATWG blocklist of forbidden ports and privileged ports (\<1024).
- Catches misconfigurations like `HTTP_PORT=22` early, before the service fails silently.
- Can be disabled at runtime without rebuilding the image.

### Unified lifecycle runner family

- Every lifecycle concern — startup, healthchecks, tests, bootstrap, build, benchmarks, reports, and shell — follows the same discoverable hook pattern.
- Drop a numbered script into a directory and it is auto-discovered and executed, no wiring required.
- Scripts from different image layers merge, so upstream and downstream hooks coexist without conflict.
- Each runner has tailored failure semantics: abort on error, continue and count failures, or always succeed as appropriate.

### Docker secrets auto-loading

- Docker secrets translate to environment variables automatically at container startup, requiring no code changes.
- Dot-notation filenames map to uppercase env vars, keeping naming consistent and predictable.
- Required secrets can be declared by name; the container refuses to start if any are missing.
- Existing environment variables take precedence over secret-derived values, so overrides are straightforward.
- Binary secrets (keys, DER blobs) stay on disk for file-based reads, avoiding Bash truncation issues.

### Interactive shell hooks

- Shell sessions automatically load Docker secrets and any custom hooks added by downstream images.
- Hooks merge via Docker layer overlay, so inherited and project-specific shell setup coexist without conflict.

### Graceful signal handling

- PID 1 is `catatonit -g`, which reaps zombie processes and forwards signals to the full process group.
- A configurable set of Unix signals (TERM, INT, HUP, USR1, USR2, etc.) is trapped and forwarded to every service process, which stop in reverse start order.
- `docker stop` cleanly terminates the service without orphan processes or signal loss.

### Jinja2 configuration templates (minijinja-cli)

- Jinja2-compatible template rendering at both build time and container startup.
- Drop a `.j2` file anywhere in the app directory; it is discovered at build time and rendered at every startup with all environment variables available.
- Runtime rendering is parallel and automatic — downstream images get it with zero configuration.
- Skip specific templates at runtime with `B19_J2_SKIP_FILES` (comma-separated basenames).
- Runs on a read-only root: templates render into the `/run/b19` tmpfs, and a missing tmpfs stops the start instead of serving build-time values.

### Built-in test framework (test.d)

- Tests run inside the running container via `make test` or `docker exec`.
- Automatically waits for healthchecks to pass before executing.
- No test framework dependency — tests are plain shell scripts with exit codes, and a failed check names what it expected and what it found.
- Supports Jinja2 templates in tests, useful for asserting build-time values at runtime.
- Continues on failure and reports the total count; never hides partial results.

### Nothing hangs forever

- Every startup, test and one-shot step has a time bound, so a wedged tool fails loudly instead of blocking a deploy or a CI run.
- Stalled downloads are aborted, while slow ones of any size still complete.
- A flaky call can be retried with backoff in one flag, without a hand-written loop.
- An opt-in restart turns a service stuck unhealthy into a container the restart policy recovers.

See [use-timeouts](https://codeberg.org/b19/ubuntu/src/branch/main/docs/how-to/use-timeouts.md) for the options, defaults and overrides.

### Pre-installed utility tools

- `mold` as default linker (opt-out available).
- `fd` for file finding, `minijinja-cli` for template rendering.
- `aria2c` for multi-connection downloads, `catatonit` as PID 1 for zombie reaping.
- Parallel compression tools: `pbzip2`, `pigz`, `pixz`.
- gettext tools for i18n compilation, `cURL` for network operations.

### XDG Base Directory paths

- Standard XDG paths (`XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`) are set under the app home directory.
- All paths are writable by the non-root user without privilege escalation.
