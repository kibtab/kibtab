package http

import (
	"encoding/json"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kibtab/kibtab/internal/core/domain"
)

// frozenFixture holds one answer for each port of the transport.
type frozenFixture struct {
	registry fakeRegistry
	rows     fakeRows
	audit    *fakeAudit
	sync     *fakeSync
}

// newFrozenFixture returns a fixture with one table, one row, one audit
// entry, and one written row.
func newFrozenFixture() frozenFixture {
	meta := domain.TableMetadata{
		Name: "users", Fields: []string{"name"}, Version: 3,
	}
	return frozenFixture{
		registry: fakeRegistry{
			tables: []domain.TableMetadata{meta},
			meta:   meta,
		},
		rows: fakeRows{cells: []domain.CellValue{
			{Field: "k", Value: "1"},
			{Field: "name", Value: "alice"},
		}},
		audit: &fakeAudit{entries: []domain.AuditRow{{
			Table: "users", Row: "1", Field: "name", User: "rita",
			OldValue: "bob", NewValue: "alice",
			ChangedAt: time.Date(2026, time.October, 29, 12, 0, 0, 0,
				time.UTC),
		}}},
		sync: &fakeSync{result: domain.SyncResult{
			RowResults: []domain.RowResult{{Row: "1", Version: 4}},
		}},
	}
}

// handler builds the transport over the fixture.
func (f frozenFixture) handler() nethttp.Handler {
	return NewHandler(f.registry, f.rows, f.audit, f.sync, discardLogger())
}

// send sends one request through the handler. It sets the JSON content
// type when the request holds a body.
func send(handler nethttp.Handler, method, path, body string) *httptest.ResponseRecorder {
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, path, reader)
	if body != "" {
		request.Header.Set("Content-Type", contentTypeJSON)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// checkFrozenError asserts the status, the code, and the exact body
// shape of one failed request.
func checkFrozenError(t *testing.T, recorder *httptest.ResponseRecorder,
	status int, code string) {
	t.Helper()

	if recorder.Code != status {
		t.Fatalf("status: got %d, want %d", recorder.Code, status)
	}
	checkHeader(t, recorder, "Content-Type", contentTypeJSON)

	var object map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &object); err != nil {
		t.Fatalf("decode the body: %v", err)
	}
	checkFrozenKeys(t, "error body", object, "code", "message")

	var response ErrorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode the response: %v", err)
	}
	if response.Code != code {
		t.Fatalf("code: got %q, want %q", response.Code, code)
	}
	if response.Message == "" {
		t.Fatal("message: got an empty value")
	}
}

// checkFrozenKeys asserts that an object holds exactly the named keys.
func checkFrozenKeys(t *testing.T, label string,
	object map[string]json.RawMessage, keys ...string) {
	t.Helper()

	if len(object) != len(keys) {
		t.Fatalf("%s: got %d keys, want %d", label, len(object), len(keys))
	}
	for _, key := range keys {
		if _, ok := object[key]; !ok {
			t.Fatalf("%s: misses the key %q", label, key)
		}
	}
}
