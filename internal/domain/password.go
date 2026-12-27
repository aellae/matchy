package domain

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minPassword = 8
	maxPassword = 128
)

var (
	withoutAccents = strings.NewReplacer(
		"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a", "ą", "a",
		"ç", "c", "ć", "c", "č", "c", "è", "e", "é", "e", "ê", "e", "ë", "e", "ę", "e",
		"ì", "i", "í", "i", "î", "i", "ï", "i", "ł", "l", "ñ", "n", "ń", "n",
		"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o", "ś", "s", "š", "s",
		"ù", "u", "ú", "u", "û", "u", "ü", "u", "ý", "y", "ÿ", "y", "ź", "z", "ż", "z", "ž", "z",
		"ß", "ss", "æ", "ae", "œ", "oe",
		"ā", "a", "ă", "a", "đ", "d", "ď", "d", "ð", "d", "ē", "e", "ė", "e", "ě", "e", "ğ", "g", "ģ", "g",
		"ħ", "h", "ı", "i", "ī", "i", "į", "i", "ķ", "k", "ļ", "l", "ĺ", "l", "ľ", "l", "ņ", "n", "ň", "n",
		"ō", "o", "ő", "o", "ř", "r", "ŕ", "r", "ş", "s", "ș", "s", "ţ", "t", "ț", "t", "ť", "t",
		"ū", "u", "ů", "u", "ű", "u", "ų", "u", "ŵ", "w", "ŷ", "y", "þ", "th",
	)
	withoutSwaps = strings.NewReplacer(
		"0", "o", "1", "i", "3", "e", "4", "a", "5", "s", "7", "t", "8", "b", "@", "a", "$", "s", "!", "i",
	)
	withSwappedL = strings.NewReplacer("1", "l", "!", "l")
)

// PasswordProblem says what is wrong with a password, or returns "". A word
// stays easy to guess with a capital, some digits around it or a 0 for an o, so
// those are undone before the word is looked up. Several words together are fine.
func PasswordProblem(password string, owner Account, common func(string) bool) string {
	switch n := utf8.RuneCountInString(password); {
	case !utf8.ValidString(password):
		return "This password contains unreadable characters."
	case n < minPassword:
		return "Use at least 8 characters."
	case n > maxPassword:
		return "Use at most 128 characters."
	}

	distinct := map[rune]bool{}
	for _, r := range password {
		distinct[r] = true
	}
	if len(distinct) < 5 {
		return "Use more different characters."
	}

	personal := map[string]bool{}
	emailName, _, _ := strings.Cut(owner.Email, "@")
	for _, own := range []string{owner.Username, owner.FirstName, owner.LastName, owner.FirstName + owner.LastName, owner.Email, emailName} {
		personal[plain(own)] = true
	}
	for _, word := range disguises(password) {
		if len(word) < 3 {
			return "Use more letters: numbers and symbols alone are easy to guess."
		}
		if personal[word] {
			return "Don't use your own name, username or email."
		}
		if common(word) {
			return "This is a common word or password. Try a few words together."
		}
	}
	return ""
}

func plain(s string) string { return withoutAccents.Replace(strings.ToLower(s)) }

// disguises returns the words that a password might be hiding.
func disguises(password string) []string {
	notLetter := func(r rune) bool { return !unicode.IsLetter(r) }
	p := plain(password)
	found := []string{p}
	for _, core := range []string{
		p, strings.TrimFunc(p, notLetter), strings.TrimLeftFunc(p, notLetter), strings.TrimRightFunc(p, notLetter),
	} {
		found = append(found, core, withoutSwaps.Replace(core), withoutSwaps.Replace(withSwappedL.Replace(core)))
	}
	return found
}
