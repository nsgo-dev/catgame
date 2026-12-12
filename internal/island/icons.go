package island

import (
	"github.com/nsgo-dev/nsgo/core"
	"math"
	"strconv"
)

var (
	nightInk = core.RGB(0x252136)
	dusk     = core.RGBA(0x201f34, .88)
	gold     = core.RGB(0xffd67c)
	honey    = core.RGB(0xdf873d)
	ivory    = core.RGB(0xfff4d5)
	muted    = core.RGB(0x867165)
	jade     = core.RGB(0x24836e)
)

func ring(d *core.Drawing, x, y, r, width float32, c core.Color) {
	d.SetLineWidth(width).SetStrokeColor(c).BeginPath().Ellipse(x, y, r, r).Stroke()
}

func ramp(d *core.Drawing, y, h float32, a, b core.Color) {
	d.SetFillGradient(core.CanvasLinear(0, y, 0, y+h, core.GradientStop{Offset: 0, Color: a}, core.GradientStop{Offset: 1, Color: b}))
}

func paw(d *core.Drawing, x, y, scale float32, c core.Color) {
	d.Save().Translate(x, y).Scale(scale, scale)
	d.SetFillColor(c).BeginPath().MoveTo(0, -6).CubicTo(7, -6, 8, 0, 14, 6).CubicTo(21, 15, 12, 20, 5, 17).QuadTo(0, 15, -5, 17).CubicTo(-12, 20, -21, 15, -14, 6).CubicTo(-8, 0, -7, -6, 0, -6).Fill()
	for _, f := range []float32{-1, 1} {
		d.SetFillColor(c).BeginPath().Ellipse(6*f, -13, 5, 7).Fill()
		d.BeginPath().Ellipse(16*f, -5, 4.4, 6).Fill()
	}
	d.Restore()
}

func heart(d *core.Drawing, x, y, scale float32, c core.Color) {
	d.Save().Translate(x, y).Scale(scale, scale)
	d.SetFillColor(c).BeginPath().MoveTo(0, 17).CubicTo(-36, -6, -11, -26, 0, -12).CubicTo(11, -26, 36, -6, 0, 17).Fill().Restore()
}

func catIcon(d *core.Drawing, x, y, scale float32, coat, face core.Color) {
	d.Save().Translate(x, y).Scale(scale, scale)
	d.SetFillColor(coat).BeginPath().MoveTo(-16, -2).LineTo(-16, -16).QuadTo(-16, -19, -13, -17).LineTo(-6, -11).QuadTo(0, -13, 6, -11).LineTo(13, -17).QuadTo(16, -19, 16, -16).LineTo(16, -2).CubicTo(22, 22, -22, 22, -16, -2).Fill()
	for _, x := range []float32{-7, 7} {
		d.SetFillColor(face).BeginPath().Ellipse(x, 0, 1.8, 2.6).Fill()
	}
	d.SetStrokeColor(face).SetLineWidth(1.9).BeginPath().MoveTo(-5, 5).QuadTo(-2, 8, 0, 4).QuadTo(2, 8, 5, 5).Stroke()
	d.Restore()
}

// Draw each badge around its local origin so the same artwork scales to the panel tabs.
func glyph(d *core.Drawing, key string, x, y, scale float32) {
	d.Save().Translate(x, y).Scale(scale, scale).SetLineCap(core.CapRound).SetLineJoin(core.JoinRound)
	switch key {
	case "space":
		d.Rotate(.31)
		paw(d, 0, 2, 1, core.RGB(0xc0592b))
		paw(d, 0, 0, 1, paper)
		sparkle(d, -22, -12, 5, gold)
	case "shift":
		d.SetLineWidth(3).SetStrokeColor(ivory).BeginPath().MoveTo(-21, 0).LineTo(-12, 0).MoveTo(-17, -8).LineTo(-9, -8).MoveTo(-20, 8).LineTo(-14, 8).Stroke()
		d.SetFillColor(paper).BeginPath().MoveTo(-12, 15).QuadTo(-3, -18, 23, -18).QuadTo(22, -8, 8, -4).LineTo(18, -5).QuadTo(14, 3, 1, 5).LineTo(10, 5).QuadTo(5, 14, -12, 15).Fill()
		sparkle(d, 15, 12, 6, gold)
	case "e":
		d.SetFillColor(paper).BeginPath().RoundRect(-20, -16, 39, 30, 12).Fill()
		d.BeginPath().MoveTo(-10, 10).LineTo(-13, 21).LineTo(1, 12).Fill()
		catIcon(d, 0, -1, .61, core.RGB(0x8854ba), paper)
		sparkle(d, 18, -15, 6, gold)
	case "q":
		heart(d, 0, 3, 1.04, core.RGB(0x148d77))
		heart(d, 0, 1, 1.04, paper)
		panel(d, -2.5, -10, 5, 17, 2, core.RGB(0x22b888))
		panel(d, -8.5, -4, 17, 5, 2, core.RGB(0x22b888))
		sparkle(d, 17, -16, 5, gold)
	case "c":
		catIcon(d, 0, 1, 1, ivory, nightInk)
		sparkle(d, 15, 12, 5, gold)
	case "b":
		d.SetStrokeColor(gold).SetLineWidth(3).BeginPath().RoundRect(-6, -18, 12, 10, 4).Stroke()
		panel(d, -16, -13, 32, 30, 7, honey)
		panel(d, -16, -14, 32, 16, 6, ivory)
		panel(d, -10, 6, 20, 8, 3, gold)
		panel(d, -3, -3, 6, 9, 2, nightInk)
		disk(d, 0, 1, 1.5, gold)
	case "j":
		d.Rotate(.13)
		panel(d, -13, -14, 27, 31, 3, gold)
		panel(d, -14, -16, 25, 29, 3, ivory)
		d.SetLineWidth(2.6).SetStrokeColor(honey).BeginPath().MoveTo(-8, -7).LineTo(5, -7).MoveTo(-8, -1).LineTo(1, -1).Stroke()
		disk(d, 9, 10, 8, core.RGB(0xef7152))
		sparkle(d, 9, 10, 5, paper)
	case "m":
		d.SetFillColor(ivory).BeginPath().MoveTo(-18, -11).LineTo(-6, -16).LineTo(6, -11).LineTo(18, -16).LineTo(18, 12).LineTo(6, 17).LineTo(-6, 12).LineTo(-18, 17).Fill()
		d.SetFillColor(gold).BeginPath().MoveTo(-6, -16).LineTo(6, -11).LineTo(6, 17).LineTo(-6, 12).Fill()
		d.SetFillColor(core.RGB(0xe76640)).BeginPath().MoveTo(3, 7).CubicTo(-22, -18, 28, -18, 3, 7).Fill()
		disk(d, 3, -5, 3, paper)
	}
	d.Restore()
}

func medal(d *core.Drawing, x, y, r float32, a, b core.Color) {
	disk(d, x, y+4, r+2, core.RGBA(0x241a27, .42))
	disk(d, x, y, r+2, nightInk)
	disk(d, x, y, r, ivory)
	ramp(d, y-r, 2*r, a, b)
	d.BeginPath().Ellipse(x, y, r-3, r-3).Fill()
	ring(d, x, y, r-5, 1.3, core.RGBA(0xfff2ca, .4))
}

func cooldown(d *core.Drawing, x, y float32, left, total int) {
	if left <= 0 {
		return
	}
	disk(d, x, y, 30, core.RGBA(0x211d35, .79))
	d.SetStrokeColor(gold).SetLineWidth(4).BeginPath().Arc(x, y, 30, -math.Pi/2, -math.Pi/2+2*math.Pi*float32(left)/float32(total), false).Stroke()
	label(d, strconv.Itoa((left+59)/60), x, y, 24, paper)
}
