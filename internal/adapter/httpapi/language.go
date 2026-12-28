package httpapi

import (
	"net/http"
	"strings"

	"matchy/internal/domain"
)

// languageCookie is written by the page when somebody chooses a language. It
// holds nothing else.
const languageCookie = "matchy_language"

// language is the one somebody chose, or else the first one of their browser
// that we speak. web/src/i18n/language.ts follows the same steps.
func language(r *http.Request) domain.Language {
	if c, err := r.Cookie(languageCookie); err == nil {
		if known := knownLanguage(c.Value); known != "" {
			return known
		}
	}
	// Browsers list the languages with the best one first.
	for part := range strings.SplitSeq(r.Header.Get("Accept-Language"), ",") {
		tag, _, _ := strings.Cut(part, ";")
		main, _, _ := strings.Cut(strings.TrimSpace(tag), "-")
		if known := knownLanguage(strings.ToLower(main)); known != "" {
			return known
		}
	}
	return domain.English
}

func knownLanguage(code string) domain.Language {
	switch l := domain.Language(code); l {
	case domain.English, domain.Italian:
		return l
	}
	return ""
}
