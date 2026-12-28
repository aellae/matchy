package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

// The painted mochi, cut out by `mise run art`.
//
//go:embed portraits/*.png
var paintedFiles embed.FS

// The mochi with the fill colour of each, which the others get as a background.
// They are in the order of the rainbow, so that neighbours look alike.
var mochis = []struct {
	name string
	fill color.RGBA
}{
	{"coral", color.RGBA{0xf1, 0xa6, 0xa6, 255}}, {"peach", color.RGBA{0xf1, 0xc5, 0xa6, 255}},
	{"lemon", color.RGBA{0xf1, 0xe6, 0xa6, 255}}, {"green", color.RGBA{0xa6, 0xf1, 0xac, 255}},
	{"mint", color.RGBA{0xa6, 0xf1, 0xdc, 255}}, {"sky", color.RGBA{0xa5, 0xdc, 0xf1, 255}},
	{"blue", color.RGBA{0xa6, 0xbf, 0xf1, 255}}, {"indigo", color.RGBA{0xa6, 0xac, 0xf1, 255}},
	{"violet", color.RGBA{0xd5, 0xa6, 0xf1, 255}}, {"pink", color.RGBA{0xe8, 0xa9, 0xc8, 255}},
}

const pictureSide = 480

// portraits draws the pictures of the demo people.
type portraits []portrait

type portrait struct {
	image.Image
	body image.Rectangle
}

func loadPortraits() (portraits, error) {
	var all portraits
	for _, m := range mochis {
		data, err := paintedFiles.ReadFile("portraits/portrait-" + m.name + ".png")
		if err != nil {
			return nil, err
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("portrait %s: %w", m.name, err)
		}
		all = append(all, portrait{img, painted(img)})
	}
	return all, nil
}

// draw returns picture n of person i as a PNG. All pictures of a person show
// the same mochi, with another tilt, size, place and background.
func (all portraits) draw(i, n int) ([]byte, error) {
	rnd := rand.New(rand.NewPCG(uint64(i), uint64(n)))
	who := i % len(mochis)
	// Never its own colour or a neighbour: the mochi would disappear.
	back := (who + 2 + (i/len(mochis)+n*3)%(len(mochis)-3)) % len(mochis)

	out := image.NewRGBA(image.Rect(0, 0, pictureSide, pictureSide))
	draw.Draw(out, out.Bounds(), image.NewUniform(mochis[back].fill), image.Point{}, draw.Src)

	src := all[who]
	body := src.body
	sin, cos := math.Sincos((rnd.Float64() - 0.5) * 0.9)
	scale := pictureSide * (0.58 + 0.2*rnd.Float64()) / float64(max(body.Dx(), body.Dy()))
	sin, cos = sin*scale, cos*scale
	// Where the middle of the mochi goes: near the middle of the picture.
	toX := pictureSide * (0.45 + 0.1*rnd.Float64())
	toY := pictureSide * (0.48 + 0.08*rnd.Float64())
	fromX, fromY := float64(body.Min.X+body.Max.X)/2, float64(body.Min.Y+body.Max.Y)/2
	draw.CatmullRom.Transform(out, f64.Aff3{
		cos, -sin, toX - cos*fromX + sin*fromY,
		sin, cos, toY - sin*fromX - cos*fromY,
	}, src.Image, src.Bounds(), draw.Over, nil)

	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	err := enc.Encode(&b, out)
	return b.Bytes(), err
}

// painted returns the smallest box around everything that isn't transparent.
func painted(img image.Image) image.Rectangle {
	var box image.Rectangle
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}
