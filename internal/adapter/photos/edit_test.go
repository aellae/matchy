package photos

import (
	"bytes"
	"image/color"
	"image/jpeg"
	"testing"

	"matchy/internal/domain"
)

func TestEdit(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Red at the top left, blue elsewhere.
	id, err := s.Save(bytes.NewReader(asPNG(t, picture(400, 200))))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		edit  domain.PhotoEdit
		w, h  int
		first color.RGBA
	}{
		{"untouched", domain.PhotoEdit{Width: 1, Height: 1, Filter: "none"}, 400, 200, color.RGBA{255, 0, 0, 255}},
		{"turned right", domain.PhotoEdit{Turns: 1, Width: 1, Height: 1, Filter: "none"}, 200, 400, color.RGBA{0, 0, 255, 255}},
		{"turned back", domain.PhotoEdit{Turns: 3, Width: 1, Height: 1, Filter: "none"}, 200, 400, color.RGBA{0, 0, 255, 255}},
		{"right half", domain.PhotoEdit{X: 0.5, Width: 0.5, Height: 1, Filter: "none"}, 200, 200, color.RGBA{0, 0, 255, 255}},
		{"grey", domain.PhotoEdit{Width: 1, Height: 1, Filter: "mono"}, 400, 200, color.RGBA{76, 76, 76, 255}},
	} {
		next, err := s.Edit(id, c.edit)
		if err != nil || next == id {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		f, err := s.Open(next)
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(f)
		_ = f.Close()
		if err != nil || img.Bounds().Dx() != c.w || img.Bounds().Dy() != c.h {
			t.Errorf("%s: %v, error %v", c.name, img.Bounds(), err)
			continue
		}
		r, g, b, _ := img.At(20, 20).RGBA()
		for i, got := range []uint32{r >> 8, g >> 8, b >> 8} {
			if want := int([]uint8{c.first.R, c.first.G, c.first.B}[i]); max(int(got)-want, want-int(got)) > 6 {
				t.Errorf("%s: colour %d %d %d, want %v", c.name, r>>8, g>>8, b>>8, c.first)
				break
			}
		}
	}
	if _, err := s.Edit(id, domain.PhotoEdit{Width: 0.1, Height: 1, Filter: "none"}); !domain.IsKind(err, domain.KindInvalid) {
		t.Errorf("a tiny part: %v", err)
	}
	for _, f := range domain.PhotoFilters {
		if _, ok := filters[f]; !ok && f != "none" {
			t.Errorf("the filter %s does nothing", f)
		}
	}
}
