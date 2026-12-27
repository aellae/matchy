// Package placedata holds cities and districts of the world. See SOURCES.md.
package placedata

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"matchy/internal/domain"
)

//go:embed places.tsv.gz
var packed []byte

// Load unpacks every place.
func Load() ([]domain.Place, error) {
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("unpacking places: %w", err)
	}
	var places []domain.Place
	lines := bufio.NewScanner(r)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		f := strings.Split(lines.Text(), "\t")
		if len(f) != 9 {
			return nil, fmt.Errorf("place %d has %d columns", len(places), len(f))
		}
		id, err1 := strconv.Atoi(f[0])
		lat, err2 := strconv.ParseFloat(f[4], 64)
		lon, err3 := strconv.ParseFloat(f[5], 64)
		people, err4 := strconv.Atoi(f[6])
		if err := errors.Join(err1, err2, err3, err4); err != nil {
			return nil, fmt.Errorf("place %d: %w", len(places), err)
		}
		places = append(places, domain.Place{ID: id, Name: f[1], Region: f[2], Country: f[3],
			Point: domain.Point{Latitude: lat, Longitude: lon}, Population: people, District: f[7] == "1",
			SearchNames: strings.Split(f[8], "|")})
	}
	return places, lines.Err()
}
