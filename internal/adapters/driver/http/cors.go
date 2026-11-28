package http

import (
	nethttp "net/http"
	"strings"
)

// corsMethods is the value of Access-Control-Allow-Methods.
const corsMethods = "GET, POST, OPTIONS"

// corsHeaders holds each request header that a cross-origin client sends.
// The taskpane sends the JSON body and the user of a write.
var corsHeaders = []string{"Content-Type", headerUser}

// cors sets the CORS headers of the Office.js policy and it answers a
// preflight request with 204. The origin of a taskpane is not fixed, so
// the middleware reflects the origin that the request names.
func cors(next nethttp.Handler) nethttp.Handler {
	return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", corsMethods)
			w.Header().Set("Access-Control-Allow-Headers",
				strings.Join(corsHeaders, ", "))
		}
		if r.Method == nethttp.MethodOptions {
			w.WriteHeader(nethttp.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
