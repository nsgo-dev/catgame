package island

import (
	"fmt"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPlay(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.Advance(time.Second / 10)
	app.Find("island")
	app.Screenshot("meadow")
	app.Key("m")
	app.Advance(time.Second / 10)
	if !g.atlas {
		t.Fatal("map did not open")
	}
	app.Screenshot("island")
	app.Key("m")
	app.KeyDown("d")
	app.Advance(240 * time.Millisecond)
	app.Screenshot("walk")
	app.Advance(360 * time.Millisecond)
	app.KeyUp("d")
	if !g.Fish[0] {
		t.Fatalf("expected first fish, pos=%v tick=%d", g.Pos, g.tick)
	}
	var stored progress
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &stored); err != nil || !stored.Fish[0] {
		t.Fatalf("pickup not saved: %v %+v", err, stored)
	}
	x := g.Pos.X
	app.Advance(200 * time.Millisecond)
	if g.Pos.X != x {
		t.Fatal("key release did not stop movement")
	}
	app.Key("e")
	app.Advance(100 * time.Millisecond)
	if g.pulse == 0 {
		t.Fatal("meow did not show guidance")
	}
	pos := g.Pos
	app.KeyDown("space")
	app.Advance(250 * time.Millisecond)
	if !g.jump.air || g.jump.height < 1 || g.Pos != pos {
		t.Fatalf("standing jump: %+v at %+v", g.jump, g.Pos)
	}
	app.Screenshot("jump")
	app.KeyUp("space")
	app.Advance(500 * time.Millisecond)
	if g.jump.air || g.jump.height != 0 {
		t.Fatalf("landing: %+v", g.jump)
	}
	app.KeyDown("shift")
	app.Advance(100 * time.Millisecond)
	app.KeyUp("shift")
	if g.cool == 0 {
		t.Fatal("dash did not fire")
	}
}

func TestResumeAndLightTower(t *testing.T) {
	g := newGame()
	saved := g.progress
	saved.Pos = sites[6].point
	saved.Clock = 9000
	saved.Fish[0] = true
	for i := range saved.Visited {
		saved.Visited[i] = true
	}
	for i := range saved.Helped {
		saved.Met[i], saved.Found[i], saved.Helped[i] = true, true, true
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st := save.NewStorageStore(cx.Storage(), "catgame", save.WithVersion(1))
		if err := st.Save("island", saved); err != nil {
			t.Fatal(err)
		}
		return play(cx, g)
	}, nsgotest.Size(1296, 810))
	app.Advance(100 * time.Millisecond)
	if g.Pos != saved.Pos || g.Helped != saved.Helped || g.Fish != saved.Fish || g.Clock < saved.Clock {
		t.Fatal("failed to resume")
	}
	app.KeyDown("left")
	app.Advance(500 * time.Millisecond)
	app.KeyUp("left")
	app.KeyDown("up")
	app.Advance(220 * time.Millisecond)
	app.KeyUp("up")
	app.Key("e")
	app.Advance(100 * time.Millisecond)
	if !g.Lit {
		t.Fatalf("beacon unreachable from tower: %+v", g.Pos)
	}
	app.Screenshot("lighthouse")
	app.Key("m")
	app.Key("down")
	app.Key("down")
	app.Key("e")
	app.Advance(100 * time.Millisecond)
	if g.Pos != sites[1].point || g.atlas {
		t.Fatal("travel to shrine")
	}
	app.Screenshot("shrine")
}

// Every baked frame needs a clear gutter for bilinear sampling and a visible subject.
func TestKilnArtwork(t *testing.T) {
	assets := loadModels(nil)
	required := []string{"relics", "walk", "catfaces", "friends", "fish", "bridge", "bell", "cone", "shell", "crown", "sails", "garden0", "garden1", "garden2", "garden3"}
	for _, p := range layout.props {
		name, _, _ := p.model()
		required = append(required, name)
	}
	for _, name := range required {
		if assets[name].Pixels == nil {
			t.Fatalf("missing model %s", name)
		}
	}
	for name, asset := range assets {
		w, h := asset.Pixels.Rect.Dx(), asset.Pixels.Rect.Dy()
		cols, rows, cell := 1, 1, w
		switch name {
		case "walk":
			cols, rows, cell = 9, 8, 224
		case "catfaces":
			cols, rows, cell = 10, 6, 224
		case "friends":
			cols, cell = 3, 224
		case "relics":
			cols, rows, cell = 4, 3, 366
		}
		size := w / cols
		if w != size*cols || h != size*rows || size != cell {
			t.Errorf("%s: unexpected sheet %dx%d", name, w, h)
			continue
		}
		for row := range rows {
			for col := range cols {
				visible := 0
				for y := range size {
					for x := range size {
						if asset.Pixels.RGBAAt(col*size+x, row*size+y).A == 0 {
							continue
						}
						if x == 0 || y == 0 || x == size-1 || y == size-1 {
							t.Fatalf("%s: cell %d,%d touches border at %d,%d", name, col, row, x, y)
						}
						visible++
					}
				}
				if visible < size*size/100 {
					t.Errorf("%s: cell %d,%d appears empty", name, col, row)
				}
			}
		}
	}
}

func TestWebImageBudget(t *testing.T) {
	assets := loadModels(func(data []byte) core.ImageSource { return core.ImageSource{Data: data} })
	// Include both the minimap and the fallback world in the web canvas cache.
	pixels := 2 * width * height
	for name, asset := range assets {
		if name == "relics" {
			r := asset.Pixels.Bounds()
			pixels += r.Dx() * r.Dy()
		} else if len(asset.Data) == 0 || asset.Pixels != nil {
			t.Fatalf("%s must stay encoded on the web", name)
		}
	}
	if pixels > 1<<23 {
		t.Fatalf("web canvas cache exceeded: %d pixels", pixels)
	}
}

func TestTravelViews(t *testing.T) {
	g := newGame()
	for i := range g.Visited {
		g.Visited[i] = true
	}
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	for i := 1; i < len(sites); i++ {
		app.Key("m")
		app.Key("down")
		app.Key("e")
		app.Advance(100 * time.Millisecond)
		if g.Pos != sites[i].point || g.atlas {
			t.Fatalf("travel to %s", sites[i].name)
		}
		app.Screenshot(fmt.Sprintf("region-%d", i))
	}
}

func TestOrbitControls(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.Advance(100 * time.Millisecond)
	start := core.Point{X: 320, Y: 420}
	end := core.Point{X: 580, Y: 460}
	app.MouseDownAt("island", start, core.MouseButtonLeft)
	app.HoverAt("island", end)
	app.MouseUpAt("island", end, core.MouseButtonLeft)
	app.Advance(100 * time.Millisecond)
	if g.yaw < 1.5 || g.yaw > 1.65 {
		t.Fatalf("camera after drag %+v", g.orbit)
	}
	app.HoverAt("island", start)
	app.KeyDown("w")
	app.Advance(180 * time.Millisecond)
	app.KeyUp("w")
	if g.Pos.X < 970 || g.Pos.Y < 718 || g.Pos.Y > 722 {
		t.Fatalf("expected camera-relative movement, got %+v", g.Pos)
	}
	app.Screenshot("look")
}
