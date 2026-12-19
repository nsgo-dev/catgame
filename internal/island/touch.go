package island

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
)

var mobileBrowser bool

type touchLayout struct {
	left, top, right, bottom, scale float32
	x, y, r, backX, backY           float32
}

func phoneLayout(area core.Bounds) touchLayout {
	left, top := float32(area.Origin.X), float32(area.Origin.Y)
	w, h := float32(area.Size.Width), float32(area.Size.Height)
	bottom := top + h
	scale := min(1.15, max(.8, min(w/680, h/335)))
	return touchLayout{
		left: left, top: top, right: left + w, bottom: bottom, scale: scale,
		x: left + 82*scale, y: bottom - 79*scale, r: 55 * scale,
		backX: left + w - 32, backY: top + 32,
	}
}

func (g *game) touchField() bool {
	return !g.paused() && g.play == nil && g.motion.mode == 0
}

func (g *game) canSteer() bool {
	return !g.paused() && (g.play == nil || !g.play.editing && !g.play.cafe)
}

func (g *game) touchArena() bool {
	return g.play != nil && g.play.mode != yard && !g.play.cafe && !g.paused()
}

type heldTouch struct {
	key string
	at  core.Point
}

// Travel replaces the regular skill bar, including its hit targets.
func (l touchLayout) travelButtons(g *game, visit func(key, name string, x, y float32)) {
	x, y := l.backX-17, l.y+16
	switch g.motion.mode {
	case diving:
		visit("space", "下潜", x, y)
		visit("q", "上浮", x-70, y)
		visit("e", "观察", x-140, y)
	case gliding:
		visit("space", "收翼", x, y)
	case railway:
		if g.motion.stop > 0 {
			visit("e", "下车", x, y)
		}
	}
}

type touchInput struct {
	more    bool
	fingers map[int]heldTouch
	dx, dy  float64
}

func (t *touchInput) held(key string) bool {
	for _, f := range t.fingers {
		if f.key == key {
			return true
		}
	}
	return false
}

func (t *touchInput) steer(l touchLayout, p core.Point) {
	x, y := float64(p.X)-float64(l.x), float64(p.Y)-float64(l.y)
	d := math.Hypot(x, y)
	if d < 9 {
		t.dx, t.dy = 0, 0
		return
	}
	limit := max(d, float64(l.r)*.67)
	t.dx, t.dy = x/limit, y/limit
}

func (t *touchInput) handle(e core.TouchEvent, env *core.Env, g *game, live bool, press func(string)) {
	l := phoneLayout(screen.SafeRectForEnv(env))
	if t.fingers == nil {
		t.fingers = make(map[int]heldTouch)
	}
	for _, finger := range e.Touches {
		if !finger.Changed {
			continue
		}
		id, p := finger.ID, finger.PagePosition
		f, down := t.fingers[id]
		switch e.Phase {
		case core.TouchStart:
			if down {
				continue
			}
			if t.more {
				key := l.menuKey(g, p)
				*t = touchInput{}
				if key != "" {
					press(key)
				}
				return
			}
			key := ""
			if g.motion.mode != 0 {
				l.travelButtons(g, func(k, _ string, x, y float32) {
					if abs32(float32(p.X)-x) <= 34 && abs32(float32(p.Y)-y) <= 24 {
						key = k
					}
				})
			}
			if (g.paused() || g.motion.mode != 0) && math.Hypot(float64(p.X)-float64(l.backX), float64(p.Y)-float64(l.backY)) <= 25 {
				key = "escape"
			} else if key == "" && g.canSteer() && g.motion.mode != railway && math.Hypot(float64(p.X)-float64(l.x), float64(p.Y)-float64(l.y)) <= float64(l.r+6) {
				if t.held("stick") {
					continue
				}
				key = "stick"
				t.steer(l, p)
			} else if g.touchField() || g.touchArena() {
				key = l.action(g, p)
				if key == "more" {
					*t = touchInput{more: true}
					return
				}
			} else if pos, ok := viewport.ViewToGame(env.Window(), p); key == "" && ok {
				x, y := float32(pos.X), float32(pos.Y)
				if g.play != nil && g.play.editing && x > 52 && x < 845 && y > 128 && y < 622 {
					key = "place"
					g.editFloor(float64(x), float64(y), !live)
				} else {
					key = g.hudClick(x, y)
					if key == "" && g.previewing() && x > 410 && x < 886 {
						key = "spin"
					}
				}
			}
			if key == "" && g.canSteer() && !t.held("look") {
				key = "look"
			}
			switch key {
			case "":
				continue
			case "place", "stick", "spin", "look":
			default:
				press(key)
			}
			t.fingers[id] = heldTouch{key, p}
			if !g.canSteer() {
				t.dx, t.dy = 0, 0
			}
		case core.TouchMove:
			if !down {
				continue
			}
			dx, dy := p.X-f.at.X, p.Y-f.at.Y
			switch f.key {
			case "stick":
				if g.canSteer() {
					t.steer(l, p)
				}
			case "look":
				if g.canSteer() {
					g.turn(float64(dx), float64(dy))
				}
			case "spin":
				if g.previewing() {
					g.spin += float32(dx) * .014
				}
			case "place":
				if g.play != nil && g.play.editing {
					if pos, ok := viewport.ViewToGame(env.Window(), p); ok {
						g.editFloor(float64(pos.X), float64(pos.Y), !live)
					}
				}
			}
			f.at = p
			t.fingers[id] = f
		case core.TouchEnd, core.TouchCancel:
			if f.key == "stick" {
				t.dx, t.dy = 0, 0
			}
			delete(t.fingers, id)
		}
	}
}

func (t *touchInput) draw(d *core.Drawing, l touchLayout, s *scene, g *game) {
	if g.paused() {
		closeButton(d, l.backX, l.backY)
		return
	}
	if g.motion.mode != 0 {
		closeButton(d, l.backX, l.backY)
		l.travelButtons(g, func(_, name string, x, y float32) {
			enamel(d, x-32, y-22, 64, 44, 20)
			label(d, name, x, y, 15, ivory)
		})
		if g.motion.mode == railway {
			return
		}
	}
	if g.touchField() {
		if t.more {
			s.phoneMenu(d, l, g)
			return
		}
		s.phoneStatus(d, l, g)
	}
	if g.touchField() || g.touchArena() {
		t.drawSkills(d, l, s, g)
	}
	if !g.canSteer() {
		return
	}
	x, y, r := l.x, l.y, l.r
	disk(d, x, y, r, core.RGBA(0x132333, .55))
	ring(d, x, y, r, 2, core.RGBA(0xffefcb, .86))
	ring(d, x, y, r*.69, 1, core.RGBA(0xffefcb, .45))
	for i := range 4 {
		d.Save().Translate(x, y).Rotate(float32(i) * math.Pi / 2)
		d.SetStrokeColor(ivory).SetLineWidth(2.5).SetLineCap(core.CapRound).BeginPath().MoveTo(-5, -r*.8).LineTo(0, -r*.88).LineTo(5, -r*.8).Stroke().Restore()
	}
	x += float32(t.dx) * r * .67
	y += float32(t.dy) * r * .67
	medal(d, x, y, r*.46, jade, nightInk)
	ring(d, x, y, r*.46, 2, gold)
	paw(d, x, y, r*.013, ivory)
}
