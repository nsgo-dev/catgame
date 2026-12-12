package island

import (
	"math"
	"testing"
)

func TestPlantedPaw(t *testing.T) {
	for _, step := range []float64{.4, 1.52} {
		var a gait
		a.weight = 1
		initial, _ := pawPath(0)
		for d := 0.; d < stance*strideLength*unit*catScale; d += step {
			z, lift := pawPath(a.cycle)
			if drift := d + (z-initial)*unit*catScale; math.Abs(drift) > 1e-6 || lift != 0 {
				t.Fatalf("drift %f, lift %f", drift, lift)
			}
			a.advance(step, false)
		}
	}
	end, h := pawPath(1)
	start, _ := pawPath(0)
	if math.Abs(start-end) > 1e-6 || h > 1e-6 {
		t.Fatal("stride loop discontinuity")
	}
}

func TestStrideStopsAtObstacle(t *testing.T) {
	g := newGame()
	for range 6 {
		g.step(0, -1)
	}
	if g.gait.weight != 1 {
		t.Fatal("missing stride")
	}
	p := g.Pos
	g.isle = &island{props: []prop{{point: p.offset(0, -6), kind: "fence", rx: 10, ry: 2}}}
	for range 5 {
		g.step(0, -1)
	}
	if g.Pos != p || g.moving || g.gait != (gait{}) {
		t.Fatalf("walking into obstacle: %+v", g.gait)
	}
	g.step(1, 0)
	g.step(0, 0)
	for range 5 {
		g.step(0, 0)
	}
	if g.gait != (gait{}) {
		t.Fatal("legs did not settle")
	}
}

func TestPawHeightOnSlope(t *testing.T) {
	g := newGame()
	g.Pos = point{960, 595}
	pose := g.pose()
	if pose.Paws[0].Y == pose.Paws[1].Y {
		t.Fatal("expected sloping terrain")
	}
	for i, paw := range pose.Paws {
		x := .36
		if i >= 2 {
			x = -x
		}
		z := -.79
		if i%2 == 1 {
			z = .79
		}
		at := g.Pos.offset(x*unit*catScale, -(z+.069)*unit*catScale)
		sole := floorHeight(g.Pos) + (paw.Y-.16)*catScale
		if abs32(sole-floorHeight(at)) > .001 {
			t.Fatalf("paw %d on slope: %f instead of %f", i, sole, floorHeight(at))
		}
	}
}
