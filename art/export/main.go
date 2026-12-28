// Command export cuts the pictures the client uses out of the painted frames in
// art/frames, which it never changes. Run it with `mise run art`.
package main

import (
	"fmt"
	"image"
	"image/color"
	stddraw "image/draw"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

const (
	frames = "art/frames"
	assets = "web/src/mochi/assets"
	public = "web/public"
	// The demo profiles have their own copy, because Go can only embed files
	// below the package that uses them.
	demo = "cmd/seed/portraits"
)

// Every pose sits at the bottom centre of a square of this size, so one can
// replace another without a jump.
const poseSize = 320

type pose struct {
	frame     int
	name      string
	you, them image.Rectangle
}

// The boxes include the sprouts. "You" is green, "them" is pink.
var poses = []pose{
	{2, "calm", image.Rect(120, 928, 372, 1144), image.Rect(1788, 856, 2020, 1080)},
	{3, "curious", image.Rect(256, 988, 500, 1260), image.Rect(1684, 980, 1920, 1196)},
	{4, "squeeze", image.Rect(372, 1040, 644, 1300), image.Rect(1536, 1084, 1796, 1288)},
	{5, "flat", image.Rect(400, 1088, 704, 1292), image.Rect(1504, 1072, 1816, 1300)},
	{6, "peek", image.Rect(520, 1060, 736, 1284), image.Rect(1428, 1080, 1692, 1292)},
	{7, "hop", image.Rect(596, 952, 816, 1204), image.Rect(1336, 948, 1564, 1180)},
	{8, "wonder", image.Rect(668, 860, 888, 1084), image.Rect(1208, 828, 1456, 1060)},
	{9, "starry", image.Rect(748, 800, 956, 996), image.Rect(1084, 752, 1288, 968)},
}

// The story strip: frames 1 to 23 one above the other, without the empty space
// above and below the drawing, at half size.
var story = image.Rect(0, 688, 2056, 1304)

const storyFrames = 23

// The ten portraits share one sheet with an opaque background. Each entry is a
// point inside one of them.
const portraitSheet = "Untitled_Artwork 2.png"

var portraits = map[string]image.Point{
	"sky": {825, 465}, "blue": {1115, 460}, "indigo": {1280, 670}, "mint": {800, 740}, "violet": {1015, 710},
	"green": {830, 960}, "pink": {1190, 820}, "lemon": {810, 1100}, "coral": {1050, 1170}, "peach": {1310, 1130},
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	for _, dir := range []string{assets, public, demo} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	for _, p := range poses {
		src, err := load(p.frame)
		if err != nil {
			return err
		}
		if err := save(assets, "you-"+p.name, tidy(onSquare(src, p.you))); err != nil {
			return err
		}
		if err := save(assets, "them-"+p.name, tidy(onSquare(src, p.them))); err != nil {
			return err
		}
	}

	sheet, err := loadFile(portraitSheet)
	if err != nil {
		return err
	}
	clearBackground(sheet)
	for name, inside := range portraits {
		if sheet.RGBAAt(inside.X, inside.Y).A == 0 {
			return fmt.Errorf("portrait %s: nothing is painted at %v", name, inside)
		}
		alone := only(sheet, inside)
		portrait := tidy(onSquare(alone, painted(alone)))
		for _, dir := range []string{assets, demo} {
			if err := save(dir, "portrait-"+name, portrait); err != nil {
				return err
			}
		}
	}

	strip := image.NewRGBA(image.Rect(0, 0, story.Dx()/2, story.Dy()/2*storyFrames))
	for i := range storyFrames {
		src, err := load(i + 1)
		if err != nil {
			return err
		}
		h := story.Dy() / 2
		draw.CatmullRom.Scale(strip, image.Rect(0, i*h, story.Dx()/2, (i+1)*h), src, story, draw.Src, nil)
	}
	if err := save(assets, "story", strip); err != nil {
		return err
	}

	last, err := load(23)
	if err != nil {
		return err
	}
	if err := save(assets, "logo", scaled(last, image.Rect(480, 700, 1612, 1268), 566)); err != nil {
		return err
	}
	// The letters reach into the box around the heart, so it is cut by shape.
	stitched := only(last, image.Pt(930, 800))
	if err := save(assets, "heart-stitched", scaled(stitched, image.Rect(852, 702, 1172, 1022), 320)); err != nil {
		return err
	}
	written, err := load(20)
	if err != nil {
		return err
	}
	if err := save(assets, "ticks-them", scaled(written, image.Rect(652, 868, 692, 936), 40)); err != nil {
		return err
	}
	if err := save(assets, "ticks-you", scaled(written, image.Rect(1200, 1018, 1244, 1056), 44)); err != nil {
		return err
	}

	plain, err := load(14)
	if err != nil {
		return err
	}
	box := image.Rect(846, 704, 1166, 1024)
	if err := save(assets, "heart", scaled(plain, box, 320)); err != nil {
		return err
	}
	if err := save(public, "favicon", scaled(plain, box, 64)); err != nil {
		return err
	}
	// Phones put this icon on their own background, so it brings the cream along.
	icon := image.NewRGBA(image.Rect(0, 0, 180, 180))
	stddraw.Draw(icon, icon.Bounds(), image.NewUniform(color.RGBA{251, 243, 228, 255}), image.Point{}, stddraw.Src)
	draw.CatmullRom.Scale(icon, image.Rect(25, 27, 155, 157), plain, box, draw.Over, nil)
	return save(public, "apple-touch-icon", icon)
}

func load(frame int) (*image.RGBA, error) {
	return loadFile(filepath.Join(frames, fmt.Sprintf("frame-%02d.png", frame)))
}

func loadFile(name string) (*image.RGBA, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	out := image.NewRGBA(img.Bounds())
	stddraw.Draw(out, out.Bounds(), img, img.Bounds().Min, stddraw.Src)
	return out, nil
}

func onSquare(src *image.RGBA, box image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, poseSize, poseSize))
	at := image.Pt((poseSize-box.Dx())/2, poseSize-box.Dy())
	stddraw.Draw(out, image.Rectangle{Min: at, Max: at.Add(box.Size())}, src, box.Min, stddraw.Src)
	return out
}

func scaled(src *image.RGBA, box image.Rectangle, width int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, width, box.Dy()*width/box.Dx()))
	draw.CatmullRom.Scale(out, out.Bounds(), src, box, draw.Src, nil)
	return out
}

// shape returns the points connected to start. A reach of three pixels keeps
// loose dabs of paint together.
func shape(src *image.RGBA, start image.Point, seen map[image.Point]bool) []image.Point {
	seen[start] = true
	found := []image.Point{start}
	for i := 0; i < len(found); i++ {
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				q := found[i].Add(image.Pt(dx, dy))
				if !seen[q] && q.In(src.Bounds()) && src.RGBAAt(q.X, q.Y).A > 0 {
					seen[q] = true
					found = append(found, q)
				}
			}
		}
	}
	return found
}

// only keeps the shape that contains start.
func only(src *image.RGBA, start image.Point) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	for _, p := range shape(src, start, map[image.Point]bool{}) {
		out.SetRGBA(p.X, p.Y, src.RGBAAt(p.X, p.Y))
	}
	return out
}

// painted returns the smallest box around everything that isn't transparent.
func painted(img *image.RGBA) image.Rectangle {
	var box image.Rectangle
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if img.RGBAAt(x, y).A > 0 {
				box = box.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return box
}

// clearBackground removes the colour of the first corner, starting from there.
// Similar colours inside a shape, such as the shine in the eyes, stay.
func clearBackground(img *image.RGBA) {
	paper := img.RGBAAt(0, 0)
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 24 }
	queue := []image.Point{{}}
	img.SetRGBA(0, 0, color.RGBA{})
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, step := range []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			q := p.Add(step)
			if !q.In(img.Bounds()) {
				continue
			}
			c := img.RGBAAt(q.X, q.Y)
			if c.A > 0 && near(c.R, paper.R) && near(c.G, paper.G) && near(c.B, paper.B) {
				img.SetRGBA(q.X, q.Y, color.RGBA{})
				queue = append(queue, q)
			}
		}
	}
}

// tidy removes specks and nearly invisible strokes left on the canvas.
func tidy(img *image.RGBA) *image.RGBA {
	seen := map[image.Point]bool{}
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			if seen[image.Pt(x, y)] || img.RGBAAt(x, y).A == 0 {
				continue
			}
			points, solid := shape(img, image.Pt(x, y), seen), 0
			for _, p := range points {
				if img.RGBAAt(p.X, p.Y).A > 200 {
					solid++
				}
			}
			if solid < 50 {
				for _, p := range points {
					img.SetRGBA(p.X, p.Y, color.RGBA{})
				}
			}
		}
	}
	return img
}

func save(dir, name string, img image.Image) error {
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(f, img); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
