package island

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

func (t prop) model() (name string, size, anchor float32) {
	name = t.kind
	size, anchor = 336, .82
	switch name {
	case "tree":
		name = []string{"tree0", "tree1", "tree2", "tree3", "tree4", "tree5", "tree6"}[t.style]
		if t.style == 0 {
			name = []string{"tree7", "tree14", "tree0", "tree7", "tree0"}[int(t.X*13+t.Y*7)%5]
		}
		size, anchor = 202+float32(int(t.X*35+t.Y*17)%74), .88
	case "stone":
		size, anchor = 82, .74
	case "sign":
		size, anchor = 102, .84
	case "fence":
		size, anchor = 113, .74
	case "tower":
		size, anchor = 380, .88
	case "mill":
		size, anchor = 352, .88
	case "tent", "boat":
		size, anchor = 279, .78
	}
	return name, size, anchor
}

func (s *scene) scenery(d *core.Drawing, g *game, t prop, x, y float32) {
	name, size, anchor := t.model()
	if y-size*anchor > 810 {
		return
	}
	d.Save()
	if y > centerY && y-centerY < size*anchor && math.Abs(float64(x-centerX)) < float64(size*.39+39) {
		d.SetAlpha(.34)
	}
	s.sprite(d, name, x, y+size*(.5-anchor), size)
	if t.kind == "mill" {
		d.Save().Translate(x-5, y-size*.53).Rotate(float32(g.tick) / 116)
		s.sprite(d, "sails", 0, 0, size*.73)
		d.Restore()
	}
	d.Restore()
}

func (s *scene) water(d *core.Drawing, g *game) {
	for _, yy := range bridges {
		x, y := project(g, point{river(yy), yy})
		if x < -180 || x > 1476 || y < -75 || y > 900 {
			continue
		}
		halo(d, x+6, y+49, 213, 66, core.RGBA(0x07505e, .62))
		s.sprite(d, "bridge", x, y-12, 340)
	}
	for j := -1; j <= 20; j++ {
		for i := -1; i <= 24; i++ {
			m, n := int(g.Pos.X)/19+i-11, int(g.Pos.Y)/15+j-10
			phase := float64(g.tick)/31 + float64(m*19+n*31)
			p := point{float64(m*19+n*n%17) + math.Sin(phase)*2, float64(n*15 + m*m%13)}
			if waterDistance(p) > -2 || bridge(p) {
				continue
			}
			x, y := project(g, p)
			w := float32(6 + 6*math.Cos(phase))
			d.SetFillColor(core.RGBA(0xe4fffe, .58)).BeginPath().Ellipse(x, y, w, 1.25).Fill()
			if w > 11.4 {
				sparkle(d, x, y, 4, paper)
			}
		}
	}
}
func (s *scene) light(d *core.Drawing, g *game) {
	t := float64(g.tick)
	night := float32(max(0, math.Sin(float64(g.Clock)*math.Pi/9000-math.Pi/2)))
	d.SetFillGradient(core.CanvasRadial(642, 391, 106, 642, 391, 842,
		core.GradientStop{Offset: 0, Color: core.RGBA(0xffec9c, .02)},
		core.GradientStop{Offset: .68, Color: core.RGBA(0xffef95, .04)},
		core.GradientStop{Offset: 1, Color: core.RGBA(0x10373a, .27)})).FillRect(0, 0, 1296, 810)
	if night > 0 {
		d.SetFillGradient(core.CanvasRadial(centerX, centerY-60, 12, centerX, centerY-60, 236,
			core.GradientStop{Offset: 0, Color: core.RGBA(0x44264e, .05*night)},
			core.GradientStop{Offset: 1, Color: core.RGBA(0x101e54, .61*night)})).FillRect(0, 0, 1296, 810)
	}
	for i := range 31 {
		phase := float64(i) + t/63
		x := float32(math.Mod(float64(i*371)+24*math.Cos(phase)-g.Pos.X*3+6480, 1296))
		y := float32(math.Mod(float64(i*197)+15*math.Sin(phase)-g.Pos.Y*3+4860, 810))
		a := float32(.48 + .39*math.Sin(phase*2))
		if night > .24 {
			halo(d, x, y, 16, 16, core.RGBA(0xffed6e, a))
		}
		disk(d, x, y, 1+2*a, core.RGBA(0xfffbd1, a))
	}
	if !g.Lit {
		return
	}
	x, y := project(g, beacon)
	y -= 232
	if y < -160 || y > 970 || x < -640 || x > 1936 {
		return
	}
	d.Save().Translate(x, y).Scale(1, .39).Rotate(float32(t) / 91)
	d.SetFillGradient(core.CanvasLinear(0, 0, 640, 0,
		core.GradientStop{Offset: 0, Color: core.RGBA(0xffed97, .69)},
		core.GradientStop{Offset: 1, Color: core.RGBA(0xffed97, 0)})).
		BeginPath().MoveTo(0, -27).LineTo(640, -189).LineTo(640, 189).LineTo(0, 27).Fill().Restore()
	halo(d, x, y, 125, 106, core.RGBA(0xffb328, .96))
	halo(d, x, y, 68, 59, core.RGBA(0xffffd3, 1))
	for j := range 18 {
		phase := t/37 + float64(j)*1.7
		sparkle(d, x+172*float32(math.Cos(phase)), y+253-float32((g.tick+j*29)%348), 5, core.RGB(0xffea86))
	}
}
