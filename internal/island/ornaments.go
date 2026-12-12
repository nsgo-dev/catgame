package island

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

var brass = core.RGB(0xb77636)
var oceanInk = core.RGB(0x133749)
var moon = core.RGB(0x9de9df)
var saddle = core.RGB(0x673b33)

func (s *scene) illustration(d *core.Drawing, n int, x, y, w float32) {
	const cell = 366
	d.DrawImageFrom(s.assets["relics"], float32(n%4*cell), float32(n/4*cell), cell, cell, x-w/2, y-w/2, w, w)
}

func bevel(d *core.Drawing, x, y, w, h, r float32, a, b core.Color) {
	ramp(d, y, h, a, b)
	d.BeginPath().RoundRect(x, y, w, h, r).Fill()
}

func rim(d *core.Drawing, x, y, w, h, r, stroke float32, c core.Color) {
	d.SetStrokeColor(c).SetLineWidth(stroke).BeginPath().RoundRect(x, y, w, h, r).Stroke()
}

func enamel(d *core.Drawing, x, y, w, h, r float32) {
	panel(d, x-1, y+4, w+2, h+1, r, core.RGBA(0x160e21, .44))
	bevel(d, x, y, w, h, r, ivory, brass)
	bevel(d, x+2, y+2, w-4, h-4, r-2, core.RGBA(0x24495b, .97), core.RGBA(0x201c34, .99))
	rim(d, x+5, y+5, w-10, h-10, r-5, 1, core.RGBA(0xffdf9f, .22))
}

func stitched(d *core.Drawing, x, y, w, h float32) {
	bevel(d, x, y, w, h, 15, core.RGB(0x814d39), core.RGB(0x442937))
	for f := float32(11); f < w-9; f += 9 {
		for _, v := range []float32{y + 4, y + h - 5} {
			panel(d, x+f, v, 5, 1.3, .65, core.RGBA(0xffcf84, .52))
		}
	}
}

func gem(d *core.Drawing, x, y, r float32, color core.Color) {
	d.Save().Translate(x, y).Rotate(math.Pi / 4)
	panel(d, -r, -r, r*2, r*2, 2, brass)
	panel(d, 1-r, 1-r, 2*r-2, 2*r-2, 2, gold)
	panel(d, 2-r, 2-r, 2*r-4, 2*r-4, 2, color)
	d.Restore()
}

func experienceBar(d *core.Drawing, g *game, x, y, w float32) {
	xp := g.experience() % 60
	if g.level() == 9 {
		xp = 60
	}
	panel(d, x, y, w, 7, 3.5, nightInk)
	part := w * float32(xp) / 60
	if part > 0 {
		bevel(d, x, y, part, 6, 3, ivory, honey)
		sparkle(d, x+part, y+3, 3+float32(math.Sin(float64(g.uiTick)*.07)), gold)
	}
}

func orbitLight(d *core.Drawing, x, y, r, t float32, c core.Color) {
	d.SetStrokeColor(c).SetLineWidth(2.2).BeginPath().Arc(x, y, r, t-.73, t, false).Stroke()
	px, py := x+r*float32(math.Cos(float64(t))), y+r*float32(math.Sin(float64(t)))
	halo(d, px, py, 12, 12, c)
	sparkle(d, px, py, 4, ivory)
}

func (s *scene) effects(d *core.Drawing, g *game) {
	if g.reward > 0 {
		u := float32(min(1, float64(135-g.reward)/20))
		y := float32(126) - u*22
		if g.reward < 20 {
			y -= float32(20-g.reward) * 2
		}
		text := fmt.Sprintf("经验 +%d", g.bonus) + g.prize
		w := float32(72 + 18*len([]rune(text)))
		enamel(d, 648-w/2, y, w, 43, 20)
		label(d, text, 648, y+22, 18, gold)
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			sparkle(d, 648+(w/2+13*u)*float32(math.Cos(a)), y+22+32*u*float32(math.Sin(a)), 6*(1-u)+2, ivory)
		}
	}
	if g.Feast > 0 {
		panel(d, 34, 185, 154, 31, 15, dusk)
		label(d, fmt.Sprintf("冲刺保护  %d 秒", (g.Feast+59)/60), 111, 201, 15, moon)
	}
	if g.fishing > 0 {
		enamel(d, 475, 515, 346, 92, 20)
		label(d, "指针落在绿色区域时按 E 收竿", 648, 544, 17, ivory)
		panel(d, 505, 569, 286, 13, 6, nightInk)
		panel(d, 505+286*.4, 569, 286*.32, 13, 6, core.RGB(0x48d7a1))
		gem(d, 505+286*float32(g.reel()), 575, 9, gold)
	} else if i := g.station(); i >= 0 {
		enamel(d, 550, 545, 196, 43, 21)
		label(d, "E  "+outing[i].verb+"  ·  "+[]string{"甜莓", "银鳞鱼", "莓香烤鱼"}[i], 648, 566, 17, ivory)
	}
	// Anchor effects at the projected feet rather than the center of the canvas.
	if !s.live {
		return
	}
	var left, total int
	var tint core.Color
	switch {
	case g.heal > healCooldown-48:
		left, total, tint = g.heal-healCooldown+48, 48, moon
	case g.dash > 0:
		left, total, tint = g.dash, 12, core.RGB(0x92e5ff)
	case g.jump.air && g.jump.flightTicks > 0 && g.jump.flightTicks < 17:
		left, total, tint = 17-g.jump.flightTicks, 17, gold
	case g.pulse > 117:
		left, total, tint = g.pulse-117, 33, core.RGB(0xefbdff)
	default:
		return
	}
	u := float32(1) - float32(left)/float32(total)
	x, y := s.feetX, s.feetY
	radius := float32(35 + u*102)
	d.SetStrokeColor(tint).SetLineWidth(3*(1-u)+.4).BeginPath().Ellipse(x, y, radius, radius*.24).Stroke()
	for i := range 12 {
		a := math.Pi*float64(i)/6 + float64(u)*.8
		h := u * float32(22+i%4*26)
		sparkle(d, x+float32(math.Cos(a))*radius, y+float32(math.Sin(a))*radius*.24-h, 6*(1-u)+1, tint)
	}
}

func (s *scene) clockDial(d *core.Drawing, g *game) {
	const x, y = 1188, 108
	minutes := (g.Clock*1440/18000 + 720) % 1440
	daylight := minutes >= 360 && minutes < 1080
	ring(d, x, y, 84, 3, brass)
	ring(d, x, y, 81, 2, gold)
	for i := range 24 {
		a := float64(i) * math.Pi / 12
		size := float32(1.15)
		if i%6 == 0 {
			size = 3
		}
		disk(d, x+80*float32(math.Cos(a)), y+80*float32(math.Sin(a)), size, gold)
	}
	w := g.islandWeather()
	enamel(d, x-89, y+62, 178, 32, 16)
	weatherIcon(d, w.kind, x-67, y+78, daylight)
	label(d, [...]string{"晴", "多云", "阵雨", "薄雾", "飘雪"}[w.kind], x-30, y+78, 16, moon)
	panel(d, x-3, y+69, 1, 18, 0, brass)
	label(d, fmt.Sprintf("%02d:%02d", minutes/60, minutes%60), x+41, y+78, 17, ivory)
}
