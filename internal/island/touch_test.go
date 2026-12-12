package island

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestPhoneControls(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(844, 390), nsgotest.Environment(core.Environment{OS: core.OSWeb, Pointer: core.PointerCoarse, Lifecycle: core.LifecycleActive}))
	app.Advance(time.Second / 10)
	start := g.Pos
	stick := app.Touch("island", core.Point{X: 88, Y: 302})
	stick.Move(core.Point{X: 135, Y: 302})
	app.Advance(100 * time.Millisecond)
	if g.Pos.X <= start.X {
		t.Fatalf("no movement: %v -> %v", start, g.Pos)
	}
	look := app.Touch("island", core.Point{X: 420, Y: 160})
	look.Move(core.Point{X: 500, Y: 164})
	look.Lift()
	if g.yaw < 0.45 || g.yaw > 0.5 {
		t.Fatalf("drag rotated camera by %v", g.yaw)
	}
	jump := app.Touch("island", core.Point{X: 781, Y: 322})
	app.Advance(80 * time.Millisecond)
	if !g.jump.air || !g.jump.held || !g.moving {
		t.Fatalf("moving jump: %+v moving=%v", g.jump, g.moving)
	}
	jump.Lift()
	app.Advance(40 * time.Millisecond)
	if g.jump.held || !g.moving {
		t.Fatal("lifting jump interrupted joystick or left jump held")
	}
	stick.Cancel()
	app.Advance(time.Second)
	if g.moving {
		t.Fatal("still moving after cancellation")
	}
	app.Touch("island", core.Point{X: 690, Y: 335}).Lift()
	if g.dash == 0 {
		t.Fatal("dash button did not trigger")
	}
}

func TestRotateAndTouchTargets(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(390, 844), nsgotest.Environment(core.Environment{OS: core.OSWeb, Pointer: core.PointerCoarse, Lifecycle: core.LifecycleActive}))
	app.Advance(100 * time.Millisecond)
	tap := func(x, y core.Points) { app.Touch("island", core.Point{X: x, Y: y}).Lift() }
	start := g.Pos
	stick := app.Touch("island", core.Point{X: 82, Y: 756})
	stick.Move(core.Point{X: 125, Y: 756})
	app.Advance(100 * time.Millisecond)
	stick.Lift()
	tap(265, 662)
	if g.Pos != start || g.paused() || g.moving || g.tick != 0 {
		t.Fatal("portrait must pause the island and block hidden touch targets")
	}
	app.Resize(844, 390)
	app.Advance(100 * time.Millisecond)
	for i, key := range tabs {
		tap(622, 43)
		tap(core.Points(279+i*95), 108)
		if ![]bool{g.character, g.bag, g.journal, g.atlas}[i] {
			t.Fatalf("%s did not open", key.name)
		}
		tap(812, 32)
		if g.paused() {
			t.Fatalf("%s did not close", key.name)
		}
	}
	f := app.Touch("island", core.Point{X: 82, Y: 299})
	f.Move(core.Point{X: 125, Y: 299})
	app.Advance(80 * time.Millisecond)
	if !g.moving {
		t.Fatal("landscape stick not moving")
	}
	tap(780, 64)
	if !g.atlas {
		t.Fatal("map did not open while moving")
	}
	tap(812, 32)
	app.Advance(50 * time.Millisecond)
	if g.moving {
		t.Fatal("resumed movement after closing map")
	}
	f.Lift()
	app.Touch("island", core.Point{X: 131, Y: 299})
	app.Advance(100 * time.Millisecond)
	tick := g.tick
	app.Resize(390, 844)
	app.Advance(200 * time.Millisecond)
	if g.tick != tick {
		t.Fatal("rotation did not freeze simulation")
	}
	app.Resize(844, 390)
	app.Advance(100 * time.Millisecond)
	if g.moving || g.tick <= tick {
		t.Fatal("rotation left stale directional input or did not resume")
	}
}

func TestLandscapeActivityControls(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(844, 390), nsgotest.Environment(core.Environment{OS: core.OSIOS, Pointer: core.PointerFine, Lifecycle: core.LifecycleActive}))
	tap := func(x, y core.Points) { app.Touch("island", core.Point{X: x, Y: y}).Lift() }
	app.Advance(100 * time.Millisecond)
	tap(622, 43)
	tick := g.tick
	app.Advance(100 * time.Millisecond)
	if g.tick != tick {
		t.Fatal("quick menu did not pause the island")
	}
	tap(279, 195)
	if !g.board {
		t.Fatal("activities did not open")
	}
	g.startArena(crab)
	tap(812, 32)
	if !g.play.paused {
		t.Fatal("challenge pause target did not respond")
	}
	g.leaveArena()
	g.enterTown()
	tap(690, 335)
	if g.dash == 0 {
		t.Fatal("town dash did not respond")
	}
	tap(812, 32)
	if g.play != nil {
		t.Fatal("town exit did not respond")
	}
	g.depart(diving)
	before := g.motion.depth
	tap(795, 315)
	if g.motion.depth != before+1 {
		t.Fatal("dive touch target did not respond")
	}
	tap(812, 32)
	if g.motion.mode != 0 {
		t.Fatal("dive exit did not respond")
	}
}

func TestTouchTravel(t *testing.T) {
	g := newGame()
	g.enterTown()
	if !g.canSteer() {
		t.Fatal("town requires steering")
	}
	g.leaveArena()
	g.depart(diving)
	before := g.motion.depth
	l := phoneLayout(core.Bounds{Size: core.Size{Width: 390, Height: 844}})
	l.travelButtons(g, func(key, _ string, _, _ float32) {
		if key == "space" {
			g.key(key)
		}
	})
	if g.motion.depth != before+1 {
		t.Fatal("dive button did not change depth")
	}
}

func TestSafeLandscapeTargets(t *testing.T) {
	g := newGame()
	for _, size := range []core.Size{{Width: 480, Height: 250}, {Width: 667, Height: 320}, {Width: 750, Height: 349}, {Width: 932, Height: 430}} {
		l := phoneLayout(core.Bounds{Origin: core.Point{X: 47, Y: 5}, Size: size})
		for i, skill := range skills {
			x, y, r := l.skill(i)
			if x-r < l.left || x+r > l.right || y-r < l.top || y+r+9 > l.bottom {
				t.Fatalf("%v: skill %s outside safe area", size, skill.name)
			}
			for _, delta := range []float32{-21, 0, 21} {
				if k := l.action(g, core.Point{X: core.Points(x + delta), Y: core.Points(y)}); k != skill.key {
					t.Fatalf("%v: skill %s hit %s", size, skill.name, k)
				}
			}
		}
		for i, item := range g.menuItems() {
			x, y := l.menuPoint(i)
			if k := l.menuKey(g, core.Point{X: core.Points(x), Y: core.Points(y)}); k != item.key {
				t.Fatalf("menu %s hit %s", item.name, k)
			}
		}
	}
}
