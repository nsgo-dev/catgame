package island

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/catgame/assets"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/gpu"
)

func TestIslandGPU(t *testing.T) {
	if _, err := gpu.CompileWGSL(assets.IslandShader); err != nil {
		t.Fatal(err)
	}
	hw, err := gpu.NewHardwareRenderer(1296, 810, gpu.FormatDepth24Plus)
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
	for _, name := range []string{"opening", "orbit", "evening", "child"} {
		switch name {
		case "orbit":
			g.turn(470, 45)
		case "evening":
			g.Pos = sites[6].point
			g.yaw = -.82
			g.Clock = 9000
			g.Lit = true
		case "child":
			if r.childBreed != -1 {
				t.Fatal("uploaded a kitten before adoption")
			}
			g.Family, g.KitBreed, g.child = 1, cats[0].ID, g.Pos.offset(12, 0)
		}
		f := d.BeginFrame(time.Now())
		r.draw(f, g)
		d.EndFrame(f)
		hw.WaitIdle()
		if err := hw.LastError(); err != nil {
			t.Fatal(err)
		}
		if name == "child" {
			if r.childBreed != 0 || r.batches["child"].view.count != 1 {
				t.Fatal("first appearance must upload the default kitten")
			}
			continue
		}
		img, err := hw.Image()
		if err != nil {
			t.Fatal(err)
		}
		if img.RGBAAt(640, 120) == img.RGBAAt(640, 720) {
			t.Fatal("empty frame")
		}
		if dir := os.Getenv("ISLAND_SHOTS"); dir != "" {
			file, e := os.Create(dir + "/" + name + ".png")
			if e != nil {
				t.Fatal(e)
			}
			err = png.Encode(file, img)
			file.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestPassVisibility(t *testing.T) {
	tree := &batch{radius: .1}
	r := renderer{names: []string{"tree0"}, batches: map[string]*batch{"tree0": tree}}
	for _, x := range []float32{0, 3, 6, 1.12} {
		r.place("tree0", v(x, 0, .5), 1.2, 0, 3, 0)
	}
	u := uniform{VP: m.Translate(vec{}), Light: m.Translate(v(-3, 0, 0))}
	r.prepare(u)
	if tree.view.count != 2 || tree.shadow.count != 1 || len(r.stream) != 3 {
		t.Fatalf("unexpected ranges: view=%v shadow=%v", tree.view, tree.shadow)
	}
	if r.stream[tree.shadow.first].location.X != 3 || r.stream[tree.view.first+1].location.X != 1.12 {
		t.Fatal("lost a shadow-only caster or a partially visible tree")
	}
	tree.instances = nil
	r.prepare(u)
	if tree.shadow.count != 0 || tree.view.count != 0 || len(r.stream) != 0 {
		t.Fatal("reused a stale draw range")
	}
}

func TestMeadowPatchCoverage(t *testing.T) {
	g := newGame()
	r := renderer{batches: map[string]*batch{}}
	for _, name := range []string{"grass0", "grass1", "grass2", "grass3", "grass4", "butterfly"} {
		r.batches[name] = &batch{}
	}
	for _, site := range sites {
		g.Pos = site.point
		u := g.camera(.59)
		hero, eye := g.heroAt(), v(u.Eye.X, u.Eye.Y, u.Eye.Z)
		view := m.FrustumFromMat4(u.VP)
		for _, b := range r.batches {
			b.instances = b.instances[:0]
		}
		r.collectMeadow(hero, eye, u)
		placed := make(map[vec]bool)
		for _, b := range r.batches {
			for _, i := range b.instances {
				p := i.location
				if i.animation.Y == 4 {
					placed[v(p.X, p.Y, p.Z)] = true
				}
			}
		}
		for _, patch := range meadow() {
			for _, a := range patch.plants {
				if a.at.Sub(hero).LenSq() >= 440 || a.at.Sub(eye).LenSq() <= 1.2 {
					continue
				}
				if a.name != "grass0" || view.IntersectsSphere(m.Sphere{Center: a.at, Radius: 2}) {
					if !placed[a.at] {
						t.Fatalf("missing %s at %v from %v", a.name, a.at, hero)
					}
				}
			}
		}
	}
}

func BenchmarkMeadow(b *testing.B) {
	hw, err := gpu.NewHardwareRenderer(1296, 810, gpu.FormatDepth24Plus)
	if err != nil {
		b.Skip(err)
	}
	defer hw.Close()
	d := hw.Device()
	r, err := newRenderer(d)
	if err != nil {
		b.Fatal(err)
	}
	g := newGame()
	frame := func() {
		f := d.BeginFrame(time.Now())
		r.draw(f, g)
		d.EndFrame(f)
		hw.WaitIdle()
		if err := hw.LastError(); err != nil {
			b.Fatal(err)
		}
		g.tick++
	}
	frame()
	for b.Loop() {
		frame()
	}
}
