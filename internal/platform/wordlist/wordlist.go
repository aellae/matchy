// Package wordlist knows common passwords and the everyday words of nine
// languages. See SOURCES.md for where they come from.
package wordlist

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"slices"
	"strings"
)

//go:embed words.txt.gz
var packed []byte

// List is a sorted list of words.
type List []string

// Load unpacks the words. It takes a moment, so do it once, at startup.
func Load() (List, error) {
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("unpacking the word list: %w", err)
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("unpacking the word list: %w", err)
	}
	return strings.Split(string(data), "\n"), nil
}

// Contains reports whether word, in lowercase and without accents, is listed.
func (l List) Contains(word string) bool {
	_, found := slices.BinarySearch(l, word)
	return found
}
