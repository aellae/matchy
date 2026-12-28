package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"matchy/internal/domain"
	"matchy/internal/platform/translate"
)

const maxJSONBytes = 64 << 10

// errorBody is what every failed API call returns.
type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

var kinds = map[domain.Kind]struct {
	status int
	code   string
}{
	domain.KindInvalid:         {http.StatusUnprocessableEntity, "invalid"},
	domain.KindUnauthenticated: {http.StatusUnauthorized, "unauthenticated"},
	domain.KindForbidden:       {http.StatusForbidden, "forbidden"},
	domain.KindNotFound:        {http.StatusNotFound, "not_found"},
	domain.KindConflict:        {http.StatusConflict, "conflict"},
	domain.KindTooLarge:        {http.StatusRequestEntityTooLarge, "too_large"},
	domain.KindRateLimited:     {http.StatusTooManyRequests, "rate_limited"},
}

// handler is an HTTP handler that may fail. Routes return their errors instead
// of writing them, so all errors are translated in one place.
type handler func(w http.ResponseWriter, r *http.Request) error

func (s *server) handle(h handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			s.fail(w, r, err)
		}
	})
}

func (s *server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var expected *domain.Error
	if errors.As(err, &expected) {
		if k, ok := kinds[expected.Kind]; ok {
			code := k.code
			if expected.Code != "" {
				code = expected.Code
			}
			s.writeError(w, r, k.status, errorBody{code, expected.Message, expected.Fields})
			return
		}
	}
	if r.Context().Err() != nil {
		return // The visitor left, so there is nobody to answer.
	}
	s.log.Error("request failed", "id", w.Header().Get(requestIDHeader),
		"method", r.Method, "route", r.Pattern, "error", err)
	s.internalError(w, r)
}

func (s *server) internalError(w http.ResponseWriter, r *http.Request) {
	s.writeError(w, r, http.StatusInternalServerError,
		errorBody{Code: "internal", Message: "Something went wrong on our side. Please try again."})
}

// writeError is the one place where errors get the language of the reader.
func (s *server) writeError(w http.ResponseWriter, r *http.Request, status int, body errorBody) {
	to := language(r)
	body.Message = translate.Message(to, body.Message)
	fields := make(map[string]string, len(body.Fields))
	for name, message := range body.Fields {
		fields[name] = translate.Message(to, message)
	}
	body.Fields = fields
	writeJSON(s.log, w, status, map[string]errorBody{"error": body})
}

func writeJSON(log *slog.Logger, w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)
	if err != nil {
		log.Error("encoding a response", "error", err)
		status = http.StatusInternalServerError
		data = []byte(`{"error":{"code":"internal","message":"Something went wrong on our side."}}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}

// readJSON decodes a request body into dst. It refuses anything unexpected:
// other content types, unknown fields, several values, very large bodies.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		return domain.NewError(domain.KindInvalid, "This request must be sent as JSON.")
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBytes))
	dec.DisallowUnknownFields()
	err = dec.Decode(dst)
	if err == nil {
		// A second value, or trailing garbage, must not pass unnoticed.
		if err = dec.Decode(new(json.RawMessage)); errors.Is(err, io.EOF) {
			return nil
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return domain.NewError(domain.KindTooLarge, "This request is too large.")
	}
	return domain.NewError(domain.KindInvalid, "This request could not be read.")
}
