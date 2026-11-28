package http

import (
	"errors"
	nethttp "net/http"
	"strings"
	"testing"

	"github.com/kibtab/kibtab/internal/core/domain"
)

func TestFrozenErrors(t *testing.T) {
	conflict := domain.ConflictError{Table: "users", Row: "1", Want: 3, Got: 2}
	broken := fakeRegistry{err: errors.New("boom"),
		metadataErr: errors.New("boom")}
	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		registry *fakeRegistry
		sync     *fakeSync
		status   int
		code     string
	}{
		{
			name:   "invalid JSON body",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body:   "{",
			status: nethttp.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name:   "empty row key",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body:   `{"version":3,"cells":[]}`,
			status: nethttp.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name:   "field outside the table",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body: `{"version":3,"key":"1",` +
				`"cells":[{"field":"nope","value":"alice"}]}`,
			status: nethttp.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name:   "empty audit field",
			method: nethttp.MethodGet,
			path:   "/v1/tables/users/rows/1/audit",
			status: nethttp.StatusBadRequest,
			code:   "invalid_request",
		},
		{
			name:   "stale version",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body:   `{"version":3,"key":"1"}`,
			sync: &fakeSync{result: domain.SyncResult{
				RowResults: []domain.RowResult{
					{Row: "1", Version: 3, Error: conflict},
				},
			}},
			status: nethttp.StatusConflict,
			code:   "conflict",
		},
		{
			name:   "body above the limit",
			method: nethttp.MethodPost,
			path:   "/v1/tables/users/rows",
			body: `{"version":3,"key":"` +
				strings.Repeat("a", maxBodyBytes) + `"}`,
			status: nethttp.StatusRequestEntityTooLarge,
			code:   "payload_too_large",
		},
		{
			name:     "failed port",
			method:   nethttp.MethodGet,
			path:     "/v1/tables",
			registry: &broken,
			status:   nethttp.StatusInternalServerError,
			code:     "internal_error",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := newFrozenFixture()
			if test.registry != nil {
				fixture.registry = *test.registry
			}
			if test.sync != nil {
				fixture.sync = test.sync
			}

			recorder := send(fixture.handler(), test.method, test.path,
				test.body)

			checkFrozenError(t, recorder, test.status, test.code)
		})
	}
}
