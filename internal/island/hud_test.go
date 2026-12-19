package island

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDashImpactAndHeal(t *testing.T) {
	g := newGame()
	g.isle = &island{props: []prop{{point: g.Pos.offset(0, -10), kind: "cottage", rx: 6, ry: 5}}}
	for range 10 {
		g.step(0, -1)
	}
	if g.hp() != 100 {
		t.Fatal("walking cost health")
	}
	g.key("shift")
	for range 12 {
		g.step(0, -1)
	}
	if g.hp() != 90 || g.dash != 0 {
		t.Fatalf("dash impact: %d hp", g.hp())
	}
	g.Injury = 55
	g.key("q")
	g.key("q")
	if g.hp() != 75 {
		t.Fatalf("healing cooldown: %d", g.hp())
	}
	for range healCooldown {
		g.step(0, 0)
	}
	g.key("q")
	if g.hp() != 100 {
		t.Fatal("did not recover")
	}
}

func TestIndependentPanels(t *testing.T) {
	g := newGame()
	click := func(x, y float32) {
		k := g.hudClick(x, y)
		if k == "" {
			t.Fatalf("no hit at %v %v", x, y)
		}
		if k != "select" {
			g.key(k)
		}
	}
	click(1044, 738)
	click(1108, 738)
	click(1080, 151)
	click(1200, 240)
	if !g.previewing() || !g.bag || g.item != 2 {
		t.Fatal("bag replaced character")
	}
	click(1172, 738)
	if !g.journal || g.previewing() {
		t.Fatal("journal not isolated")
	}
	click(1042, 172)
	click(1236, 738)
	if !g.atlas || g.previewing() {
		t.Fatal("map not isolated")
	}
	click(1167, 105)
	if !g.previewing() || !g.bag || g.item != 2 || g.bagTab != 1 {
		t.Fatal("lost equipment selection")
	}
	g.key("escape")
	if !g.previewing() || g.bag {
		t.Fatal("escape closed both panels")
	}
	click(90, 423)
	if !g.bag || !g.previewing() || g.bagTab != 1 {
		t.Fatal("equipment shortcut")
	}
	click(366, 77)
	if !g.bag || g.character {
		t.Fatal("closing character closed bag")
	}
	g.key("c")
	g.key("escape")
	if !g.bag || g.character {
		t.Fatal("escape ignored panel order")
	}
	click(1230, 77)
	if g.paused() {
		t.Fatal("last panel left game paused")
	}
}

func TestHUDControls(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1440, 810))
	wait := func() { app.Advance(70 * time.Millisecond) }
	click := func(x, y core.Points) {
		p := core.Point{X: x + 72, Y: y}
		app.MouseDownAt("island", p, core.MouseButtonLeft)
		app.MouseUpAt("island", p, core.MouseButtonLeft)
		wait()
	}
	wait()
	app.Screenshot("adventure")
	app.HoverAt("island", core.Point{X: 852, Y: 732})
	wait()
	if g.hover != "q" {
		t.Fatalf("heal hover: %q", g.hover)
	}
	app.HoverAt("island", core.Point{X: 720, Y: 400})
	for i, k := range []string{"c", "b", "j"} {
		click(1044+core.Points(i*64), 744)
		if ![3]bool{g.character, g.bag, g.journal}[i] {
			t.Fatalf("opening %s", k)
		}
		tick := g.tick
		app.KeyDown("w")
		wait()
		app.KeyUp("w")
		if g.tick != tick {
			t.Fatal("simulation advanced behind menu")
		}
		app.Screenshot([]string{"profile", "bag", "jobs"}[i])
		if k == "b" {
			click(1080, 370)
			if g.item != 4 || g.inventory()[g.item].name != "松果" {
				t.Fatal("inventory selection")
			}
		}
		if k == "j" {
			click(600, 395)
			if g.Tracked != 2 {
				t.Fatalf("track %d", g.Tracked)
			}
		} else if k == "c" {
			click(366, 77)
		} else {
			click(1230, 77)
		}
		if g.paused() {
			t.Fatal("menu did not close")
		}
	}
	if p, _ := g.guide(); p != errands[1].cat {
		t.Fatal("tracked target not used")
	}
	g.Met[1] = true
	if p, _ := g.guide(); p != errands[1].lost {
		t.Fatal("tracking did not advance")
	}
	g.Found[1] = true
	g.Injury = 40
	wait()
	app.Screenshot("progress-hud")
	click(1236, 744)
	if !g.atlas {
		t.Fatal("map button")
	}
	app.Key("escape")
	click(780, 732)
	if g.hp() != 90 {
		t.Fatalf("heal click: %d", g.hp())
	}
	var saved progress
	store := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := store.Load("island", &saved); err != nil || saved.Tracked != 2 || saved.Injury != 10 {
		t.Fatalf("quest and health save: %+v %v", saved, err)
	}
	app.Screenshot("healing")
	click(516, 732)
	if !g.jump.air {
		t.Fatal("jump click")
	}
	app.Advance(time.Second)
	click(604, 732)
	if g.cool == 0 {
		t.Fatal("dash click")
	}
	click(692, 732)
	if g.pulse == 0 {
		t.Fatal("meow click")
	}
	app.Key("m")
	click(970, 243)
	click(1000, 664)
	if !g.atlas || g.selection != 1 {
		t.Fatal("locked travel")
	}
	click(970, 184)
	click(1000, 664)
	if g.paused() || g.Pos != sites[0].point {
		t.Fatal("map travel click")
	}
}
