package island

import "math"

type placement struct {
	At        point
	Turn, Dye int
	Set       bool
}

var dyes = [...]string{"原色", "樱粉", "松绿", "海蓝", "蜜橘"}

func (a *arena) roomID() int {
	if a.indoor {
		return 1
	}
	return 0
}
func (g *game) itemPlacement(i int) placement {
	a := g.play
	p := g.Arrangement[a.roomID()][i]
	if a.editing && i == a.slot && a.draft.Set {
		p = a.draft
	}
	if !p.Set {
		p.At = spots[i]
	}
	return p
}
func (g *game) selectSpot(i int) {
	a := g.play
	a.slot = i
	a.draft = g.Arrangement[a.roomID()][i]
	if id := g.decorSlots()[i]; id > 0 && id < len(furnishings) {
		a.choice = id
	}
}
func (g *game) adjustDecor(k string) bool {
	a := g.play
	p := g.itemPlacement(a.slot)
	switch k {
	case "w", "up":
		p.At.Y -= 4
	case "s", "down":
		p.At.Y += 4
	case "a":
		p.At.X -= 4
	case "d":
		p.At.X += 4
	case "r":
		p.Turn = (p.Turn + 1) % 8
	case "t":
		p.Dye = (p.Dye + 1) % len(dyes)
	case "z":
		g.selectSpot((a.slot + slotsPerPage) % len(spots))
		return true
	case "q":
		a.choice = (a.choice + 1) % len(furnishings)
		return true
	default:
		return false
	}
	a.draft = p.clamped()
	return true
}
func (p placement) clamped() placement {
	p.Set = true
	p.At.X = max(-89, min(89, p.At.X))
	p.At.Y = max(-62, min(81, p.At.Y))
	return p
}
func (g *game) editFloor(x, y float64, canvas bool) {
	a := g.play
	p := g.itemPlacement(a.slot)
	if canvas {
		p.At = point{(x - 458) / 1.84, (y - 407) / 1.84}
	} else {
		// Intersect the pointer ray with the deck plane in the fixed editing camera.
		scale := math.Tan(.48) / 405
		sn, cs := math.Sincos(1.09)
		slope := (405 - y) * scale
		depth := (18.8*sn + .34) / (sn - slope*cs)
		p.At = point{unit * (4.4 + (x-648)*scale*depth), unit * (-.26 + 18.8*cs - depth*(cs+slope*sn))}
	}
	a.draft = p.clamped()
}
func (g *game) validPlacement(p point) bool {
	a := g.play
	if p.distance(a.at) < 20 {
		return false
	}
	for i, id := range g.decorSlots() {
		if id != 0 && i != a.slot && p.distance(g.itemPlacement(i).At) < 34 {
			return false
		}
	}
	for _, q := range []point{{60, -88}, {-60, -88}} {
		if p.distance(q) < 32 {
			return false
		}
	}
	return true
}
