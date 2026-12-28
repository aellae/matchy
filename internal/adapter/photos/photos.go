// Package photos checks, converts and stores uploaded pictures.
package photos

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png" // Lets image.Decode read PNG.
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"

	"github.com/google/uuid"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // Lets image.Decode read WebP.

	"matchy/internal/domain"
	"matchy/internal/domain/port"
)

const (
	// MaxBytes is the largest upload.
	MaxBytes  = 15 << 20
	maxPixels = 50_000_000
	minSide   = 100
	maxSide   = 1600
)

// Store keeps the pictures in a folder that is never served directly.
type Store struct {
	dir string
	// slots limits how many pictures are converted at once: a large one needs
	// a few hundred megabytes for a moment.
	slots chan struct{}
}

var _ port.PhotoFiles = (*Store)(nil)

// New opens the folder and creates it if necessary.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir, slots: make(chan struct{}, 2)}, nil
}

func refuse(message string) error { return domain.NewError(domain.KindInvalid, "%s", message) }

// Save implements port.PhotoFiles.
func (s *Store) Save(upload io.Reader) (string, error) {
	id := uuid.NewString()
	if err := s.Put(id, upload); err != nil {
		return "", err
	}
	return id, nil
}

// Put stores a picture under a given id. The file is always a new JPEG made
// from the pixels. Nothing else in the upload survives, neither a hidden script
// nor the place where the picture was taken.
func (s *Store) Put(id string, upload io.Reader) error {
	if !idPattern.MatchString(id) {
		return errors.New("not the id of a picture")
	}
	data, err := io.ReadAll(io.LimitReader(upload, MaxBytes+1))
	if err != nil {
		return refuse("The picture did not arrive completely. Please try again.")
	}
	if len(data) > MaxBytes {
		return domain.NewError(domain.KindTooLarge, "This picture is too large. Use one of at most 15 MB.")
	}
	s.slots <- struct{}{}
	defer func() { <-s.slots }()
	picture, err := convert(data)
	if err != nil {
		return err
	}
	return s.write(id, picture)
}

func (s *Store) write(id string, picture []byte) error {
	if err := os.WriteFile(s.path(id), picture, 0o600); err != nil {
		return errors.Join(err, s.Remove(id))
	}
	return nil
}

func convert(data []byte) ([]byte, error) {
	// The size is in the first bytes. Checking it before decoding stops small
	// files that would unpack to gigabytes.
	info, format, err := image.DecodeConfig(bytes.NewReader(data))
	// Named here, because any imported package can teach image.Decode more.
	if err != nil || (format != "jpeg" && format != "png" && format != "webp") {
		return nil, refuse("We can't read this file. Use a JPEG, PNG or WebP picture.")
	}
	if info.Width > maxPixels || info.Height > maxPixels || info.Width*info.Height > maxPixels {
		return nil, refuse("This picture has too many pixels. Use one of at most 50 megapixels.")
	}
	if min(info.Width, info.Height) < minSide {
		return nil, refuse("This picture is too small. Use one of at least 100 by 100 pixels.")
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, refuse("This picture is damaged. Please try another one.")
	}

	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	if longest := max(w, h); longest > maxSide {
		w, h = max(1, w*maxSide/longest), max(1, h*maxSide/longest)
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	// JPEG has no transparency, so see-through parts get the page colour.
	draw.Draw(out, out.Bounds(), image.NewUniform(color.RGBA{8, 6, 7, 255}), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(out, out.Bounds(), src, src.Bounds(), draw.Over, nil)
	if format == "jpeg" {
		out = turn(out, orientation(data))
	}
	var buf bytes.Buffer
	err = jpeg.Encode(&buf, out, &jpeg.Options{Quality: 85})
	return buf.Bytes(), err
}

var idPattern = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)

func (s *Store) path(id string) string { return filepath.Join(s.dir, id+".jpg") }

// Open implements port.PhotoFiles.
func (s *Store) Open(id string) (io.ReadSeekCloser, error) {
	missing := domain.NewError(domain.KindNotFound, "This picture does not exist.")
	// Anything but an id could lead out of the folder.
	if !idPattern.MatchString(id) {
		return nil, missing
	}
	f, err := os.Open(s.path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, missing
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Remove implements port.PhotoFiles.
func (s *Store) Remove(id string) error {
	if !idPattern.MatchString(id) {
		return nil
	}
	if err := os.Remove(s.path(id)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
