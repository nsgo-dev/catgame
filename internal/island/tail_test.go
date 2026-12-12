package island

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/gpu"
)

func TestTailPose(t *testing.T) {
	for _, id := range []string{"orange", "maine", "japanese", "manx"} {
		g := newGame()
		g.Breed = id
		rest := catMesh(g.catIndex()).tail
		var idle, walking [2]float32
		for tick := 0; tick < 420; tick++ {
			if tick == 350 {
				g.key("space")
			}
			g.step(0, float64(min(1, tick/180)))
			u := g.camera(1.6)
			u.poseTail(rest)
			if u.Tail[0].XYZ() != (vec{}) {
				t.Fatal("tail root detached")
			}
			for j := 1; j < len(rest); j++ {
				a, b := rest[j-1], rest[j]
				current := b.Add(u.Tail[j].XYZ()).Sub(a.Add(u.Tail[j-1].XYZ()))
				delta := math.Abs(float64(current.Len() - b.Sub(a).Len()))
				if !(delta < 1e-5) {
					t.Fatalf("%s stretched at joint %d, frame %d", id, j, tick)
				}
			}
			if len(rest) == 0 || tick >= 350 {
				continue
			}
			span := &idle
			if tick >= 180 {
				span = &walking
			}
			x := u.Tail[len(rest)-1].X
			if tick == 0 || tick == 180 {
				*span = [2]float32{x, x}
			}
			span[0], span[1] = min(span[0], x), max(span[1], x)
		}
		if id == "manx" {
			continue
		}
		dist := idle[1] - idle[0]
		if dist < .5 || walking[1]-walking[0] < .15 || (id == "japanese" && dist > 1.6) {
			t.Fatalf("%s idle %v, walking %v", id, idle, walking)
		}
	}
}

// Track the white tip above the feet against the dark wardrobe backdrop.
func TestTailSweep(t *testing.T) {
	const side = 480
	hw, err := gpu.NewHardwareRenderer(side, side, gpu.FormatDepth24Plus)
	if err != nil {
		t.Skip(err)
	}
	defer hw.Close()
	d := hw.Device()
	r, err := newRenderer(d)
	if err != nil {
		t.Fatal(err)
	}
	g := newGame()
	g.character = true
	g.spin = math.Pi
	dir := os.Getenv("TAIL_SHOTS")
	step := 12
	if dir != "" {
		step = 2
	}
	minX, maxX := side, 0
	for g.uiTick = 0; g.uiTick < 240; g.uiTick += step {
		f := d.BeginFrame(time.Now())
		r.draw(f, g)
		d.EndFrame(f)
		hw.WaitIdle()
		img, err := hw.Image()
		if err != nil {
			t.Fatal(err)
		}
		if dir != "" {
			file, err := os.Create(fmt.Sprintf("%s/%03d.png", dir, g.uiTick/step))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, img)
			file.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		var total, n int
		for y := 0; y < side*2/3; y++ {
			for x := 0; x < side; x++ {
				c := img.RGBAAt(x, y)
				if c.R > 140 && c.G > 140 && c.B > 140 && int(c.R)-int(c.B) < 48 {
					total += x
					n++
				}
			}
		}
		if n > 100 {
			minX = min(minX, total/n)
			maxX = max(maxX, total/n)
		}
	}
	t.Logf("tail tip range %d..%d", minX, maxX)
	if maxX-minX < side/4 {
		t.Fatal("tail barely moves")
	}
}
