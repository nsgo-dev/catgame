package island

import (
	"math"
	"testing"
)

func TestEntireIslandOnFoot(t *testing.T) {
	g := newGame()
	start := g.Pos
	// Flood only walkable ground at less than one dash step, then replay the paths through the simulation.
	parent := map[point]point{start: start}
	queue := []point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, q := range []point{p.offset(4, 0), p.offset(0, 4), p.offset(-4, 0), p.offset(0, -4)} {
			if _, seen := parent[q]; !seen && g.isle.canWalk(q.offset(-2, -2)) && g.isle.canWalk(q.offset(-2, 2)) && g.isle.canWalk(q.offset(2, -2)) && g.isle.canWalk(q.offset(2, 2)) {
				parent[q] = p
				queue = append(queue, q)
			}
		}
	}
	var back []point
	walk := func(goal point, radius float64) {
		t.Helper()
		nearest := start
		for p := range parent {
			if p.distance(goal) < nearest.distance(goal) {
				nearest = p
			}
		}
		if nearest.distance(goal) >= radius {
			t.Fatalf("unreachable %v, closest %v", goal, nearest)
		}
		var path []point
		for p := nearest; p != start; p = parent[p] {
			path = append(path, p)
		}
		follow := func(q point) {
			for range 5 {
				if g.Pos.distance(q) < 0.8 {
					break
				}
				g.step(q.X-g.Pos.X, q.Y-g.Pos.Y)
			}
			if g.Pos.distance(q) > 1.6 {
				t.Fatalf("blocked at %v going to %v via %v", g.Pos, goal, q)
			}
		}
		for _, q := range back {
			follow(q)
		}
		follow(start)
		for i := len(path) - 1; i >= 0; i-- {
			follow(path[i])
		}
		back = path
	}
	for _, activity := range outing {
		walk(activity.point, 26)
	}
	for _, s := range sites {
		if !g.isle.canWalk(s.point) {
			t.Errorf("unsafe travel point %s", s.name)
		}
		walk(s.point, 5)
	}
	for _, f := range fish {
		walk(f, 12)
	}
	for _, q := range errands {
		walk(q.cat, 30)
		g.key("e")
		walk(q.lost, 14)
		walk(q.cat, 30)
		g.key("e")
	}
	walk(beacon, 33)
	g.key("e")
	if !g.Lit || count(g.Fish[:]) != len(fish) || count(g.Visited[:]) != len(sites) {
		t.Fatalf("incomplete: %+v", g.progress)
	}
}

func TestCameraDistance(t *testing.T) {
	g := newGame()
	if got := g.camera(1.6).Time.Z; got != defaultDistance {
		t.Fatalf("starting camera distance %v", got)
	}
	g.zoom(100)
	zoom := g.distance
	if zoom <= defaultDistance {
		t.Fatal("no room to zoom out")
	}
	for i := range sites {
		g.selection = (i + 1) % len(sites)
		g.Visited[g.selection] = true
		g.travel()
		if g.distance != zoom {
			t.Fatalf("travel to %d reset zoom", g.selection)
		}
	}
	obstacle := prop{point: g.Pos.offset(0, 48), kind: "tree", rx: 9, ry: 6}
	g.isle = &island{props: []prop{obstacle}}
	if got := g.camera(1.6).Time.Z; got != float32(zoom) {
		t.Fatalf("tree pushed camera to %v", got)
	}
	g.isle.props[0].kind = "cottage"
	if got := g.camera(1.6).Time.Z; got >= 3 {
		t.Fatalf("camera went through wall at %v", got)
	}
}

func TestMovementAndTravel(t *testing.T) {
	g := newGame()
	start := g.Pos
	g.step(1, 1)
	if math.Abs(g.Pos.distance(start)-1.52) > 0.001 {
		t.Fatal("diagonal speed")
	}
	g.key("shift")
	g.step(1, 0)
	if g.Pos.distance(start) < 6 {
		t.Fatal("dash")
	}
	g.key("shift")
	if g.dash != 11 {
		t.Fatal("dash should cool down")
	}
	g.key("m")
	g.key("right")
	p := g.progress
	g.step(1, 0)
	g.key("enter")
	if g.progress != p || !g.atlas {
		t.Fatal("map did not pause, or allowed locked travel")
	}
	g.key("left")
	g.key("enter")
	if g.Pos != start || g.atlas || g.dash != 0 {
		t.Fatal("return to meadow")
	}
	g.Pos = point{river(620) - 32, 620}
	for range 12 {
		g.step(1, 0)
	}
	if g.Pos.X >= river(620)-30 {
		t.Fatal("crossed water")
	}
	g.Pos = beacon.offset(0, 30)
	g.key("e")
	if g.Lit {
		t.Fatal("lit without embers")
	}
}
