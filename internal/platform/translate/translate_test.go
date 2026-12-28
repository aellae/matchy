package translate

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"matchy/internal/domain"
)

func TestTranslating(t *testing.T) {
	for english, want := range map[string]string{
		"Please sign in first.":                           "Prima accedi.",
		"Choose a number from 18 to 120.":                 "Scegli un numero da 18 a 120.",
		"Open Matchy at https://a.example and try again.": "Apri Matchy da https://a.example e riprova.",
		"Nobody translated this.":                         "Nobody translated this.",
	} {
		if got := Message(domain.Italian, english); got != want {
			t.Errorf("%q: %q, want %q", english, got, want)
		}
		if got := Message(domain.English, english); got != english {
			t.Errorf("English changed: %q", got)
		}
	}
	if got := Format(domain.Italian, "Hi %s,", "100%s"); got != "Ciao 100%s," {
		t.Errorf("a name is only text: %q", got)
	}
}

// sentence matches what is written for people: a capital, then more words. Logs
// and internal errors start with a small letter.
var sentence = regexp.MustCompile(`^[A-Z][a-z'’]* .*[a-z]`)

// Every sentence in the code has a translation, and every translation is used.
func TestNothingIsMissing(t *testing.T) {
	used := map[string]bool{}
	for _, layer := range []string{"domain", "usecase", "adapter"} {
		err := filepath.WalkDir(filepath.Join("..", "..", layer), func(path string, _ fs.DirEntry, err error) error {
			if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(file, func(n ast.Node) bool {
				literal, ok := n.(*ast.BasicLit)
				if !ok || literal.Kind != token.STRING {
					return true
				}
				text, err := strconv.Unquote(literal.Value)
				if err != nil || !sentence.MatchString(text) {
					return true
				}
				used[text] = true
				if italian[text] == "" {
					t.Errorf("%s: no translation for %q", path, text)
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for english, translated := range italian {
		if !used[english] {
			t.Errorf("no longer used: %q", english)
		}
		if !slices.Equal(verb.FindAllString(english, -1), verb.FindAllString(translated, -1)) {
			t.Errorf("other values than the original: %q", translated)
		}
	}
}
