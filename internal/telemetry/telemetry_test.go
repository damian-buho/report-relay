// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT

package telemetry

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"

	"kiota.ch/damian-buho/report-relay/internal/config"
	"kiota.ch/damian-buho/report-relay/internal/intake"
)

// stubExporter accepts every batch, so the emitter's own accounting is what a
// test observes rather than the SDK's.
type stubExporter struct{}

func (stubExporter) Export(context.Context, []sdklog.Record) error { return nil }
func (stubExporter) Shutdown(context.Context) error                { return nil }
func (stubExporter) ForceFlush(context.Context) error              { return nil }

// gatedExporter holds every export until its gate closes, so a test controls
// the moment the queue drains.
type gatedExporter struct{ gate chan struct{} }

func (g *gatedExporter) Export(context.Context, []sdklog.Record) error {
	<-g.gate
	return nil
}
func (g *gatedExporter) Shutdown(context.Context) error   { return nil }
func (g *gatedExporter) ForceFlush(context.Context) error { return nil }

// droppedMetric is the dropped counter's name, the read-back target of two tests.
const droppedMetric = "report.relay.dropped"

func testConfig() config.Config {
	return config.Config{
		ServiceName: "report-relay",
		Namespace:   "me.dbuho",
		QueueSize:   8,
	}
}

func TestHostOfParsesWhatMatters(t *testing.T) {
	cases := map[string]string{
		"https://beta.example.com/path?q=1":   "beta.example.com",
		"https://user:secret@Example.COM:443": "example.com",
		"http://[2001:db8::1]:8080/x":         "2001:db8::1",
		"http://[2001:db8::1]/x":              "2001:db8::1",
		"example.net":                         "example.net",
		"Example.COM.":                        "example.com",
		"":                                    "",
	}
	for input, want := range cases {
		if got := hostOf(input); got != want {
			t.Errorf("hostOf(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestExportHealthTripsAfterConsecutiveFailures(t *testing.T) {
	em, err := NewWithExporters(testConfig(), stubExporter{}, sdkmetric.NewManualReader())
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	if !em.ExportHealthy() {
		t.Fatal("a fresh emitter reads unhealthy")
	}
	em.CountExportFailure(context.Background(), errors.New("collector unreachable"))
	em.CountExportFailure(context.Background(), errors.New("collector unreachable"))
	if !em.ExportHealthy() {
		t.Fatal("two failures read unhealthy before the threshold")
	}
	em.CountExportFailure(context.Background(), context.DeadlineExceeded)
	if em.ExportHealthy() {
		t.Fatal("three consecutive failures still read healthy")
	}
}

func TestCountingExporterReleasesSlotsAndCounts(t *testing.T) {
	em, err := NewWithExporters(testConfig(), stubExporter{}, sdkmetric.NewManualReader())
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	wrapped := &countingExporter{inner: &failingExporter{}, em: em}
	em.queued.Add(2)
	if err := wrapped.Export(context.Background(), make([]sdklog.Record, 2)); err == nil {
		t.Fatal("a failing inner exporter reported success")
	}
	if got := em.queued.Load(); got != 0 {
		t.Errorf("queued = %d, want the failed batch released", got)
	}
	if !em.ExportHealthy() {
		t.Error("one failure tripped readiness before the threshold")
	}
	em.CountExportFailure(context.Background(), errors.New("collector unreachable"))
	em.CountExportFailure(context.Background(), errors.New("collector unreachable"))
	if em.ExportHealthy() {
		t.Error("three consecutive failures still read healthy")
	}
	if err := wrapped.Export(context.Background(), nil); err != nil {
		t.Fatalf("the recovery export failed: %v", err)
	}
	if !em.ExportHealthy() {
		t.Error("a successful export did not clear the failure run")
	}
}

// failingExporter fails the first call and succeeds after, so the counting
// wrapper's failure and recovery paths are both exercised.
type failingExporter struct{ calls int }

func (f *failingExporter) Export(context.Context, []sdklog.Record) error {
	f.calls++
	if f.calls == 1 {
		return errors.New("collector unreachable")
	}
	return nil
}
func (f *failingExporter) Shutdown(context.Context) error   { return nil }
func (f *failingExporter) ForceFlush(context.Context) error { return nil }

func TestOTLPConfiguredReadsTheEndpointVariables(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "")
	if OTLPConfigured() {
		t.Fatal("no endpoint named, yet the OTLP path was selected")
	}
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://o9s-alloy:4318")
	if !OTLPConfigured() {
		t.Fatal("a named endpoint did not select the OTLP path")
	}
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "http://o9s-alloy:4318")
	if !OTLPConfigured() {
		t.Fatal("a named logs endpoint did not select the OTLP path")
	}
}

func TestNewWithoutEndpointEmitsToWriter(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "")
	var buf bytes.Buffer
	em, err := NewWithExporters(testConfig(), &stdoutExporter{w: &buf}, sdkmetric.NewManualReader())
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	report := intake.Report{
		Type:   "csp-violation",
		Domain: intake.DomainBrowser,
		Source: intake.SourceReportingAPI,
		URL:    "https://beta.example.com/marker",
		Body:   map[string]any{"effectiveDirective": "script-src"},
	}
	if !em.Emit(context.Background(), report) {
		t.Fatal("the stdout emitter refused a report with room in the queue")
	}
	if err := em.Flush(context.Background()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	line := strings.TrimSpace(buf.String())
	var decoded map[string]any
	if err := json.Unmarshal([]byte(line), &decoded); err != nil {
		t.Fatalf("stdout line is not JSON: %v", err)
	}
	if decoded["event_name"] != "csp-violation" {
		t.Errorf("event_name = %v, want the report type", decoded["event_name"])
	}
	if decoded["event.domain"] != intake.DomainBrowser {
		t.Errorf("event.domain = %v, want the report domain", decoded["event.domain"])
	}
	if decoded["resource.service.name"] != "report-relay" {
		t.Errorf("resource.service.name = %v, want the configured service", decoded["resource.service.name"])
	}
}

// reportsOf builds bare reports of the given types, which is all the queue gate looks at.
func reportsOf(types ...string) []intake.Report {
	out := make([]intake.Report, 0, len(types))
	for _, reportType := range types {
		out = append(out, intake.Report{
			Type:   reportType,
			Domain: intake.DomainBrowser,
			Source: intake.SourceReportingAPI,
		})
	}
	return out
}

func TestEmitBatchTakesTheWholeBatchOrNothing(t *testing.T) {
	cfg := testConfig()
	cfg.QueueSize = 2
	cfg.BatchTimeout = time.Hour
	reader := sdkmetric.NewManualReader()
	em, err := NewWithExporters(cfg, stubExporter{}, reader)
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	if em.EmitBatch(context.Background(), reportsOf("deprecation", "deprecation", "deprecation")) {
		t.Error("a batch past the queue was accepted")
	}
	if got := em.queued.Load(); got != 0 {
		t.Errorf("queued = %d after a refused batch, want nothing claimed", got)
	}
	if !em.EmitBatch(context.Background(), reportsOf("deprecation", "deprecation")) {
		t.Fatal("a batch the queue takes whole was refused")
	}
	if got := em.queued.Load(); got != 2 {
		t.Errorf("queued = %d, want the two claimed slots", got)
	}
	if em.EmitBatch(context.Background(), reportsOf("coop")) {
		t.Error("a single report was accepted past the claimed slots")
	}
	if err := em.Flush(context.Background()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if got := em.queued.Load(); got != 0 {
		t.Errorf("queued = %d after the flush, want the slots released", got)
	}
}

func TestNewFallsBackToStdoutWithoutEndpoint(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "")
	em, err := New(context.Background(), testConfig())
	if err != nil {
		t.Fatalf("New without an endpoint: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	if !em.ExportHealthy() {
		t.Fatal("a fresh stdout emitter reads unhealthy")
	}
}

// gateCollector answers 502 to every log upload until its gate opens, which is how a collector that is down for a while and then recovers behaves.
type gateCollector struct {
	open     time.Time
	mu       sync.Mutex
	attempts int
	bodies   []string
}

func (g *gateCollector) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/v1/logs" {
		w.WriteHeader(http.StatusOK)
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.attempts++
	if time.Now().Before(g.open) {
		w.WriteHeader(http.StatusBadGateway)
		return
	}
	body, _ := io.ReadAll(r.Body)
	g.bodies = append(g.bodies, string(body))
	w.WriteHeader(http.StatusOK)
}

func (g *gateCollector) received(marker string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, body := range g.bodies {
		if strings.Contains(body, marker) {
			return true
		}
	}
	return false
}

// TestAnExportOutlivingTheAttemptDeadlineDeliversTheBatch pins the precedence between the two knobs: the retry budget is longer, so the processor ceiling must be the budget rather than the attempt deadline.
func TestAnExportOutlivingTheAttemptDeadlineDeliversTheBatch(t *testing.T) {
	collector := &gateCollector{open: time.Now().Add(2500 * time.Millisecond)}
	endpoint := httptest.NewServer(collector)
	defer endpoint.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", endpoint.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "")

	// The shipped relation between the knobs — a retry budget well past the per-attempt deadline — compressed so the suite stays in seconds.
	cfg := testConfig()
	cfg.BatchTimeout = 50 * time.Millisecond
	cfg.ExportTimeout = time.Second
	cfg.ExportInitialBackoff = 50 * time.Millisecond
	cfg.ExportMaxBackoff = 500 * time.Millisecond
	cfg.ExportMaxElapsed = 5 * time.Second
	em, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	report := intake.Report{
		Type:   "deprecation",
		Domain: intake.DomainBrowser,
		Source: intake.SourceReportingAPI,
		URL:    "https://beta.example.com/marker",
		Body:   map[string]any{"effectiveDirective": "script-src"},
	}
	if !em.Emit(context.Background(), report) {
		t.Fatal("Emit refused a report with room in the queue")
	}
	if err := em.Flush(context.Background()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if !em.ExportHealthy() {
		t.Error("a collector that recovered inside the budget reads as failed")
	}
	if !collector.received("deprecation") {
		t.Errorf("attempts = %d, no accepted upload carried the report", collector.attempts)
	}
}

func TestAMetricExportOutlivingTheAttemptDeadlineRetriesWithinBudget(t *testing.T) {
	var mu sync.Mutex
	metricAttempts := 0
	releaseFirst := make(chan struct{})
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/metrics" {
			w.WriteHeader(http.StatusOK)
			return
		}
		mu.Lock()
		metricAttempts++
		attempt := metricAttempts
		mu.Unlock()
		if attempt == 1 {
			<-releaseFirst
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer func() {
		close(releaseFirst)
		endpoint.Close()
	}()

	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", endpoint.URL+"/v1/metrics")
	t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_INSECURE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_CERTIFICATE", "")
	t.Setenv("OTEL_EXPORTER_OTLP_CLIENT_KEY", "")
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CLIENT_KEY", "")

	attemptTimeout := 50 * time.Millisecond
	maxElapsed := 5 * time.Second
	metricExp, err := otlpmetrichttp.New(context.Background(),
		otlpmetrichttp.WithRetry(otlpmetrichttp.RetryConfig{
			Enabled:         true,
			InitialInterval: 50 * time.Millisecond,
			MaxInterval:     100 * time.Millisecond,
			MaxElapsedTime:  maxElapsed,
		}),
		otlpmetrichttp.WithHTTPClient(newOTLPMetricHTTPClient(attemptTimeout)),
	)
	if err != nil {
		t.Fatalf("otlpmetrichttp.New: %v", err)
	}
	reader := sdkmetric.NewPeriodicReader(metricExp, sdkmetric.WithTimeout(maxElapsed))
	meterProvider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	defer func() { _ = meterProvider.Shutdown(context.Background()) }()

	counter, err := meterProvider.Meter("report-relay-test").Int64Counter("test.retry")
	if err != nil {
		t.Fatalf("Int64Counter: %v", err)
	}
	counter.Add(context.Background(), 1)

	ctx, cancel := context.WithTimeout(context.Background(), maxElapsed+time.Second)
	defer cancel()
	if err := meterProvider.ForceFlush(ctx); err != nil {
		t.Fatalf("ForceFlush: %v", err)
	}
	mu.Lock()
	attempts := metricAttempts
	mu.Unlock()
	if attempts < 2 {
		t.Fatalf("attempts = %d, want a retry after the per-attempt deadline", attempts)
	}
}

// TestReleaseSlotsSummarizesOnlyWhenTheQueueEmpties pins the early return of
// releaseSlots: a release that leaves a backlog behind closes nothing, and the
// episode summary waits for the release that actually drains the queue.
func TestReleaseSlotsSummarizesOnlyWhenTheQueueEmpties(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })

	cfg := testConfig()
	cfg.BatchTimeout = time.Hour
	gate := make(chan struct{})
	defer close(gate)
	em, err := NewWithExporters(cfg, &gatedExporter{gate: gate}, sdkmetric.NewManualReader())
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	em.queued.Add(2)
	em.fullDrops.Store(3)

	em.releaseSlots(1)
	if got := em.queued.Load(); got != 1 {
		t.Errorf("queued = %d after one of two releases, want the backlog still held", got)
	}
	if out := buf.String(); strings.Contains(out, "queue drained") {
		t.Errorf("a partial release closed the episode early: %s", out)
	}

	em.releaseSlots(1)
	if got := em.queued.Load(); got != 0 {
		t.Errorf("queued = %d after both releases, want the queue drained", got)
	}
	out := buf.String()
	if got := strings.Count(out, "queue drained, reports dropped while full"); got != 1 {
		t.Errorf("drain summaries = %d, want exactly one: %s", got, out)
	}
	if !strings.Contains(out, "dropped=3") {
		t.Errorf("the drain summary named no drop count: %s", out)
	}
}

// TestReleaseSlotsStaysQuietWhenNothingWasDropped pins the summary's own guard: a queue that drains without a drop must not announce one.
func TestReleaseSlotsStaysQuietWhenNothingWasDropped(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })

	cfg := testConfig()
	cfg.BatchTimeout = time.Hour
	gate := make(chan struct{})
	defer close(gate)
	em, err := NewWithExporters(cfg, &gatedExporter{gate: gate}, sdkmetric.NewManualReader())
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	em.queued.Add(1)

	em.releaseSlots(1)
	if out := buf.String(); strings.Contains(out, "queue drained") {
		t.Errorf("a queue that drained without a drop announced one: %s", out)
	}
}

// TestNewRefusesAnInsecureEndpointCarryingTLS pins the exporter constructors'
// own refusal: an http endpoint beside a CA certificate is a configuration the
// client cannot honour, so neither pipeline builds and New names the one that
// refused. Each subtarget names a different exporter, because the first failure
// is the only one a caller ever sees.
func TestNewRefusesAnInsecureEndpointCarryingTLS(t *testing.T) {
	certPath := writeCACertificate(t)
	const insecureEndpoint = "http://collector.invalid:4318"
	clearEnv := func(t *testing.T) {
		t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")
		t.Setenv("OTEL_EXPORTER_OTLP_LOGS_ENDPOINT", "")
		t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")
		t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", "")
		t.Setenv("OTEL_EXPORTER_OTLP_LOGS_CERTIFICATE", "")
		t.Setenv("OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE", "")
	}
	for _, tc := range []struct{ name, certKey string }{
		{"log exporter", "OTEL_EXPORTER_OTLP_LOGS_CERTIFICATE"},
		{"metric exporter", "OTEL_EXPORTER_OTLP_METRICS_CERTIFICATE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", insecureEndpoint)
			t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", insecureEndpoint)
			t.Setenv(tc.certKey, certPath)
			if _, err := New(context.Background(), testConfig()); err == nil {
				t.Fatalf("%s built for an insecure endpoint carrying a TLS configuration", tc.name)
			}
		})
	}
}

// writeCACertificate puts a self-signed CA on disk, which is the only way an
// operator names a TLS configuration to the OTLP exporters.
func writeCACertificate(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "report-relay-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		IsCA:         true,
		KeyUsage:     x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("x509.CreateCertificate: %v", err)
	}
	path := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}
	return path
}

// TestEmitCapsTheQueueFullLogNoise pins the log cap the full queue's flood
// needs: only the first dropWarnLimit drops read WARN, the rest read DEBUG,
// the drain closes the episode with one summary, and the metric counts every
// drop meanwhile.
func TestEmitCapsTheQueueFullLogNoise(t *testing.T) {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })

	const total = 200
	cfg := testConfig()
	cfg.QueueSize = 2
	cfg.BatchTimeout = time.Hour
	reader := sdkmetric.NewManualReader()
	// The gate holds the exporter back, because the batch processor flushes a full queue of its own and would drain the episode mid-loop.
	gate := make(chan struct{})
	em, err := NewWithExporters(cfg, &gatedExporter{gate: gate}, reader)
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	for range total {
		em.Emit(context.Background(), reportsOf("deprecation")[0])
	}
	log := buf.String()
	if got := strings.Count(log, `level=WARN msg="queue full, report dropped`); got != dropWarnLimit {
		t.Errorf("queue-full WARN lines after %d drops = %d, want %d", total-cfg.QueueSize, got, dropWarnLimit)
	}
	if got := em.fullDrops.Load(); got != uint64(total-cfg.QueueSize) {
		t.Errorf("fullDrops = %d, want every drop of the episode counted", got)
	}
	if got := em.queued.Load(); got != int64(cfg.QueueSize) {
		t.Errorf("queued = %d, want the %d accepted slots still held", got, cfg.QueueSize)
	}
	close(gate)
	deadline := time.Now().Add(5 * time.Second)
	for em.queued.Load() > 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if err := em.Flush(context.Background()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	if got := em.queued.Load(); got != 0 {
		t.Errorf("queued = %d after the flush, want the queue drained", got)
	}
	log = buf.String()
	if got := strings.Count(log, "queue drained, reports dropped while full"); got != 1 {
		t.Errorf("recovery lines = %d (%q), want one", got, log)
	}
	if got := strings.Count(log, "level=DEBUG"); got != total-cfg.QueueSize-dropWarnLimit {
		t.Errorf("demoted drops = %d, want %d", got, total-cfg.QueueSize-dropWarnLimit)
	}
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	var queueFullDrops int64
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != droppedMetric {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("metric %q is not a sum", m.Name)
			}
			for _, dp := range sum.DataPoints {
				if reason, ok := dp.Attributes.Value("reason"); ok && reason.AsString() == ReasonQueueFull {
					queueFullDrops += dp.Value
				}
			}
		}
	}
	if queueFullDrops != int64(total-cfg.QueueSize) {
		t.Errorf("report.relay.dropped{reason=queue-full} = %d, want every report counted", queueFullDrops)
	}
}

// TestCountDroppedSanitizesTheTypeLabel pins the label-safety rule on the dropped counter's type label.
func TestCountDroppedSanitizesTheTypeLabel(t *testing.T) {
	reader := sdkmetric.NewManualReader()
	em, err := NewWithExporters(testConfig(), stubExporter{}, reader)
	if err != nil {
		t.Fatalf("NewWithExporters: %v", err)
	}
	defer func() { _ = em.Shutdown(context.Background()) }()
	raw := "CSP.Violation-" + strings.Repeat("?", 80)
	want := intake.SanitizeType(raw)
	if want == raw {
		t.Fatalf("SanitizeType kept %q, so the string is not hostile", raw)
	}
	em.CountDropped(context.Background(), ReasonTooLarge, raw)
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatalf("Collect: %v", err)
	}
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			if m.Name != droppedMetric {
				continue
			}
			sum, ok := m.Data.(metricdata.Sum[int64])
			if !ok {
				t.Fatalf("metric %q is not a sum", m.Name)
			}
			for _, dp := range sum.DataPoints {
				got, ok := dp.Attributes.Value("report_type")
				if !ok {
					t.Fatal("the dropped data point carried no report_type label")
				}
				if got.AsString() != want {
					t.Errorf("report_type = %q, want the sanitized %q", got.AsString(), want)
				}
				return
			}
			t.Fatal("the collected dropped metric had no data points")
		}
	}
	t.Fatal("report.relay.dropped was not collected")
}
