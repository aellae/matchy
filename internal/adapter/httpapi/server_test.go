package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"matchy/internal/domain"
	"matchy/internal/usecase"
)

const testURL = "https://matchy.example"

type fixture struct {
	http.Handler
	logs *bytes.Buffer
}

func newFixture(ping error) fixture {
	logs := &bytes.Buffer{}
	return fixture{New(Options{
		Log:     slog.New(slog.NewTextHandler(logs, nil)),
		BaseURL: testURL,
		Now:     time.Now,
		// The routes only need them to exist.
		Accounts: &usecase.Accounts{}, Profiles: &usecase.Profiles{},
		Ping: func(context.Context) error { return ping },
		Web: fstest.MapFS{
			"index.html":    {Data: []byte("<title>Matchy</title>")},
			"assets/app.js": {Data: []byte("1")},
		},
	}), logs}
}

func (f fixture) do(method, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("Origin", testURL)
	f.ServeHTTP(w, r)
	return w
}

func readError(t *testing.T, w *httptest.ResponseRecorder) errorBody {
	t.Helper()
	var body struct{ Error errorBody }
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("not an error body: %q", w.Body)
	}
	return body.Error
}

func TestRoutes(t *testing.T) {
	f := newFixture(nil)
	for _, c := range []struct {
		method, target string
		status         int
		contains       string
	}{
		{"GET", "/api/health", 200, `"ok"`},
		{"GET", "/api/nothing", 404, `"not_found"`},
		{"POST", "/api/health", 405, `"method_not_allowed"`},
		{"GET", "/", 200, "Matchy"},
		{"GET", "/index.html", 200, "Matchy"},
		{"GET", "/profile/mochi", 200, "Matchy"},
		{"GET", "/assets/app.js", 200, "1"},
		{"GET", "/assets/gone.js", 404, "Not found"},
		{"GET", "/assets", 200, "Matchy"},
		{"POST", "/", 405, ""},
	} {
		w := f.do(c.method, c.target)
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.contains) {
			t.Errorf("%s %s: got %d %q", c.method, c.target, w.Code, w.Body)
		}
		if w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s %s: security headers are missing", c.method, c.target)
		}
	}
	if allow := f.do("POST", "/api/health").Header().Get("Allow"); allow != "GET" {
		t.Errorf("Allow = %q", allow)
	}
}

func TestHealthHidesTheReason(t *testing.T) {
	f := newFixture(errors.New("secret-host refused"))
	w := f.do("GET", "/api/health")
	if w.Code != http.StatusServiceUnavailable || strings.Contains(w.Body.String(), "secret-host") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if !strings.Contains(f.logs.String(), "secret-host") {
		t.Error("the reason should be in the log")
	}
}

func testServer(logs *bytes.Buffer) *server {
	return &server{log: slog.New(slog.NewTextHandler(logs, nil))}
}

func TestErrorsBecomeResponses(t *testing.T) {
	logs := &bytes.Buffer{}
	s := testServer(logs)
	run := func(err error) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		s.handle(func(http.ResponseWriter, *http.Request) error { return err }).
			ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
		return w
	}

	for kind, want := range kinds {
		w := run(fmt.Errorf("context: %w", domain.NewError(kind, "Readable.")))
		if e := readError(t, w); w.Code != want.status || e.Code != want.code || e.Message != "Readable." {
			t.Errorf("kind %d: got %d %+v", kind, w.Code, e)
		}
	}
	if logs.Len() != 0 {
		t.Errorf("expected failures should not be logged as errors: %s", logs)
	}

	w := run(errors.New("pq: relation users"))
	if w.Code != 500 || strings.Contains(w.Body.String(), "relation") {
		t.Errorf("an unexpected error leaked: %d %q", w.Code, w.Body)
	}
	if !strings.Contains(logs.String(), "relation users") {
		t.Error("an unexpected error must be logged")
	}
}

func TestPanicBecomes500(t *testing.T) {
	logs := &bytes.Buffer{}
	w := httptest.NewRecorder()
	testServer(logs).observe(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("private detail") })).
		ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || strings.Contains(w.Body.String(), "private detail") {
		t.Errorf("got %d %q", w.Code, w.Body)
	}
	if !strings.Contains(logs.String(), "private detail") {
		t.Error("the panic must be logged")
	}
}

func TestReadJSON(t *testing.T) {
	read := func(contentType, body string) error {
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		r.Header.Set("Content-Type", contentType)
		var dst struct{ Name string }
		return readJSON(httptest.NewRecorder(), r, &dst)
	}
	if err := read("application/json; charset=utf-8", `{"name":"mochi"}`); err != nil {
		t.Errorf("a valid body was refused: %v", err)
	}
	for name, c := range map[string]struct {
		contentType, body string
		kind              domain.Kind
	}{
		"form":          {"application/x-www-form-urlencoded", `{"name":"a"}`, domain.KindInvalid},
		"empty":         {"application/json", ``, domain.KindInvalid},
		"broken":        {"application/json", `{"name":`, domain.KindInvalid},
		"wrong type":    {"application/json", `{"name":1}`, domain.KindInvalid},
		"unknown field": {"application/json", `{"name":"a","admin":true}`, domain.KindInvalid},
		"two values":    {"application/json", `{"name":"a"}{}`, domain.KindInvalid},
		"too large":     {"application/json", `{"name":"` + strings.Repeat("a", maxJSONBytes) + `"}`, domain.KindTooLarge},
	} {
		if err := read(c.contentType, c.body); !domain.IsKind(err, c.kind) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
