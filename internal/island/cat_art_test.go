//go:build catart

package island

import (
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/gpu"
)

// Run go test -tags catart -count=1 -run '^TestBakeCatArt$' ./internal/island after exporting the Kiln models.
func TestBakeCatArt(t *testing.T) {
	const side = 224
	hw, err := gpu.NewHardwareRenderer(side, side, gpu.FormatDepth24Plus)
	if err != nil {
		t.Fatal(err)
	}
	defer hw.Close()
	r, err := newRenderer(hw.Device())
	if err != nil {
		t.Fatal(err)
	}
	g := newGame()
	render := func(i int, angle, extent float32, target vec) *image.RGBA {
		for _, b := range r.batches {
			b.instances = b.instances[:0]
		}
		r.outfit(g, vec{}, angle, 1)
		u := g.camera(1)
		eye := target.Add(v(0, 1.2, 9))
		u.Eye = four(eye, 0)
		u.Hero = four(vec{}, 0)
		u.Lamp.W = 0
		u.Light = m.Ortho(-4, 4, -4, 4, .1, 40).Mul(m.LookAt(v(-5.4, 8.8, 3.7), v(0, 1, 0), v(0, 1, 0)))
		u.VP = m.Ortho(-extent, extent, -extent, extent, .1, 40).Mul(m.LookAt(eye, target, v(0, 1, 0)))
		f := r.dev.BeginFrame(time.Now())
		r.render(f, u, i)
		r.dev.EndFrame(f)
		img, err := hw.Image()
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	write := func(name string, img image.Image) {
		f, err := os.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if err = png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err = f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	sheet := image.NewRGBA(image.Rect(0, 0, side*10, side*6))
	for i, c := range cats {
		g.Breed = c.ID
		focus := float32(2.1)
		if c.ID == "munchkin" {
			focus -= .36
		}
		img := render(i, 0, 1.34, v(0, focus, 1.25))
		cell := image.Rect(2, 2, side-2, side-2).Add(image.Pt(i%10*side, i/10*side))
		draw.Draw(sheet, cell, img, image.Pt(2, 2), draw.Src)
	}
	write("../../assets/art/catfaces.png", sheet)
	if err := os.MkdirAll("../../assets/models/walk", 0755); err != nil {
		t.Fatal(err)
	}
	// The non-GPU renderer only decodes the selected kitten's eight directions and four walking poses.
	const tile = 112
	for i, c := range cats {
		if i == 0 {
			continue
		}
		g.Breed = c.ID
		walk := image.NewRGBA(image.Rect(0, 0, tile*5, tile*8))
		for row := range 8 {
			for frame := range 5 {
				g.gait = gait{}
				if frame > 0 {
					g.gait = gait{weight: 1, cycle: float64(frame-1) * .25}
				}
				img := render(i, float32(row)*math.Pi/4, 5.6, v(0, 1.38, 0))
				cell := image.Rect(1, 1, tile-1, tile-1).Add(image.Pt(frame*tile, row*tile))
				draw.Draw(walk, cell, img, image.Pt(57, 57), draw.Src)
			}
		}
		write("../../assets/models/walk/"+c.ID+".png", walk)
	}
}
