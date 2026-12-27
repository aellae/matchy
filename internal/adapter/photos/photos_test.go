package photos

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"matchy/internal/domain"
)

// picture is red at the top left and blue elsewhere.
func picture(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{0, 0, 255, 255}
			if x < w/2 && y < h/2 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func asPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// phonePicture is a JPEG with an orientation and a hidden note, like the
// position that phones add.
func phonePicture(t *testing.T, orientation uint16) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, picture(300, 200), nil); err != nil {
		t.Fatal(err)
	}
	tiff := []byte("MM\x00\x2a\x00\x00\x00\x08\x00\x01\x01\x12\x00\x03\x00\x00\x00\x01")
	tiff = binary.BigEndian.AppendUint16(tiff, orientation)
	body := append([]byte("Exif\x00\x00"), append(tiff, "\x00\x00SECRET-GPS-POSITION"...)...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xff, 0xe1}, uint16(len(body)+2))
	return append(append([]byte{0xff, 0xd8}, append(app1, body...)...), b.Bytes()[2:]...)
}

func saved(t *testing.T, upload []byte) (image.Image, []byte) {
	t.Helper()
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.Save(bytes.NewReader(upload))
	if err != nil {
		t.Fatal(err)
	}
	f, err := s.Open(id)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("the stored file is not a JPEG: %v", err)
	}
	return img, data
}

func redCorner(img image.Image) string {
	b := img.Bounds()
	for name, p := range map[string]image.Point{
		"top left": {20, 20}, "top right": {b.Max.X - 20, 20},
		"bottom left": {20, b.Max.Y - 20}, "bottom right": {b.Max.X - 20, b.Max.Y - 20},
	} {
		if r, _, blue, _ := img.At(p.X, p.Y).RGBA(); r > blue {
			return name
		}
	}
	return "none"
}

func TestPhonePicturesAreUprightAndForgetTheirMetadata(t *testing.T) {
	for orientation, want := range map[uint16]string{
		1: "top left", 2: "top right", 3: "bottom right", 4: "bottom left",
		5: "top left", 6: "top right", 7: "bottom right", 8: "bottom left", 9: "top left",
	} {
		img, data := saved(t, phonePicture(t, orientation))
		if got := redCorner(img); got != want {
			t.Errorf("orientation %d: red is %s, want %s", orientation, got, want)
		}
		if tall := img.Bounds().Dy() > img.Bounds().Dx(); tall != (orientation >= 5 && orientation <= 8) {
			t.Errorf("orientation %d: size %v", orientation, img.Bounds())
		}
		if bytes.Contains(data, []byte("SECRET")) || bytes.Contains(data, []byte("Exif")) {
			t.Error("the metadata survived")
		}
	}
}

func TestLargePicturesShrinkAndHiddenCodeDisappears(t *testing.T) {
	img, data := saved(t, append(asPNG(t, picture(3200, 1000)), "<script>alert(1)</script><?php ?>"...))
	if img.Bounds().Dx() != 1600 || img.Bounds().Dy() != 500 {
		t.Errorf("size %v", img.Bounds())
	}
	if bytes.Contains(data, []byte("script")) {
		t.Error("the hidden code survived")
	}
}

func TestBadUploadsAreRefused(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var animation bytes.Buffer
	if err := gif.Encode(&animation, picture(200, 200), nil); err != nil {
		t.Fatal(err)
	}
	// A tiny file that claims to hold 60000 by 60000 pixels.
	bomb := asPNG(t, picture(200, 200))
	binary.BigEndian.PutUint32(bomb[16:], 60000)
	binary.BigEndian.PutUint32(bomb[20:], 60000)
	binary.BigEndian.PutUint32(bomb[29:], crc32.ChecksumIEEE(bomb[12:29]))
	good := phonePicture(t, 1)

	for name, c := range map[string]struct {
		data []byte
		kind domain.Kind
		says string
	}{
		"empty":     {nil, domain.KindInvalid, "can't read"},
		"html":      {[]byte("<html><script>alert(1)</script>"), domain.KindInvalid, "can't read"},
		"svg":       {[]byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), domain.KindInvalid, "can't read"},
		"php":       {[]byte("\xff\xd8\xff<?php system($_GET['c']); ?>"), domain.KindInvalid, "can't read"},
		"gif":       {animation.Bytes(), domain.KindInvalid, "can't read"},
		"bomb":      {bomb, domain.KindInvalid, "too many pixels"},
		"cut off":   {good[:len(good)/2], domain.KindInvalid, "damaged"},
		"tiny":      {asPNG(t, picture(50, 200)), domain.KindInvalid, "too small"},
		"too large": {make([]byte, MaxBytes+1), domain.KindTooLarge, "too large"},
	} {
		_, err := s.Save(bytes.NewReader(c.data))
		if !domain.IsKind(err, c.kind) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if files, err := os.ReadDir(s.dir); err != nil || len(files) != 0 {
		t.Errorf("%d files were left behind, error %v", len(files), err)
	}
}

func TestOnlyIDsOpenFiles(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "..", "../../etc/passwd", "a\x00", "00000000-0000-0000-0000-000000000000"} {
		if _, err := s.Open(id); !domain.IsKind(err, domain.KindNotFound) {
			t.Errorf("%q: got %v", id, err)
		}
	}
}

func TestStrangeExifIsIgnored(t *testing.T) {
	for _, data := range []string{
		"", "\xff\xd8", "\xff\xd8\xff\xe1\xff\xff", "\xff\xd8\xff\xe1\x00\x0aExif\x00\x00MM",
		"\xff\xd8\xff\xe1\x00\x10Exif\x00\x00MM\x00\x2a\xff\xff\xff\xff",
	} {
		if got := orientation([]byte(data)); got != 1 {
			t.Errorf("%q: got %d", data, got)
		}
	}
}
