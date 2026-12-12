package island

import (
	"math"
	"testing"
)

func TestJumpHeightAndLanding(t *testing.T) {
	for _, hold := range []bool{false, true} {
		g := newGame()
		start := g.Pos
		g.key("space")
		g.jump.held = hold
		apex := 0.
		ticks := 0
		for ; ticks < 70; ticks++ {
			g.step(0, 0)
			apex = max(apex, g.jump.height)
			if !g.jump.air {
				break
			}
		}
		if g.Pos != start || g.jump.height != 0 || g.jump.air || g.cool != 0 {
			t.Fatalf("jump moved or failed to settle: %+v", g.jump)
		}
		if hold && (apex < 1.5 || apex > 1.6 || ticks < 34 || ticks > 39) {
			t.Fatalf("full jump %f in %d ticks", apex, ticks)
		}
		if !hold && (apex < .5 || apex > .62 || ticks > 24) {
			t.Fatalf("short jump %f in %d ticks", apex, ticks)
		}
		t.Logf("held=%v apex=%.2f airtime=%.2fs", hold, apex, float64(ticks+1)/60)
	}
}

func TestJumpPoses(t *testing.T) {
	for _, hold := range []bool{false, true} {
		g := newGame()
		rest := g.pose()
		g.key("space")
		g.jump.held = hold
		var push, tuck, reach bool
		var frontPeak, hindPeak float32
		var frontTick, hindTick int
		for range 60 {
			g.step(0, 0)
			if !g.jump.air {
				break
			}
			p := g.pose()
			hind, front := p.Paws[0], p.Paws[1]
			if front.Y > frontPeak {
				frontPeak, frontTick = front.Y, g.jump.flightTicks
			}
			if hind.Y > hindPeak {
				hindPeak, hindTick = hind.Y, g.jump.flightTicks
			}
			if p.Spine.X != 0 || math.Abs(float64(p.Bend.X)) > .3 {
				t.Fatalf("torso bounced or pitched too far in flight: %+v", p)
			}
			if g.jump.velocity > 0 && front.X > .15 {
				t.Fatal("forepaws reached out before the descent")
			}
			switch {
			case g.jump.velocity > 0 && p.Bend.X > .18 && hind.X < -.5 && front.Y > hind.Y+.3:
				push = true
			case push && math.Abs(g.jump.velocity) < 1 && hind.X > -.25 && front.X < 0 && min(hind.Y, front.Y) > .55 && p.Bend.Y > .06:
				tuck = true
			case tuck && g.jump.velocity < 0 && p.Bend.X < -.15 && front.X > .5 && front.Y < hind.Y-.3:
				reach = true
			}
		}
		if !reach || g.jump.air {
			t.Fatalf("held=%v push=%v tuck=%v reach=%v air=%v", hold, push, tuck, reach, g.jump.air)
		}
		if hindTick-frontTick < 3 {
			t.Fatalf("paws folded together at ticks %d and %d", frontTick, hindTick)
		}
		lowest := float32(0)
		recovering := false
		for range landingTicks {
			before := g.pose().Spine.X
			g.step(0, 0)
			after := g.pose().Spine.X
			if after > 0 || recovering && after < before {
				t.Fatal("landing rebounded past rest or dipped twice")
			}
			recovering = recovering || after > before
			lowest = min(lowest, after)
		}
		if lowest > -.1 || lowest < -.22 {
			t.Fatalf("unexpected landing compression %f", lowest)
		}
		if g.pose() != rest {
			t.Fatal("jump did not return to rest")
		}
	}
}

func TestRunningJumpTransition(t *testing.T) {
	g := newGame()
	for range 6 {
		g.step(0, -1)
	}
	g.key("space")
	g.jump.held = true
	for tick := 1; tick <= 3; tick++ {
		g.step(0, -1)
		weight := g.pose().Spine.W
		if tick == 1 && (weight <= 0 || weight >= .5) || tick == 3 && weight != 1 {
			t.Fatalf("takeoff weight %f at tick %d", weight, tick)
		}
	}
}

func TestJumpCamera(t *testing.T) {
	g := newGame()
	level := g.camera(1.6).Eye.Y
	g.key("space")
	g.jump.held = true
	g.step(0, 0)
	if lift := g.camera(1.6).Eye.Y - level; lift < 0 || lift > .01 {
		t.Fatalf("camera jerked at takeoff: %f", lift)
	}
	for range 19 {
		g.step(0, 0)
	}
	if lift := g.camera(1.6).Eye.Y - level; lift < .25 || lift > .35 {
		t.Fatalf("camera lost framing at apex: %f", lift)
	}
}

func TestJumpBufferAndSteering(t *testing.T) {
	g := newGame()
	start := g.Pos
	g.jump.held = true
	g.key("space")
	for range 10 {
		g.step(0, -1)
	}
	g.key("space")
	for range 10 {
		g.step(1, 0)
	}
	if g.jump.velocity >= 0 || g.Pos.X <= start.X+5 || g.Pos.Y >= start.Y-15 {
		t.Fatalf("unexpected midair control %+v %+v", g.Pos, g.jump)
	}
	for range 20 {
		if g.jump.height < .42 {
			break
		}
		g.step(0, 0)
	}
	g.key("space")
	for range 6 {
		g.step(0, 0)
	}
	if !g.jump.air || g.jump.velocity <= 0 {
		t.Fatalf("jump before landing was lost: %+v", g.jump)
	}
	g.key("m")
	frozen := g.jump
	g.step(1, 0)
	if g.jump != frozen {
		t.Fatal("jump advanced under map")
	}
	g.key("enter")
	if g.jump != (jumpState{}) {
		t.Fatal("jump survived travel")
	}
}

func TestJumpObstacles(t *testing.T) {
	for _, kind := range []string{"fence", "stone", "cottage"} {
		g := newGame()
		start := g.Pos
		g.isle = &island{props: []prop{{point: start.offset(0, -30), kind: kind, rx: 13, ry: 3}}}
		g.jump.held = true
		g.key("space")
		for range 44 {
			g.step(0, -1)
		}
		traveled := start.Y - g.Pos.Y
		if kind == "cottage" && traveled > 23 || kind != "cottage" && traveled < 60 {
			t.Fatalf("%s crossed %.2f", kind, traveled)
		}
	}
	g := newGame()
	g.isle = &island{props: []prop{{point: g.Pos.offset(0, -30), kind: "stone", rx: 8, ry: 6}}}
	g.key("space")
	g.jump.held = true
	for range 17 {
		g.step(0, -1)
	}
	for range 30 {
		g.step(0, 0)
	}
	if g.jump.air || math.Abs(g.jump.height-.8) > .001 {
		t.Fatalf("stone landing %+v", g.jump)
	}
	for i := 0; i < 15 && !g.jump.air; i++ {
		g.step(0, -1)
	}
	if g.jump.grace == 0 {
		t.Fatal("missing grace on step off")
	}
	if math.Abs(float64(g.pose().Bend.X)) > .08 {
		t.Fatal("stepping off a ledge snapped into a dive")
	}
	g.key("space")
	g.step(0, -1)
	if g.jump.velocity <= 0 {
		t.Fatal("missed late jump")
	}
}
