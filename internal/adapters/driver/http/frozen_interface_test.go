package http

import (
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kibtab/kibtab/internal/core/domain"
)

// The public interface of Kibtab is frozen at v1.0.0. This suite pins
// each element of the REST interface: the path, the method, the JSON
// field name, the status code, and the error code. A change to one
// element fails the suite. A change to the interface needs a MAJOR
// version. Read the REST interface definition in openapi.yaml for the
// frozen form.

func TestFrozenRoutes(t *testing.T) {
	const (
		rowBody = `{"version":3,"key":"1",` +
			`"cells":[{"field":"name","value":"alice"}]}`
		cellBody = `{"delta":[{"row":"1","field":"name",` +
			`"value":"alice","version":3}]}`
		writeAck = `{"rows":[{"key":"1","version":4}]}`
	)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		want   string
	}{
		{
			name:   "GET /v1/tables",
			method: nethttp.MethodGet,
			path:   "/v1/tables",
			want:   `{"tables":[{"name":"users","fields":["name"],"version":3}]}`,
		},
		{
			name:   "GET /v1/tables/{table}/rows",
			method: nethttp.MethodGet,
			path:   "/v1/tables/users/rows",
			want:   `{"rows":[{"key":"1","cells":[{"field":"name","value":"alice"}]}]}`,
		},
		{
			name:   "GET /v1/tables/{table}/rows/{row}/audit",
			method: nethttp.MethodGet,
			path:   "/v1/tables/users/rows/1/audit?field=name",
			want: `{"audit":[{"field":"name","user":"rita",` +
				`"old_value":"bob","new_value":"alice",` +
				`"changed_at":"2026-10-29T12:00:00Z"}]}`,
		},
		{
			name:   "POST /v1/tables/{table}/rows",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body:   rowBody,
			want:   writeAck,
		},
		{
			name:   "POST /v1/tables/{table}/cells",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/cells",
			body:   cellBody,
			want:   writeAck,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := send(newFrozenFixture().handler(),
				test.method, test.path, test.body)

			if recorder.Code != nethttp.StatusOK {
				t.Fatalf("status: got %d, want %d", recorder.Code,
					nethttp.StatusOK)
			}
			checkHeader(t, recorder, "Content-Type", contentTypeJSON)
			if got := recorder.Header().Get("X-Request-Id"); got == "" {
				t.Fatal("X-Request-Id: got no value")
			}
			if got := recorder.Body.String(); got != test.want {
				t.Fatalf("body: got %s, want %s", got, test.want)
			}
		})
	}
}

func TestFrozenRouteRejectsAnotherMethod(t *testing.T) {
	for _, test := range frozenPaths() {
		t.Run(test.name+" via DELETE", func(t *testing.T) {
			recorder := send(newFrozenFixture().handler(),
				nethttp.MethodDelete, test.path, "")

			if recorder.Code != nethttp.StatusMethodNotAllowed {
				t.Fatalf("status: got %d, want %d", recorder.Code,
					nethttp.StatusMethodNotAllowed)
			}
		})
	}
}

func TestFrozenRouteRejectsAnotherPath(t *testing.T) {
	recorder := send(newFrozenFixture().handler(), nethttp.MethodGet,
		"/v1/tables/users/rows/1/nope", "")

	if recorder.Code != nethttp.StatusNotFound {
		t.Fatalf("status: got %d, want %d", recorder.Code,
			nethttp.StatusNotFound)
	}
}

// frozenPaths returns the path of each frozen route.
func frozenPaths() []struct{ name, path string } {
	return []struct{ name, path string }{
		{name: "GET /v1/tables", path: "/v1/tables"},
		{name: "GET /v1/tables/{table}/rows", path: "/v1/tables/users/rows"},
		{name: "GET /v1/tables/{table}/rows/{row}/audit",
			path: "/v1/tables/users/rows/1/audit?field=name"},
		{name: "POST /v1/tables/{table}/rows", path: "/v1/tables/users/rows"},
		{name: "POST /v1/tables/{table}/cells", path: "/v1/tables/users/cells"},
	}
}

func TestFrozenRequestFields(t *testing.T) {
	want := domain.CellDelta{
		Row: "1", Field: "name", Value: "alice", Version: 3,
	}
	tests := []struct {
		name string
		path string
		body string
	}{
		{
			name: "POST /v1/tables/{table}/rows",
			path: "/v1/tables/users/rows",
			body: `{"version":3,"key":"1",` +
				`"cells":[{"field":"name","value":"alice"}]}`,
		},
		{
			name: "POST /v1/tables/{table}/cells",
			path: "/v1/tables/users/cells",
			body: `{"delta":[{"row":"1","field":"name",` +
				`"value":"alice","version":3}]}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newFrozenFixture()

			recorder := send(fixture.handler(), nethttp.MethodPost,
				test.path, test.body)

			if recorder.Code != nethttp.StatusOK {
				t.Fatalf("status: got %d, want %d", recorder.Code,
					nethttp.StatusOK)
			}
			if fixture.sync.payload.Table != "users" {
				t.Fatalf("table: got %q, want %q",
					fixture.sync.payload.Table, "users")
			}
			if len(fixture.sync.payload.Delta) != 1 ||
				fixture.sync.payload.Delta[0] != want {
				t.Fatalf("delta: got %+v, want %+v",
					fixture.sync.payload.Delta, want)
			}
		})
	}
}

func TestFrozenUserHeader(t *testing.T) {
	fixture := newFrozenFixture()
	body := `{"delta":[{"row":"1","field":"name",` +
		`"value":"alice","version":3}]}`
	request := httptest.NewRequest(nethttp.MethodPost,
		"/v1/tables/users/cells", strings.NewReader(body))
	request.Header.Set("Content-Type", contentTypeJSON)
	request.Header.Set("X-Kibtab-User", "rita")
	recorder := httptest.NewRecorder()

	fixture.handler().ServeHTTP(recorder, request)

	if recorder.Code != nethttp.StatusOK {
		t.Fatalf("status: got %d, want %d", recorder.Code,
			nethttp.StatusOK)
	}
	if fixture.sync.payload.User != "rita" {
		t.Fatalf("user: got %q, want %q", fixture.sync.payload.User, "rita")
	}
}
