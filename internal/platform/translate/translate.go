// Package translate puts what the server says to people into their language. The
// English text is the key, so the code stays readable and a missing translation
// is shown in English instead of breaking anything.
package translate

import (
	"fmt"
	"regexp"
	"strings"

	"matchy/internal/domain"
)

var texts = map[domain.Language]map[string]string{domain.Italian: italian}

// pattern recognises a finished message that was built from a format.
type pattern struct {
	made   *regexp.Regexp
	format string
}

var verb = regexp.MustCompile(`%[sd]`)

var patterns = func() map[domain.Language][]pattern {
	all := map[domain.Language][]pattern{}
	for language, known := range texts {
		for english, translated := range known {
			if verb.MatchString(english) {
				made := verb.ReplaceAllString(regexp.QuoteMeta(english), "(.+)")
				all[language] = append(all[language], pattern{regexp.MustCompile("^" + made + "$"), translated})
			}
		}
	}
	return all
}()

// Format translates a format and fills it in.
func Format(language domain.Language, format string, args ...any) string {
	if translated, ok := texts[language][format]; ok {
		format = translated
	}
	return fmt.Sprintf(format, args...)
}

// Message translates a finished message, such as the one of a domain.Error. The
// domain knows nothing about languages, so the values in it are found again
// here. They keep their order in every language.
func Message(language domain.Language, message string) string {
	if translated, ok := texts[language][message]; ok {
		return translated
	}
	for _, p := range patterns[language] {
		if values := p.made.FindStringSubmatch(message); values != nil {
			return fill(p.format, values[1:])
		}
	}
	return message
}

// fill puts the values in from left to right.
func fill(format string, values []string) string {
	var out strings.Builder
	for _, value := range values {
		at := verb.FindStringIndex(format)
		if at == nil {
			break
		}
		out.WriteString(format[:at[0]] + value)
		format = format[at[1]:]
	}
	return out.String() + format
}
