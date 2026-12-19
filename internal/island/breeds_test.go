package island

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Both outer corners must recede into the cheeks, with the entire lens behind the nose.
func checkEyeFit(t *testing.T, name string, b *mesh) {
	t.Helper()
	var inner, outer, front [2]float32
	var nose float32
	for _, v := range b.verts {
		if v.part == 3 && math.Abs(float64(v.pos.X)) < .06 {
			nose = max(nose, v.pos.Z)
		}
		if v.part != eyePart {
			continue
		}
		side := 0
		if v.pos.X > 0 {
			side = 1
		}
		front[side] = max(front[side], v.pos.Z)
		radial := v.normal.X * float32(2*side-1)
		if radial > .95 {
			outer[side] = max(outer[side], v.pos.Z)
		}
		if radial < -.95 {
			inner[side] = max(inner[side], v.pos.Z)
		}
	}
	for side := range 2 {
		if outer[side] == 0 || inner[side]-outer[side] < .035 || nose-front[side] < .06 {
			t.Fatalf("%s eye %d: inner %.3f, outer %.3f, lens %.3f, nose %.3f", name, side, inner[side], outer[side], front[side], nose)
		}
	}
}

func TestCatLibrary(t *testing.T) {
	for _, name := range []string{"kitten1", "kitten2", "kitten3"} {
		checkEyeFit(t, name, library()[name])
	}
	if len(cats) != 12*len(catGroups) {
		t.Fatal("incomplete catalog")
	}
	ids := map[string]bool{}
	s := &scene{}
	var maxV, maxI int
	for i, c := range cats {
		if c.ID == "" || c.Name == "" || ids[c.ID] {
			t.Fatal(c.ID)
		}
		ids[c.ID] = true
		if i != 0 {
			r := s.walkCycle(i).Pixels.Rect
			if r.Dx() != 560 || r.Dy() != 896 {
				t.Fatalf("%s walk size %v", c.ID, r)
			}
		}
		b := catMesh(i)
		checkEyeFit(t, c.ID, b)
		want := tailSegments
		switch c.ID {
		case "japanese", "american-bob":
			want = 10
		case "manx":
			want = 0
		}
		if len(b.tail) != want {
			t.Fatalf("%s has %d tail joints, want %d", c.ID, len(b.tail), want)
		}
		for j := 1; j < len(b.tail); j++ {
			if d := b.tail[j].Sub(b.tail[j-1]).Len(); d <= 0 || d > .16 {
				t.Fatalf("%s has a broken tail at %d", c.ID, j)
			}
		}
		maxV, maxI = max(maxV, len(raw(b.verts))), max(maxI, len(raw(b.indices)))
		var parts [7]int
		var whiskers [2][3]bool
		for _, v := range b.verts {
			if math.IsNaN(float64(v.pos.X + v.pos.Y + v.pos.Z)) {
				t.Fatal(c.ID)
			}
			parts[int(v.part)]++
			if v.part == 3.25 && math.Abs(float64(v.pos.X)) > .98 {
				side := 0
				if v.pos.X > 0 {
					side = 1
				}
				row := 1
				if v.pos.Y < 1.79 {
					row = 0
				} else if v.pos.Y > 1.91 {
					row = 2
				}
				whiskers[side][row] = true
			}
		}
		for _, side := range whiskers {
			if side != [3]bool{true, true, true} {
				t.Fatalf("%s missing whisker tips: %v", c.ID, whiskers)
			}
		}
		for j := 1; j < 7; j++ {
			if parts[j] == 0 && !(j == 1 && c.ID == "manx") {
				t.Fatalf("%s missing part %d: %v", c.ID, j, parts)
			}
		}
	}
	if maxV > catVertexBytes || maxI > catIndexBytes {
		t.Fatalf("kitten too large for renderer: %d %d", maxV, maxI)
	}
}

func TestBridgeMarkingsFollowFace(t *testing.T) {
	for _, id := range []string{"ginger", "fold", "curl", "munchkin", "bluewhite", "exotic", "ragdoll", "snowshoe", "tuxedo"} {
		g := newGame()
		g.Breed = id
		b := catMesh(g.catIndex())
		var forehead, cheeks bool
		for _, v := range b.verts {
			p := v.pos
			if abs32(p.X) > .18 || p.Z < 1.8 {
				continue
			}
			if v.part == blazePart || v.part == bicolorPart {
				forehead = forehead || p.Y > 2.28
				cheeks = cheeks || p.Y < 2.04
			}
			if v.part == 3 && p.Y > 2.12 && p.Z > 1.96 {
				t.Fatalf("%s raised patch above muzzle at %v", id, p)
			}
		}
		if !forehead || !cheeks {
			t.Errorf("%s: incomplete bridge marking", id)
		}
	}
}

func TestCatSelection(t *testing.T) {
	g := newGame()
	if g.catIndex() != 0 {
		t.Fatal("legacy saves must retain the original kitten")
	}
	g.Breed = "unknown"
	if g.catIndex() != 0 {
		t.Fatal("no fallback for missing look")
	}
	g.Equipped[0] = redPack
	g.Tracked = 2
	original := g.progress
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.Key("c")
	app.Key("right")
	app.Advance(200 * time.Millisecond)
	if g.Breed != "british" {
		t.Fatal("wrong breed")
	}
	original.Breed = g.Breed
	original.Clock = g.Clock
	if original != g.progress {
		t.Fatal("switch changed progression")
	}
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	var saved progress
	if err := st.Load("island", &saved); err != nil || saved != g.progress {
		t.Fatalf("saved look: %v %s", err, saved.Breed)
	}
	app.Key("left")
	app.Key("left")
	if g.catIndex() != len(cats)-1 {
		t.Fatal("catalog wrapping")
	}
	app.Key("down")
	app.Key("right")
	if g.catIndex() != 0 {
		t.Fatal("right should enter the displayed page at the first cat")
	}
	app.Key("down")
	app.Key("left")
	if g.catIndex() != 23 {
		t.Fatal("left should enter the displayed page at the last cat")
	}
}

func TestCatGallery(t *testing.T) {
	g := newGame()
	g.Picked, g.Caught, g.Cooked = true, true, true
	g.Equipped = [3]int{windPack, jadeDrop, leafHat}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	wait := func() { app.Advance(200 * time.Millisecond) }
	click := func(x, y core.Points) {
		p := core.Point{X: x, Y: y}
		app.MouseDownAt("island", p, core.MouseButtonLeft)
		app.MouseUpAt("island", p, core.MouseButtonLeft)
		wait()
	}
	app.Key("c")
	wait()
	click(726, 665)
	click(96, 396)
	if !g.browsing || g.Breed != "ragdoll" {
		t.Fatalf("gallery selection %q", g.Breed)
	}
	app.Screenshot("cat-gallery")
	click(336, 396)
	app.Screenshot("maine")
	click(336, 600)
	app.Screenshot("short-leg")
	app.Key("up")
	app.Key("up")
	wait()
	click(96, 294)
	if g.Breed != "sphynx" {
		t.Fatalf("gallery pagination %q", g.Breed)
	}
	app.Screenshot("sphynx")
	click(360, 214)
	click(96, 396)
	if g.Breed != "calico" {
		t.Fatalf("coat selection %q", g.Breed)
	}
	app.Screenshot("cat-coats")
	click(725, 665)
	app.Key("escape")
	wait()
	app.KeyDown("space")
	wait()
	if g.paused() || !g.jump.air || !g.wears(leafHat) {
		t.Fatal("unable to jump with gear after selection")
	}
	app.Screenshot("cat-jump")
	app.KeyUp("space")
}
