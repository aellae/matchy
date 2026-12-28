package httpapi

import (
	"crypto/rand"
	"errors"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

const requestIDHeader = "X-Request-Id"

// contentPolicy lets pages load only our own files. `data:` and `blob:` images
// are needed for previews of pictures that haven't been uploaded yet. The
// address of the WebSocket is spelled out, because not every browser counts it
// as 'self'. The only other host is the one with the pictures of the map.
func contentPolicy(baseURL string) string {
	return "default-src 'self'; connect-src 'self' ws" + strings.TrimPrefix(baseURL, "http") + "; " +
		"img-src 'self' data: blob: https://tile.openstreetmap.org; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
}

func (s *server) securityHeaders(next http.Handler) http.Handler {
	policy := contentPolicy(s.baseURL)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", policy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "geolocation=(self), camera=(self), microphone=(self)")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if s.https {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// recorder remembers the status, for the log and for recovery.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(b)
}

// Unwrap lets the standard library, and later WebSockets, reach the original.
func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// observe gives each request an id, writes one log line for it, and turns a
// panic into a 500 so that one bad request can't stop the server.
func (s *server) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, id, rec := time.Now(), rand.Text(), &recorder{ResponseWriter: w}
		w.Header().Set(requestIDHeader, id)
		defer func() {
			if v := recover(); v != nil {
				if err, ok := v.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(v) // The standard way to drop a connection on purpose.
				}
				s.log.Error("panic", "id", id, "value", v, "stack", string(debug.Stack()))
				if rec.status != 0 {
					// Half an answer is already sent: cut it, so that it
					// can't be mistaken for a complete one.
					panic(http.ErrAbortHandler)
				}
				s.internalError(rec, r)
			}
			// The route, not the address: addresses can contain private data.
			s.log.Info("request", "id", id, "method", r.Method, "route", r.Pattern,
				"status", rec.status, "ms", time.Since(start).Milliseconds())
		}()
		next.ServeHTTP(rec, r)
	})
}
