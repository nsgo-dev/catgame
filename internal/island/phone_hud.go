package island

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

// Button captions use a leading key or a trailing shortcut on desktop.
func touchButtonText(text string) string {
	first, rest, ok := strings.Cut(text, " ")
	if ok && (first == "Esc" || len(first) == 1 && (first[0] >= 'A' && first[0] <= 'Z' || first[0] >= '1' && first[0] <= '9')) {
		return strings.TrimSpace(rest)
	}
	for _, suffix := range []string{" Enter", " H", " F", " R"} {
		if strings.HasSuffix(text, suffix) {
			return strings.TrimSpace(strings.TrimSuffix(text, suffix))
		}
	}
	return text
}

func (s *scene) controlText(desktop, phone string) string {
	if s.touch {
		return phone
	}
	return desktop
}

// Simulation messages are shared with the desktop game. Translate input instructions only at display time.
var touchHints = strings.NewReplacer(
	"按住 R", "长按潜行", "按 R", "点按潜行", "按 T", "打开动作", "按 P", "点按玩球",
	"按 Q", "点按", "按 G", "点按互动", "按 E 互动", "点按互动", "按 E", "点按互动", "Esc 返回", "点按关闭返回",
)

func (s *scene) inputHint(text string) string {
	if !s.touch {
		return text
	}
	return touchHints.Replace(text)
}

// Positions are relative to the safe area, in points. Drawing and touch events share the same centers.
func (l touchLayout) center() (float32, float32) {
	return (l.left + l.right) / 2, (l.top + l.bottom) / 2
}

func (l touchLayout) skill(i int) (x, y, r float32) {
	p := [...][3]float32{{55, 59, 37}, {134, 48, 28}, {84, 139, 29}, {157, 121, 25}}[i]
	return l.right - p[0]*l.scale, l.bottom - p[1]*l.scale, p[2] * l.scale
}

func (g *game) phonePrompt() (string, string) {
	if g.touchArena() {
		if g.play.mode == chase {
			if g.play.quiet {
				return "r", "起身"
			}
			return "r", "潜行"
		}
		return "", ""
	}
	if g.stalking {
		return "r", "松开扑击"
	}
	if g.jump.air {
		return "x", "滑翔"
	}
	if _, text := g.nearby(); text != "" && g.soaring == 0 {
		return "g", strings.Split(text, "   ")[0]
	}
	if g.Pos.distance(critters[0].at) < 102 {
		return "r", "长按潜行"
	}
	return "", ""
}

func (l touchLayout) action(g *game, p core.Point) string {
	x, y := float32(p.X), float32(p.Y)
	for i, a := range skills {
		if g.touchArena() && g.play.mode >= excursion && i == 3 {
			continue
		}
		cx, cy, r := l.skill(i)
		hit := max(23, r+6)
		if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= hit*hit {
			return a.key
		}
	}
	cx, _ := l.center()
	if abs32(x-cx) <= 74*l.scale && abs32(y-l.bottom+41*l.scale) <= 24 {
		key, _ := g.phonePrompt()
		return key
	}
	if g.touchArena() {
		if abs32(x-l.backX) <= 26 && abs32(y-l.backY) <= 26 {
			return "escape"
		}
		return ""
	}
	dx, dy := (x-l.left)/l.scale, (y-l.top)/l.scale
	right := (l.right - x) / l.scale
	switch {
	case dx <= 193 && dy <= 70:
		return "c"
	case dx <= 193 && dy <= 114:
		return "j"
	case right <= 106 && dy <= 112:
		return "m"
	case dy <= 65 && right <= 164:
		return "b"
	case dy <= 65 && right <= 222:
		return "more"
	case dx <= 193 && dy <= 158 && g.IslandEvent != 0:
		return "n"
	}
	return ""
}

func (s *scene) phoneStatus(d *core.Drawing, l touchLayout, g *game) {
	u := l.scale
	d.Save().Translate(l.left, l.top).Scale(u, u)
	enamel(d, 16, 13, 175, 55, 23)
	s.portrait(d, g.catIndex(), 40, 40, 28)
	ring(d, 40, 40, 28, 2, brass)
	leftText(d, fmt.Sprintf("Lv.%d", g.level()), 74, 29, 14, paper)
	s.sprite(d, "fish", 131, 28, 22)
	leftText(d, fmt.Sprintf("%d/15", count(g.Fish[:])), 146, 29, 13, gold)
	d.Save().Translate(74, 42).Scale(.76, .76)
	healthBar(d, 0, 0, 138, g.hp(), g.maxHP())
	d.Restore()
	dest, task := g.guide()
	panel(d, 14, 76, 176, 33, 16, dusk)
	sparkle(d, 31, 92, 8, gold)
	leftText(d, task, 45, 92, min(14, 93/float32(max(1, len([]rune(task))))), paper)
	label(d, fmt.Sprintf("%.0f m", dest.distance(g.Pos)/unit), 161, 92, 13, gold)
	if g.IslandEvent != 0 {
		panel(d, 14, 116, 163, 30, 15, dusk)
		label(d, "奇遇 · "+incidents[g.IslandEvent-1].name, 95, 131, 13, gold)
	}
	d.Restore()
	d.Save().Translate(l.right, l.top).Scale(u, u)
	d.Save().Translate(-56, 56).Scale(.49, .49).Translate(-1188, -108)
	s.mini(d, g)
	d.Restore()
	medal(d, -135, 37, 22, oceanInk, nightInk)
	glyph(d, "b", -135, 37, .7)
	medal(d, -193, 37, 22, oceanInk, nightInk)
	for i := range 3 {
		disk(d, -201+float32(i)*8, 37, 2.5, ivory)
	}
	d.Restore()
	cx, _ := l.center()
	msg := s.inputHint(g.message)
	switch {
	case s.saveFailed:
		msg = "存档不可用"
	case g.mouse.remaining > 0:
		msg = fmt.Sprintf("扑倒发条鼠 · %ds", (g.mouse.remaining+59)/60)
	case g.lesson > 0:
		msg = s.inputHint(lessonTips[g.lesson-1])
	case g.toast <= 0:
		return
	}
	w := min(290*u, l.right-l.left-306*u)
	panel(d, cx-w/2, l.bottom-108*u, w, 32*u, 16*u, dusk)
	label(d, msg, cx, l.bottom-92*u, min(14*u, (w-16)/float32(max(1, len([]rune(msg))))), paper)
}

func (t *touchInput) drawSkills(d *core.Drawing, l touchLayout, s *scene, g *game) {
	if g.touchArena() {
		closeButton(d, l.backX, l.backY)
	}
	for i, a := range skills {
		x, y, r := l.skill(i)
		name := g.skillTitle(i)
		if g.touchArena() && g.play.mode >= excursion {
			if i == 3 {
				continue
			}
			if i == 2 {
				name = "互动"
				if g.play.mode == springs {
					if id := g.play.closestStop(); id >= 0 {
						name = district[id].verb
					}
				} else if g.play.page == fireworks {
					name = "点燃"
				} else if g.play.page == sail {
					name = "呼唤"
				}
			}
		} else if i == 2 && g.touchArena() {
			name = [...]string{"回正", "扑击", "猫拳", "呼唤"}[g.play.mode]
			if g.play.mode == crab && g.play.stage == 3 {
				name = "连击"
			}
		}
		d.Save().Translate(x, y)
		if t.held(a.key) {
			halo(d, 0, 0, r*1.5, r*1.5, a.light)
			d.Scale(.93, .93)
		}
		medal(d, 0, 0, r, a.dark, nightInk)
		s.illustration(d, i, 0, -1, r*1.65)
		d.Save().Scale(r/36, r/36)
		switch i {
		case 1:
			cooldown(d, 0, 0, g.cool, g.dashDelay())
		case 2:
			if g.touchArena() {
				cooldown(d, 0, 0, g.play.reload, 37)
			}
		case 3:
			cooldown(d, 0, 0, g.heal, healCooldown)
		}
		d.Restore()
		w := max(40, float32(len([]rune(name)))*13+12)
		panel(d, -w/2, r-10, w, 18, 9, dusk)
		label(d, name, 0, r-1, 12, ivory)
		d.Restore()
	}
	if key, name := g.phonePrompt(); key != "" {
		cx, _ := l.center()
		y := l.bottom - 41*l.scale
		enamel(d, cx-68*l.scale, y-21, 136*l.scale, 42, 21)
		label(d, name, cx, y, min(15, 110*l.scale/float32(len([]rune(name)))), gold)
		if g.stalking {
			panel(d, cx-45, y+11, 90*float32(g.chargeTicks)/60, 3, 1, jade)
		}
	}
}

type phoneItem struct{ key, name, icon string }

var phoneItems = [...]phoneItem{
	{"c", "角色", ""}, {"b", "背包", ""}, {"j", "任务", ""}, {"m", "地图", ""},
	{"f", "活动", "catCrab"}, {"h", "小院", "catCushion"}, {"l", "手账", "bell"}, {"i", "成长", "fish"},
	{"t", "动作", ""}, {"y", "小镇", "cottage"}, {"k", "咖啡馆", "catCherry"}, {"p", "玩球", "catClockmouse"},
}

func (g *game) menuItems() [len(phoneItems)]phoneItem {
	items := phoneItems
	if g.friendID() < 0 {
		items[len(items)-1] = phoneItem{"n", "奇遇", "catStarfish"}
	}
	return items
}

func (l touchLayout) menuPoint(i int) (float32, float32) {
	cx, cy := l.center()
	return cx + (float32(i%4)-1.5)*83*l.scale, cy + (float32(i/4)-1)*76*l.scale
}

func (l touchLayout) menuKey(g *game, p core.Point) string {
	for i, item := range g.menuItems() {
		x, y := l.menuPoint(i)
		if abs32(x-float32(p.X)) < 40*l.scale && abs32(y-float32(p.Y)) < 37*l.scale {
			return item.key
		}
	}
	return ""
}

func (s *scene) phoneMenu(d *core.Drawing, l touchLayout, g *game) {
	cx, cy := l.center()
	u := l.scale
	panel(d, l.left, l.top, l.right-l.left, l.bottom-l.top, 0, mapShade)
	enamel(d, cx-177*u, cy-124*u, 354*u, 248*u, 24*u)
	closeButton(d, l.backX, l.backY)
	for i, item := range g.menuItems() {
		x, y := l.menuPoint(i)
		medal(d, x, y-9*u, 22*u, oceanInk, nightInk)
		if i < 4 {
			glyph(d, item.key, x, y-9*u, .65*u)
		} else if item.key == "t" {
			paw(d, x, y-9*u, .68*u, gold)
		} else {
			s.sprite(d, item.icon, x, y-9*u, 37*u)
		}
		label(d, item.name, x, y+23*u, 14*u, ivory)
	}
}

func (s *scene) rotatePhone(d *core.Drawing, size core.Size, g *game) {
	w, h := float32(size.Width), float32(size.Height)
	d.SetFillColor(core.RGBA(0x0c243b, .77)).FillRect(0, 0, w, h)
	scale := min(1.25, w/320, h/300)
	d.Save().Translate(w/2, h/2).Scale(scale, scale)
	enamel(d, -70, -81, 140, 84, 19)
	s.portrait(d, g.catIndex(), 0, -39, 32)
	panel(d, 58, -53, 3, 28, 1.5, brass)
	sparkle(d, -87, -72, 9, gold)
	sparkle(d, 86, -6, 7, moon)
	d.SetStrokeColor(gold).SetLineWidth(4).SetLineCap(core.CapRound).BeginPath().MoveTo(12, -109).QuadTo(79, -113, 90, -54).Stroke()
	d.BeginPath().MoveTo(76, -64).LineTo(90, -51).LineTo(101, -68).Stroke()
	label(d, "请横屏游玩", 0, 43, 25, ivory)
	label(d, "无法旋转时，请关闭竖屏锁定", 0, 78, 14, moon)
	d.Restore()
}
