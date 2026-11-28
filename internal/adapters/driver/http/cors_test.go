package http

import (
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// checkHeader asserts one response header.
func checkHeader(t *testing.T, recorder *httptest.ResponseRecorder, key, want string) {
	t.Helper()

	if got := recorder.Header().Get(key); got != want {
		t.Fatalf("%s: got %q, want %q", key, got, want)
	}
}

func TestCORSPreflight(t *testing.T) {
	handler := NewHandler(fakeRegistry{}, fakeRows{}, &fakeAudit{}, &fakeSync{},
		discardLogger())
	request := httptest.NewRequest(nethttp.MethodOptions, "/v1/tables", nil)
	request.Header.Set("Origin", "https://localhost:3000")
	request.Header.Set("Access-Control-Request-Headers",
		"content-type, x-kibtab-user")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != nethttp.StatusNoContent {
		t.Fatalf("status: got %d, want %d", recorder.Code,
			nethttp.StatusNoContent)
	}
	checkHeader(t, recorder, "Access-Control-Allow-Origin",
		"https://localhost:3000")
	checkHeader(t, recorder, "Access-Control-Allow-Methods", corsMethods)
	checkHeader(t, recorder, "Access-Control-Allow-Headers",
		strings.Join(corsHeaders, ", "))
}

// TestCORSAllowsTheUserHeader tests that the policy allows each header of a
// write. A browser drops a request when the list misses one header.
func TestCORSAllowsTheUserHeader(t *testing.T) {
	allowed := strings.ToLower(strings.Join(corsHeaders, ", "))
	for _, name := range []string{"content-type", "x-kibtab-user"} {
		if !strings.Contains(allowed, name) {
			t.Fatalf("Access-Control-Allow-Headers misses %q: %q", name, allowed)
		}
	}
}

func TestCORSRequestWithOrigin(t *testing.T) {
	handler := NewHandler(fakeRegistry{}, fakeRows{}, &fakeAudit{}, &fakeSync{},
		discardLogger())
	request := httptest.NewRequest(nethttp.MethodGet, "/v1/tables", nil)
	request.Header.Set("Origin", "https://contoso.example")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != nethttp.StatusOK {
		t.Fatalf("status: got %d, want %d", recorder.Code, nethttp.StatusOK)
	}
	checkHeader(t, recorder, "Access-Control-Allow-Origin",
		"https://contoso.example")
}

func TestCORSNoOrigin(t *testing.T) {
	handler := NewHandler(fakeRegistry{}, fakeRows{}, &fakeAudit{}, &fakeSync{},
		discardLogger())
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder,
		httptest.NewRequest(nethttp.MethodGet, "/v1/tables", nil))

	if recorder.Code != nethttp.StatusOK {
		t.Fatalf("status: got %d, want %d", recorder.Code, nethttp.StatusOK)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin: got %q, want empty", got)
	}
}
