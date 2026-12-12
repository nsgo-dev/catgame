package island

import (
	"fmt"
	"math"
)

const (
	gliding = iota + 1
	railway
	diving
)

type travel struct {
	mode                        int
	at                          point
	alt, depth                  float64
	view                        orbit
	gate, leg, timer, stop, air int
	folding                     bool
}

var lineStops = [...]int{0, 1, 2, 3, 4, 6, 5}
var reef = [...]struct {
	point
	depth float64
}{
	{point{0, 26}, 2}, {point{70, -28}, 7}, {point{-88, -54}, 4}, {point{0, -115}, 6},
}
var thermals = [...]point{{960, 600}, {960, 455}, {963, 294}, {1107, 214}, {1350, 350}, {1530, 584}, {1560, 832}, {1310, 1030}, {1020, 1190}, {740, 1050}, {511, 924}, {342, 636}, {493, 434}, {661, 325}, {828, 485}}

func gateHeight(i int) float64 { return 12 + float64(i%3) }
func railAt(t float64) point {
	t = math.Mod(t+14, 7)
	i := int(t)
	u := t - float64(i)
	p := func(k int) point { return sites[lineStops[(i+k+7)%7]].point }
	a, b, c, d := p(-1), p(0), p(1), p(2)
	// Extend the tangent at the meadow to round the tightest bend.
	tangent := func(i int) float64 {
		if i%7 == 0 {
			return .86
		}
		return .5
	}
	cubic := func(a, b, c, d float64) float64 {
		left, right := (c-a)*tangent(i), (d-b)*tangent(i+1)
		return b + u*(left+u*(3*(c-b)-2*left-right+u*(2*(b-c)+left+right)))
	}
	return point{cubic(a.X, b.X, c.X, d.X), cubic(a.Y, b.Y, c.Y, d.Y)}
}

const legTicks = 450

func (m travel) railTime() float64 { return float64(m.leg) + float64(m.timer)/legTicks }
func (g *game) maxAir() int        { return 60 * (60 + 15*g.Skills[1]) }
func (g *game) travelPoint() point {
	if g.motion.mode != 0 {
		return g.motion.at
	}
	return g.Pos
}
func (g *game) depart(mode int) {
	m := travel{mode: mode, at: g.Pos, view: g.orbit, gate: -1}
	g.resetMotion()
	g.handbook, g.hidden, g.stalking, g.holding = false, false, false, false
	g.perch, g.soaring, g.fishing, g.performing, g.leapTicks, g.pulse, g.toast = 0, 0, 0, 0, 0, 0, 0
	g.jump = jumpState{}
	g.dir = point{0, -1}
	g.orbit = orbit{pitch: .37, distance: 11}
	switch mode {
	case gliding:
		m.alt = 14 + float64(floorHeight(g.Pos))
		g.action(jumpCue)
	case railway:
		for j, i := range lineStops {
			if sites[i].distance(g.Pos) < sites[lineStops[m.leg]].distance(g.Pos) {
				m.leg = j
			}
		}
		m.at = railAt(m.railTime())
		m.alt = 11.38
		g.alignRail(m)
		g.yaw += .78
		g.orbit.distance = 13.3
		g.action(checkpointCue)
	case diving:
		m.at = point{0, 108}
		m.air = g.maxAir()
		m.depth = 2
		m.alt = 6
		g.ReefVisits++
		g.wet = 1
		g.sound(splashCue)
	}
	g.motion = m
}
func (g *game) alignRail(m travel) {
	g.dir = direction(m.at, railAt(m.railTime()+.005))
	g.yaw = math.Atan2(g.dir.X, -g.dir.Y)
}
func (g *game) disembark(land bool) {
	m := g.motion
	g.orbit = m.view
	g.motion = travel{}
	g.resetMotion()
	g.jump = jumpState{}
	if m.mode == diving {
		g.wet = 1
		g.changeNeed(2, -55)
		g.sound(splashCue)
		g.say("返回岸边 · 清洁恢复")
		return
	}
	if !land {
		g.say("已回到出发地")
		return
	}
	before := g.progress
	g.Pos = g.landingNear(m.at)
	g.discover()
	g.noteRewards(before)
	g.action(landCue)
}
func (g *game) nearestSpecimen() (int, float64) {
	i, d := -1, math.Inf(1)
	for j, p := range reef {
		if dist := g.motion.at.distance(p.point); !g.Seen[8+j] && dist < d {
			i, d = j, dist
		}
	}
	return i, d
}
func railCar(t float64, j int) float64 {
	if j == 0 {
		return t
	}
	// Solve for the coupling distance along the curve, even where its parameter speed changes.
	p := railAt(t)
	lo, hi := 0., .5
	for range 12 {
		mid := (lo + hi) / 2
		if p.distance(railAt(t+float64(j)*mid)) < unit*5.35 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return t + float64(j)*hi
}
func (g *game) travelKey(k string) {
	m := &g.motion
	if k == "escape" {
		g.disembark(false)
		return
	}
	switch m.mode {
	case gliding:
		if k == "x" || k == "space" {
			m.folding = true
		}
	case railway:
		if k == "e" && m.stop > 0 {
			g.disembark(true)
		}
	case diving:
		switch k {
		case "space":
			m.depth = min(8, m.depth+1)
		case "q":
			m.depth = max(0, m.depth-1)
		case "e":
			i, d := g.nearestSpecimen()
			if i < 0 {
				g.say("海洋图鉴已集齐 · Esc 返回岸边")
				return
			}
			if d > 33 || math.Abs(m.depth-reef[i].depth) > 1 {
				g.say("靠近目标并对准深度")
				return
			}
			g.record(8 + i)
			g.say("观察 · " + species[8+i].name)
		}
	}
}
func (g *game) stepTravel(dx, dy float64) {
	m := &g.motion
	dir := direction(point{}, point{dx, dy})
	switch m.mode {
	case gliding:
		if dir != (point{}) {
			delta := math.Remainder(math.Atan2(dir.X, dir.Y)-math.Atan2(g.dir.X, g.dir.Y), 2*math.Pi)
			a := math.Atan2(g.dir.X, g.dir.Y) + min(.039, max(-.039, delta))
			g.dir = point{math.Sin(a), math.Cos(a)}
		}
		speed := 1.33
		if m.folding {
			speed = .62
		}
		p := m.at.along(g.dir, speed)
		if p.X > 20 && p.Y > 20 && p.X < 1900 && p.Y < 1420 {
			m.at = p
		} else {
			m.folding = true
		}
		m.alt -= .021 * (1 - .12*float64(g.Skills[0]))
		if m.folding {
			m.alt -= .15
		} else {
			for i, p := range thermals {
				if m.at.distance(p) < 34 && math.Abs(m.alt-gateHeight(i)) < 3.3 && m.gate != i {
					m.gate = i
					m.timer = 58
					g.FlightGates++
					g.Coins += 3
					g.action(checkpointCue)
					g.say(fmt.Sprintf("乘风 · 第 %d 环   +3", g.FlightGates))
				}
			}
			if m.timer > 0 {
				m.timer--
				m.alt = min(16, m.alt+.06)
			}
		}
		if m.alt <= max(.1, float64(floorHeight(m.at)))+min(1.5, g.isle.support(m.at)) {
			g.disembark(true)
		}
	case railway:
		if m.stop > 0 {
			m.stop--
			return
		}
		m.timer++
		if m.timer >= legTicks {
			m.timer = 0
			m.leg = (m.leg + 1) % 7
			m.stop = 210
			i := lineStops[m.leg]
			g.RailStops++
			g.Stations[i] = true
			g.action(checkpointCue)
		}
		m.at = railAt(m.railTime())
		yaw := math.Atan2(g.dir.X, -g.dir.Y)
		look := g.yaw - yaw
		g.alignRail(*m)
		g.yaw += look
	case diving:
		if dir != (point{}) {
			g.dir = dir
			m.at = m.at.along(dir, 1.05).inside(147)
		}
		g.moving = dir != (point{})
		g.gait.advance(.8, false)
		m.alt += (8 - m.depth - m.alt) * .1
		if m.depth == 0 {
			m.air = g.maxAir()
		} else {
			m.air--
		}
		if m.air <= 0 {
			g.disembark(false)
			g.say("氧气耗尽 · 已安全返回岸边")
		}
	}
}
