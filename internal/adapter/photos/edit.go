package photos

import (
	"bytes"
	"image"
	"image/draw"
	"image/jpeg"
	"io"
	"math"

	"github.com/google/uuid"

	"matchy/internal/domain"
)

// filters holds one colour matrix per filter: a row for red, green and blue,
// each with the shares of red, green, blue and a constant. The client previews
// with the same numbers, in web/src/pages/profile/edit.ts.
var filters = map[string][3][4]float64{
	"mono":   {{0.299, 0.587, 0.114, 0}, {0.299, 0.587, 0.114, 0}, {0.299, 0.587, 0.114, 0}},
	"warm":   {{1.1, 0.05, 0, 0.02}, {0, 1.02, 0, 0.01}, {0, 0, 0.85, 0}},
	"cool":   {{0.88, 0, 0, 0}, {0, 1, 0.03, 0}, {0, 0.05, 1.1, 0.02}},
	"bright": {{1.15, 0, 0, 0.03}, {0, 1.15, 0, 0.03}, {0, 0, 1.15, 0.03}},
	"faded":  {{0.75, 0.05, 0.05, 0.12}, {0.05, 0.75, 0.05, 0.12}, {0.05, 0.05, 0.75, 0.12}},
}

// exifTurns gives the orientation of a picture after some quarter turns.
var exifTurns = []int{1, 6, 3, 8}

// Edit implements port.PhotoFiles. It leaves the old picture alone.
func (s *Store) Edit(id string, e domain.PhotoEdit) (string, error) {
	f, err := s.Open(id)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	s.slots <- struct{}{}
	defer func() { <-s.slots }()
	src, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	whole := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(whole, whole.Bounds(), src, src.Bounds().Min, draw.Src)
	whole = turn(whole, exifTurns[e.Turns])

	w, h := float64(whole.Bounds().Dx()), float64(whole.Bounds().Dy())
	at := func(share, size float64) int { return int(math.Round(share * size)) }
	box := image.Rect(at(e.X, w), at(e.Y, h), at(e.X+e.Width, w), at(e.Y+e.Height, h)).Intersect(whole.Bounds())
	if min(box.Dx(), box.Dy()) < minSide {
		return "", refuse("This part is too small. Keep at least 100 by 100 pixels.")
	}
	out := image.NewRGBA(image.Rect(0, 0, box.Dx(), box.Dy()))
	draw.Draw(out, out.Bounds(), whole, box.Min, draw.Src)
	if m, ok := filters[e.Filter]; ok {
		recolour(out, m)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 90}); err != nil {
		return "", err
	}
	next := uuid.NewString()
	return next, s.write(next, buf.Bytes())
}

func recolour(img *image.RGBA, m [3][4]float64) {
	for i := 0; i < len(img.Pix); i += 4 {
		r, g, b := float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])
		for c, row := range m {
			v := row[0]*r + row[1]*g + row[2]*b + row[3]*255
			img.Pix[i+c] = uint8(math.Round(min(max(v, 0), 255)))
		}
	}
}
