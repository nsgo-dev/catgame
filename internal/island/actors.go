package island

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

func sparkle(d *core.Drawing, x, y, r float32, c core.Color) {
	d.SetFillColor(c).BeginPath().MoveTo(x, y-r*1.35).
		QuadTo(x+r*.12, y-r*.12, x+r, y).QuadTo(x+r*.12, y+r*.12, x, y+r*1.35).
		QuadTo(x-r*.12, y+r*.12, x-r, y).QuadTo(x-r*.12, y-r*.12, x, y-r*1.35).Fill()
}

func (s *scene) hero(d *core.Drawing, g *game) {
	p, h := g.heightPath()
	x, y := project(g, p)
	if g.hidden {
		return
	}
	y -= float32(h) * 26
	if g.dash > 0 {
		for i := range 6 {
			u, v := x-float32(g.dir.X)*float32(29+i*17), y-float32(g.dir.Y)*float32(29+i*17)
			halo(d, u, v, 28, 21, core.RGBA(0xfff8d6, .55))
			sparkle(d, u, v, 7, core.RGB(0xfff5d7))
		}
	}
	shadow(d, x, y, 65)
	y -= float32(g.jump.height) * 78
	row := (int(math.Round(math.Atan2(g.dir.X, g.dir.Y)*4/math.Pi)) + 8) % 8
	frame := 0
	if g.moving {
		frame = 1 + g.tick/4%8
	}
	breath := float32(1.6 * math.Sin(float64(g.tick)/16))
	if i := g.catIndex(); i == 0 {
		d.DrawImageFrom(s.assets["walk"], float32(frame*224), float32(row*224), 224, 224, x-86, y-150-breath, 172, 172+breath)
	} else {
		if frame > 0 {
			frame = 1 + (frame-1)%4
		}
		d.DrawImageFrom(s.walkCycle(i), float32(frame*112), float32(row*112), 112, 112, x-98, y-147-breath, 196, 196+breath)
	}
	if g.wears(starCrown) {
		s.sprite(d, "crown", x, y-124-breath, 62)
	}
}
func (s *scene) friends(d *core.Drawing, g *game) {
	if g.Family > 0 && !g.StayingHome && g.child != (point{}) {
		x, y := project(g, g.child)
		scale := .49 + float32(g.growth())*.004
		d.Save().Translate(x, y).Scale(scale, scale)
		shadow(d, 0, 0, 60)
		if i := g.kitIndex(); i == 0 {
			d.DrawImageFrom(s.assets["walk"], 0, 0, 224, 224, -86, -150, 172, 172)
		} else {
			d.DrawImageFrom(s.walkCycle(i), 0, 0, 112, 112, -98, -147, 196, 196)
		}
		d.Restore()
	}
	for i, q := range errands {
		at := q.cat
		if g.friendID() == i && g.pal != (point{}) {
			at = g.pal
		}
		x, y := project(g, at)
		if x < -80 || x > 1380 || y < -20 || y > 980 {
			continue
		}
		shadow(d, x, y, 52)
		breath := float32(2 * math.Sin(float64(g.tick)/21+float64(i)))
		d.DrawImageFrom(s.assets["friends"], float32(i*224), 0, 224, 224, x-64, y-111-breath, 128, 128+breath)
		if !g.Helped[i] {
			v := y - 119 + breath
			disk(d, x, v+2, 18, core.RGBA(0x44291f, .26))
			disk(d, x, v, 18, paper)
			d.SetFillColor(paper).BeginPath().MoveTo(x-6, v+14).LineTo(x, v+24).LineTo(x+6, v+14).Fill()
			c := orange
			if g.Found[i] {
				c = core.RGB(0x198a67)
			}
			label(d, "!", x, v, 26, c)
		}
	}
}

func (s *scene) pickups(d *core.Drawing, g *game) {
	for i, stop := range outing {
		x, y := project(g, stop.point)
		if x >= -50 && x <= 1346 && y >= -50 && y <= 860 {
			disk(d, x, y, 31, dusk)
			s.illustration(d, [...]int{11, 10, 4}[i], x, y, 50)
		}
	}
	item := func(p point, name string, size float32) {
		x, y := project(g, p)
		if x < -40 || x > 1336 || y < -20 || y > 895 {
			return
		}
		shadow(d, x, y, size*.37)
		y -= 34 + float32(5*math.Sin(float64(g.tick)/19+p.X))
		halo(d, x, y, size*.92, size*.8, core.RGBA(0xfff3a6, .94))
		s.sprite(d, name, x, y, size)
		sparkle(d, x+size*.39, y-size*.24, 7, paper)
		sparkle(d, x-size*.4, y+size*.23, 4, paper)
	}
	for i, p := range fish {
		if !g.Fish[i] {
			item(p, "fish", 53)
		}
	}
	for i, q := range errands {
		if !g.Found[i] {
			item(q.lost, []string{"bell", "cone", "shell"}[i], 72)
		}
	}
}
