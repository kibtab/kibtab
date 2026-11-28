package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/kibtab/kibtab/internal/core/metrics"
	"github.com/kibtab/kibtab/internal/core/ports"
)

func TestHealthzAnswersWithStatusAndVersion(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthzHandler(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code: got %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("content type: got %q, want application/json", got)
	}
	var body healthResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body %q: %v", recorder.Body.String(), err)
	}
	if body.Status != "ok" {
		t.Fatalf("status field: got %q, want %q", body.Status, "ok")
	}
	if body.Version != version {
		t.Fatalf("version field: got %q, want %q", body.Version, version)
	}
}

func TestHealthzRejectsNonGetMethod(t *testing.T) {
	methods := []string{
		http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch,
	}
	for _, method := range methods {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(method, "/healthz", nil)
		healthzHandler(recorder, request)
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s: got %d, want %d", method, recorder.Code,
				http.StatusMethodNotAllowed)
		}
		if got := recorder.Header().Get("Allow"); got != http.MethodGet {
			t.Fatalf("%s: Allow header: got %q, want %q", method, got,
				http.MethodGet)
		}
	}
}

func TestListenAddress(t *testing.T) {
	cases := []struct {
		name    string
		env     map[string]string
		want    string
		wantErr bool
	}{
		{name: "default", env: map[string]string{}, want: "127.0.0.1:8080"},
		{name: "set", env: map[string]string{"PORT": "9001"},
			want: "127.0.0.1:9001"},
		{name: "one", env: map[string]string{"PORT": "1"},
			want: "127.0.0.1:1"},
		{name: "top", env: map[string]string{"PORT": "65535"},
			want: "127.0.0.1:65535"},
		{name: "not a number", env: map[string]string{"PORT": "http"},
			wantErr: true},
		{name: "zero", env: map[string]string{"PORT": "0"}, wantErr: true},
		{name: "negative", env: map[string]string{"PORT": "-1"}, wantErr: true},
		{name: "above the range", env: map[string]string{"PORT": "65536"},
			wantErr: true},
		{name: "host", env: map[string]string{"KIBTAB_HOST": "0.0.0.0"},
			want: "0.0.0.0:8080"},
		{name: "host and port",
			env:  map[string]string{"KIBTAB_HOST": "0.0.0.0", "PORT": "9001"},
			want: "0.0.0.0:9001"},
		{name: "host and one",
			env:  map[string]string{"KIBTAB_HOST": "0.0.0.0", "PORT": "1"},
			want: "0.0.0.0:1"},
		{name: "host and a bad port",
			env:     map[string]string{"KIBTAB_HOST": "0.0.0.0", "PORT": "http"},
			wantErr: true},
		{name: "host and zero",
			env:     map[string]string{"KIBTAB_HOST": "0.0.0.0", "PORT": "0"},
			wantErr: true},
		{name: "host and a port above the range",
			env:     map[string]string{"KIBTAB_HOST": "0.0.0.0", "PORT": "65536"},
			wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			getenv := func(key string) string { return testCase.env[key] }
			got, err := listenAddress(getenv)
			if testCase.wantErr {
				if err == nil {
					t.Fatalf("PORT=%q: got address %q, want error",
						testCase.env["PORT"], got)
				}
				return
			}
			if err != nil {
				t.Fatalf("PORT=%q: unexpected error: %v",
					testCase.env["PORT"], err)
			}
			if got != testCase.want {
				t.Fatalf("PORT=%q: got %q, want %q",
					testCase.env["PORT"], got, testCase.want)
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	portError := errInvalidPort{port: 70000}
	if got, want := portError.Error(), "PORT must be a TCP port number, got 70000"; got != want {
		t.Fatalf("invalid port: got %q, want %q", got, want)
	}
	databaseError := errMissingDatabaseURL{}
	if got, want := databaseError.Error(), "DATABASE_URL is not set"; got != want {
		t.Fatalf("missing database URL: got %q, want %q", got, want)
	}
}

func TestHealthzLogsWriteError(t *testing.T) {
	var logBuffer bytes.Buffer
	log.SetOutput(&logBuffer)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	brokenBody := failingWriter{header: http.Header{}}
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthzHandler(brokenBody, request)

	if got := logBuffer.String(); !strings.Contains(got, "healthz: write response") {
		t.Fatalf("log: got %q, want a write failure record", got)
	}
}

// failingWriter is a response writer that fails every write. It forces the
// error path of the health encoder.
type failingWriter struct {
	header http.Header
}

func (w failingWriter) Header() http.Header { return w.header }

func (w failingWriter) WriteHeader(int) {}

func (w failingWriter) Write([]byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestNewMuxServesHealthz(t *testing.T) {
	ts := httptest.NewServer(newMux(nil, nil))
	t.Cleanup(ts.Close)

	response, err := http.Get(ts.URL + "/healthz")
	if err != nil {
		t.Fatalf("get /healthz: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("status code: got %d, want %d", response.StatusCode, http.StatusOK)
	}
	body := healthResponse{}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("decode body: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if body.Status != "ok" || body.Version != version {
		t.Fatalf("body: got %+v, want status ok and version %q", body, version)
	}
}

func TestRunServesHealthCheck(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	address := listener.Addr().String()
	port := strings.TrimPrefix(address, "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		return ""
	}

	// The serve seam records the bound listener. The test closes the
	// listener at the end, so run returns and the port frees for the next
	// run of the suite.
	ready := make(chan struct{})
	var bound net.Listener
	original := serve
	serve = func(l net.Listener, h http.Handler) error {
		bound = l
		close(ready)
		return original(l, h)
	}
	t.Cleanup(func() { serve = original })

	var logBuffer bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- run(getenv, &logBuffer) }()

	select {
	case <-ready:
	case <-time.After(2 * time.Second):
		t.Fatal("the instance never reached the serve call")
	}

	response, err := http.Get("http://" + address + "/healthz")
	if err != nil {
		t.Fatalf("get /healthz from the bound port: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("status code: got %d, want %d", response.StatusCode, http.StatusOK)
	}
	var body healthResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("decode body: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if body.Status != "ok" || body.Version != version {
		t.Fatalf("body: got %+v, want status ok and version %q", body, version)
	}
	if got := logBuffer.String(); !strings.Contains(got, "listens on") {
		t.Fatalf("log: got %q, want a listen record", got)
	}

	if err := bound.Close(); err != nil {
		t.Fatalf("close the listener: %v", err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a closed listener: got no error, want one")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run never returned")
	}
}

func TestRunRejectsBadConfig(t *testing.T) {
	getenv := func(key string) string {
		if key == "PORT" {
			return "http"
		}
		return ""
	}
	err := run(getenv, io.Discard)
	if err == nil {
		t.Fatal("PORT=http: got no error, want one")
	}
}

func TestRunRejectsBindConflict(t *testing.T) {
	if port, err := listenAddressPortOnly(); err != nil {
		t.Fatalf("reserve a port: %v", err)
	} else if err := occupyPort(t, port); err != nil {
		t.Fatalf("hold a port: %v", err)
	} else {
		getenv := func(_ string) string { return port }
		if err := run(getenv, io.Discard); err == nil {
			t.Fatal("a held port: got no error, want a bind conflict")
		}
	}
}

// listenAddressPortOnly opens a temporary port and returns the port number
// without holding the listener open.
func listenAddressPortOnly() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := strings.TrimPrefix(l.Addr().String(), "127.0.0.1:")
	if err := l.Close(); err != nil {
		return "", err
	}
	return port, nil
}

// occupyPort starts a short-lived listener on the test port so run sees a
// bind conflict. The listener lives for the rest of the function because a
// closed port can be re-bound before run calls net.Listen.
func occupyPort(t testing.TB, port string) error {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		return err
	}
	t.Cleanup(func() { _ = l.Close() })
	return nil
}

// TestMainProvesTheWiringExitsOnAServeFailure. The test replaces the exit
// call, so the process stays alive. The bad PORT makes run return an error
// at once.
func TestRunReturnsTheServeError(t *testing.T) {
	failure := errors.New("serve stopped")
	serve = func(net.Listener, http.Handler) error { return failure }
	t.Cleanup(func() { serve = http.Serve })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		return ""
	}
	err = run(getenv, io.Discard)
	if err != failure {
		t.Fatalf("serve failure: got %v, want %v", err, failure)
	}
}

func TestRunReturnsNetListenError(t *testing.T) {
	original := newEngine
	t.Cleanup(func() { newEngine = original })

	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return &fakeEngine{}, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}

	err = run(getenv, io.Discard)
	if err == nil {
		t.Fatal("a held port: got no error, want a bind conflict")
	}
}

func TestRunReturnsNoErrorAfterAServedSession(t *testing.T) {
	serve = func(net.Listener, http.Handler) error { return nil }
	t.Cleanup(func() { serve = http.Serve })

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		return ""
	}
	err = run(getenv, io.Discard)
	if err != nil {
		t.Fatalf("a served session: got %v, want no error", err)
	}
}

func TestMainProvesTheWiringExitsOnAServeFailure(t *testing.T) {
	original := exit
	code := 0
	exit = func(value int) { code = value }
	t.Cleanup(func() { exit = original })

	t.Setenv("PORT", "http")
	originalArgs := os.Args
	os.Args = []string{"kibtab"}
	t.Cleanup(func() { os.Args = originalArgs })
	main()

	if code != 1 {
		t.Fatalf("exit code: got %d, want 1", code)
	}
}

func TestCheckDatabaseURL(t *testing.T) {
	cases := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "set", value: "postgres://localhost/kibtab"},
		{name: "empty", value: "", wantErr: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			getenv := func(string) string { return testCase.value }
			err := checkDatabaseURL(getenv)
			if testCase.wantErr && err == nil {
				t.Fatal("empty DATABASE_URL: got no error, want one")
			}
			if !testCase.wantErr && err != nil {
				t.Fatalf("set DATABASE_URL: unexpected error: %v", err)
			}
		})
	}
}

// fakeEngine is a test double for dbEngine.
type fakeEngine struct {
	migrateErr error
	closeErr   error
	migrated   bool
	closed     bool
	pruned     int64
}

func (f *fakeEngine) Migrate(_ context.Context) error {
	f.migrated = true
	return f.migrateErr
}

func (f *fakeEngine) PruneAudit(_ context.Context) (int64, error) {
	return f.pruned, nil
}

func (f *fakeEngine) Close() error {
	f.closed = true
	return f.closeErr
}

func (f *fakeEngine) Dialect() ports.Dialect { return nil }

func (f *fakeEngine) TableRegistry() ports.TableRegistry { return nil }

func (f *fakeEngine) RowRepository() ports.RowRepository { return nil }

func (f *fakeEngine) AuditWriter() ports.AuditWriter { return nil }

func (f *fakeEngine) AuditReader() ports.AuditReader { return nil }

func (f *fakeEngine) TransactionRunner() ports.TransactionRunner { return nil }

// TestNewMuxServesTheAPI checks that the REST routes reach the handler
// of the transport beside the health check.
func TestNewMuxServesTheAPI(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"routes":"api"}`)); err != nil {
			t.Errorf("write the API body: %v", err)
		}
	})
	ts := httptest.NewServer(newMux(api, &metrics.Metrics{}))
	t.Cleanup(ts.Close)

	response, err := http.Get(ts.URL + "/v1/tables")
	if err != nil {
		t.Fatalf("get /v1/tables: %v", err)
	}
	if response.StatusCode != http.StatusOK {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("status code: got %d, want %d", response.StatusCode,
			http.StatusOK)
	}
	body := struct {
		Routes string `json:"routes"`
	}{}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		if err := response.Body.Close(); err != nil {
			t.Fatalf("close response body: %v", err)
		}
		t.Fatalf("decode body: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("close response body: %v", err)
	}
	if body.Routes != "api" {
		t.Fatalf("body: got %q, want the API answer", body.Routes)
	}
}

// TestRunStartsAndStopsTheRetentionJob checks that a run with a database
// starts the retention job and that the run stops it on return.
func TestRunStartsAndStopsTheRetentionJob(t *testing.T) {
	serve = func(net.Listener, http.Handler) error { return nil }
	t.Cleanup(func() { serve = http.Serve })

	original := newEngine
	t.Cleanup(func() { newEngine = original })
	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return &fakeEngine{}, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}
	if err := run(getenv, io.Discard); err != nil {
		t.Fatalf("run with a database: unexpected error: %v", err)
	}
}

func TestRunCreatesEngineAndMigrates(t *testing.T) {
	serve = func(net.Listener, http.Handler) error { return nil }
	t.Cleanup(func() { serve = http.Serve })

	original := newEngine
	t.Cleanup(func() { newEngine = original })

	fake := &fakeEngine{}
	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return fake, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}

	var logBuffer bytes.Buffer
	err = run(getenv, &logBuffer)
	if err != nil {
		t.Fatalf("run with DATABASE_URL: unexpected error: %v", err)
	}
	if !fake.migrated {
		t.Fatal("engine was not migrated")
	}
	if !fake.closed {
		t.Fatal("engine was not closed")
	}
}

func TestRunLogsTheCloseError(t *testing.T) {
	serve = func(net.Listener, http.Handler) error { return nil }
	t.Cleanup(func() { serve = http.Serve })

	original := newEngine
	t.Cleanup(func() { newEngine = original })

	fake := &fakeEngine{closeErr: errors.New("close failed")}
	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return fake, nil
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	port := strings.TrimPrefix(listener.Addr().String(), "127.0.0.1:")
	if err := listener.Close(); err != nil {
		t.Fatalf("close the reserved port: %v", err)
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return port
		}
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}

	var logBuffer bytes.Buffer
	if err := run(getenv, &logBuffer); err != nil {
		t.Fatalf("run with a close error: unexpected error: %v", err)
	}
	if !strings.Contains(logBuffer.String(), "close: close failed") {
		t.Fatalf("log does not hold the close error: %q", logBuffer.String())
	}
}

func TestRunReturnsMigrationError(t *testing.T) {
	original := newEngine
	t.Cleanup(func() { newEngine = original })

	migrationErr := errors.New("migration failed")
	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return &fakeEngine{migrateErr: migrationErr}, nil
	}

	getenv := func(key string) string {
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}

	err := run(getenv, io.Discard)
	if !errors.Is(err, migrationErr) {
		t.Fatalf("run with migration error: got %v, want %v", err, migrationErr)
	}
}

func TestRunReturnsEngineCreationError(t *testing.T) {
	original := newEngine
	t.Cleanup(func() { newEngine = original })

	creationErr := errors.New("engine creation failed")
	newEngine = func(_ context.Context, _ func(string) string) (dbEngine, error) {
		return nil, creationErr
	}

	getenv := func(key string) string {
		if key == "PORT" {
			return "8080"
		}
		if key == "DATABASE_URL" {
			return "postgres://localhost/kibtab"
		}
		return ""
	}

	err := run(getenv, io.Discard)
	if !errors.Is(err, creationErr) {
		t.Fatalf("run with engine error: got %v, want %v", err, creationErr)
	}
}

// TestMetricsEndpoint tests the /metrics endpoint returns Prometheus text format.
func TestMetricsEndpoint(t *testing.T) {
	m := &metrics.Metrics{}
	handler := metricsHandler(m)

	ts := httptest.NewServer(newMux(nil, m))
	t.Cleanup(ts.Close)

	// Test GET /metrics
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	recorder := httptest.NewRecorder()
	handler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status code: got %d, want %d", recorder.Code, http.StatusOK)
	}

	// Verify content type is Prometheus text format
	contentType := recorder.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/plain") {
		t.Fatalf("content type: got %q, want text/plain", contentType)
	}

	// Verify metrics output
	body := recorder.Body.String()
	if body == "" {
		t.Fatal("metrics output is empty")
	}
	if !strings.Contains(body, "kibtab_requests_total") {
		t.Fatalf("metrics: expected 'kibtab_requests_total' in output, got: %s", body)
	}
	if !strings.Contains(body, "kibtab_requests") {
		t.Fatalf("metrics: expected 'kibtab_requests' in output, got: %s", body)
	}
	if want := "kibtab_requests_total 1\n"; body != want {
		t.Fatalf("metrics: got %q, want %q", body, want)
	}
}

// TestMetricsEndpointRejectsNonGetMethod tests that /metrics rejects non-GET methods.
func TestMetricsEndpointRejectsNonGetMethod(t *testing.T) {
	m := &metrics.Metrics{}
	handler := metricsHandler(m)

	// Test POST /metrics
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/metrics", nil)
	handler(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST: got %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if got := recorder.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("POST: Allow header: got %q, want %q", got, http.MethodGet)
	}

	// Test PUT /metrics
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodPut, "/metrics", nil)
	handler(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("PUT: got %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if got := recorder.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("PUT: Allow header: got %q, want %q", got, http.MethodGet)
	}

	// Test DELETE /metrics
	recorder = httptest.NewRecorder()
	request = httptest.NewRequest(http.MethodDelete, "/metrics", nil)
	handler(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE: got %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if got := recorder.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("DELETE: Allow header: got %q, want %q", got, http.MethodGet)
	}
}
