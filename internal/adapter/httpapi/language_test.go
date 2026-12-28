package httpapi

import (
	"net/http/httptest"
	"testing"

	"matchy/internal/domain"
)

func TestLanguage(t *testing.T) {
	for _, c := range []struct {
		cookie, accept string
		want           domain.Language
	}{
		{"", "", "en"},
		{"", "it-IT,it;q=0.9,en;q=0.8", "it"},
		{"", "fr-FR, IT;q=0.5, en;q=0.4", "it"},
		{"", "en-GB,it;q=0.9", "en"},
		{"", "tlh", "en"},
		{"en", "it", "en"},
		{"it", "en", "it"},
		{"<script>", "it", "it"},
	} {
		r := httptest.NewRequest("GET", "/api/nothing", nil)
		r.Header.Set("Accept-Language", c.accept)
		if c.cookie != "" {
			r.Header.Set("Cookie", languageCookie+"="+c.cookie)
		}
		if got := language(r); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}

func TestErrorsAreTranslated(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "it")
	w := httptest.NewRecorder()
	p := domain.Problems{}
	p.Add("minAge", "Choose a number from 18 to 120.")
	(&server{}).fail(w, r, p.Err())
	if e := readError(t, w); e.Code != "invalid" || e.Message != "Alcuni campi vanno ricontrollati." || e.Fields["minAge"] != "Scegli un numero da 18 a 120." {
		t.Errorf("%+v", e)
	}
}
