package island

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo/core"
)

var (
	paper  = core.RGB(0xfffaf0)
	cocoa  = core.RGB(0x3d332d)
	orange = core.RGB(0xf4652b)
	dim    = core.RGBA(0x172e2e, .78)
)

func panel(d *core.Drawing, x, y, w, h, r float32, c core.Color) {
	d.SetFillColor(c).BeginPath().RoundRect(x, y, w, h, r).Fill()
}
func disk(d *core.Drawing, x, y, r float32, c core.Color) {
	d.SetFillColor(c).BeginPath().Ellipse(x, y, r, r).Fill()
}
func label(d *core.Drawing, s string, x, y, size float32, c core.Color) {
	d.SetFillColor(c).SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).FillText(s, x, y, core.Font{Size: core.Points(size), Weight: core.FontWeightBold, Language: "zh-CN"})
}
func (s *scene) markers(d *core.Drawing, size core.Size, g *game) {
	if g.handbook || g.motion.mode != 0 {
		return
	}
	if g.play != nil {
		return
	}
	u := g.camera(float32(size.Width) / float32(size.Height))
	p := viewport.Layout(size)
	feet := g.heroAt()
	feet.Y += float32(g.jump.height)
	projected := u.VP.MulVec4(four(feet, 1))
	s.feetX = 648 + projected.X/projected.W*float32(size.Width)/(2*p.ScaleX)
	s.feetY = 405 - projected.Y/projected.W*float32(size.Height)/(2*p.ScaleY)
	for i, q := range errands {
		if g.Helped[i] || g.Pos.distance(q.cat) > 165 {
			continue
		}
		clip := u.VP.MulVec4(four(location(q.cat).Add(v(0, 1.51, 0)), 1))
		if clip.W <= .7 {
			continue
		}
		x := 648 + clip.X/clip.W*float32(size.Width)/(2*p.ScaleX)
		y := 405 - clip.Y/clip.W*float32(size.Height)/(2*p.ScaleY) + float32(3*math.Sin(float64(g.tick)*.07))
		if x < 20 || x > 1276 || y < 24 || y > 750 {
			continue
		}
		c := orange
		if g.Found[i] {
			c = core.RGB(0x198a67)
		}
		disk(d, x, y+2, 17, dim)
		disk(d, x, y, 17, paper)
		label(d, "!", x, y, 24, c)
	}
}

func (s *scene) draw(d *core.Drawing, g *game, touch bool) {
	s.touch = touch
	if g.handbook {
		s.handbookView(d, g)
		return
	}
	if g.motion.mode != 0 {
		s.travelHUD(d, g)
		return
	}
	if g.book {
		s.journalLife(d, g)
		return
	}
	if g.wheel {
		s.actionWheel(d, g)
		return
	}
	if g.board {
		s.gameBoard(d, g)
		return
	}
	if g.play != nil {
		s.arenaHUD(d, g)
		return
	}
	if g.atlas {
		s.mapView(d, g)
		return
	}
	if g.paused() {
		s.menuView(d, g)
		return
	}
	if g.hurt > 0 {
		ramp(d, 0, 150, core.RGBA(0xff3c40, .014*float32(g.hurt)), core.RGBA(0xff3c40, 0))
		d.FillRect(0, 0, 1296, 150)
	}
	s.effects(d, g)
	if !touch {
		s.fieldHUD(d, g)
		s.actions(d, g)
		s.panelButtons(d, g)
	}
}

func (s *scene) fieldHUD(d *core.Drawing, g *game) {
	s.vitals(d, g)
	s.mini(d, g)
	s.tracker(d, g)
	s.invitation(d, g)
	s.lifeHUD(d, g)
	if m := g.mouse; m.remaining > 0 && !s.saveFailed {
		enamel(d, 450, 31, 396, 58, 22)
		s.sprite(d, "catClockmouse", 487, 60, 59)
		leftText(d, "冲刺或跳起扑鼠", 524, 60, 18, ivory)
		label(d, fmt.Sprintf("%ds", (m.remaining+59)/60), 695, 60, 18, gold)
		dir := direction(g.Pos, m.at)
		d.Save().Translate(791, 60).Rotate(float32(math.Atan2(dir.X, -dir.Y) - g.yaw))
		d.SetFillColor(gold).BeginPath().MoveTo(0, -17).LineTo(12, 12).LineTo(0, 6).LineTo(-12, 12).ClosePath().Fill()
		d.Restore()
	}
	if s.saveFailed {
		panel(d, 510, 26, 276, 46, 23, dim)
		label(d, "存档不可用 · 进度未保存", 648, 49, 19, paper)
	}
	if g.toast > 0 {
		w := float32(54 + 21*len([]rune(g.message)))
		panel(d, 648-w/2, 613, w, 47, 24, dusk)
		label(d, g.message, 648, 637, 20, paper)
	}
}

func leftText(d *core.Drawing, s string, x, y, size float32, c core.Color) {
	d.SetFillColor(c).SetTextAlign(core.TextAlignLeft).SetTextBaseline(core.BaselineMiddle).FillText(s, x, y, core.Font{Size: core.Points(size), Weight: core.FontWeightBold, Language: "zh-CN"})
}

func (s *scene) portrait(d *core.Drawing, i int, x, y, r float32) {
	medal(d, x, y, r, core.RGB(0xffdd88), core.RGB(0xff954e))
	d.Save().BeginPath().Ellipse(x, y, r-4, r-4).Clip()
	if i == 0 {
		d.DrawImageFrom(s.assets["walk"], 14, 13, 196, 196, x-r*1.24, y-r*1.08, r*2.48, r*2.48)
	} else {
		s.face(d, i, x, y, r*2.32)
	}
	d.Restore()
}

func healthBar(d *core.Drawing, x, y, w float32, hp, capacity int) {
	panel(d, x-2, y-2, w+4, 25, 12, nightInk)
	panel(d, x, y, w, 21, 10, core.RGB(0x5a3442))
	if hp > 0 {
		fill := w * float32(hp) / float32(capacity)
		ramp(d, y, 21, core.RGB(0xff8882), core.RGB(0xe33449))
		d.BeginPath().RoundRect(x, y, fill, 21, min(10, fill/2)).Fill()
		for i := 1; i < 10; i++ {
			d.SetFillColor(core.RGBA(0x6f2132, .28)).FillRect(x+w*float32(i)/10, y+1, 1.5, 19)
		}
	}
	heart(d, x+15, y+11, .37, paper)
	value := fmt.Sprintf("%d / %d", hp, capacity)
	label(d, value, x+w/2, y+12, 15, core.RGB(0xa02d42))
	label(d, value, x+w/2, y+11, 15, paper)
}

func (s *scene) vitals(d *core.Drawing, g *game) {
	enamel(d, 52, 35, 297, 98, 23)
	i := g.catIndex()
	s.portrait(d, i, 77, 81, 49)
	ring(d, 77, 81, 50, 2, brass)
	for _, x := range []float32{28, 126} {
		gem(d, x, 80, 5, jade)
	}
	stitched(d, 48, 116, 58, 28)
	label(d, fmt.Sprintf("Lv.%d", g.level()), 77, 130, 15, ivory)
	leftText(d, cats[i].Name, 139, 60, min(22, 106/float32(len([]rune(cats[i].Name)))), paper)
	s.sprite(d, "fish", 261, 60, 27)
	leftText(d, fmt.Sprintf("%d / 15", count(g.Fish[:])), 278, 60, 15, gold)
	healthBar(d, 138, 80, 191, g.hp(), g.maxHP())
	experienceBar(d, g, 138, 111, 191)
	panel(d, 33, 151, 154, 31, 15, dusk)
	paw(d, 54, 166, .4, gold)
	leftText(d, sites[region(g.Pos)].name, 74, 166, 16, ivory)
}

var errandArt = [...]string{"bell", "cone", "shell"}

func (s *scene) tracker(d *core.Drawing, g *game) {
	const x = 1014
	height := float32(276)
	if g.folded {
		height = 51
	}
	enamel(d, x, 217, 256, height, 19)
	sparkle(d, x+24, 242, 11, gold)
	leftText(d, "星火之旅", x+44, 242, 19, gold)
	label(d, fmt.Sprintf("%d / 3", count(g.Helped[:])), x+180, 242, 16, ivory)
	sign := float32(1)
	if g.folded {
		sign = -1
	}
	d.SetStrokeColor(gold).SetLineWidth(2.5).BeginPath().MoveTo(x+215, 242+sign*3).LineTo(x+222, 242-sign*3).LineTo(x+229, 242+sign*3).Stroke()
	if g.folded {
		return
	}
	dest, hint := g.guide()
	if count(g.Helped[:]) == 3 && g.Tracked != picnicQuest {
		s.sprite(d, "tower", x+126, 324, 112)
		label(d, hint, x+128, 396, 17, ivory)
	} else {
		for i, q := range errands {
			y := float32(292 + i*49)
			p, text := g.objective(i)
			active := !g.Helped[i] && p == dest
			fg := paper
			if active {
				bevel(d, x+10, y-22, 236, 44, 10, core.RGB(0x765331), core.RGB(0x503d35))
				gem(d, x+11, y, 6, gold)
				fg = gold
			}
			if g.Helped[i] {
				text = q.name + "的" + q.item
				fg = core.RGB(0xc1bfbd)
			}
			disk(d, x+36, y, 16, ivory)
			s.sprite(d, errandArt[i], x+36, y, 30)
			leftText(d, text, x+61, y, 16, fg)
			if g.Helped[i] {
				checkmark(d, x+218, y)
			} else {
				label(d, fmt.Sprintf("%.0f m", p.distance(g.Pos)/unit), x+216, y, 14, fg)
			}
		}
	}
	panel(d, x+18, 419, 220, 1, 0, core.RGBA(0xffdb96, .4))
	fg := moon
	if g.Tracked == picnicQuest {
		fg = gold
	}
	s.illustration(d, 11, x+35, 454, 35)
	leftText(d, "支线 · 森林野餐", x+63, 442, 15, fg)
	p, task := g.picnicGoal()
	leftText(d, task, x+63, 464, 14, ivory)
	if g.Cooked && g.Tracked != picnicQuest {
		checkmark(d, x+218, 453)
	} else {
		label(d, fmt.Sprintf("%.0f m", p.distance(g.Pos)/unit), x+216, 465, 14, fg)
	}
}

func checkmark(d *core.Drawing, x, y float32) {
	disk(d, x, y, 11, jade)
	d.SetLineWidth(2.5).SetStrokeColor(paper).BeginPath().MoveTo(x-5, y).LineTo(x-1, y+4).LineTo(x+6, y-4).Stroke()
}

var skills = [...]struct {
	key, name, shortcut string
	light, dark         core.Color
}{
	{"space", "跳跃", "空格", core.RGB(0xffc457), core.RGB(0xef6326)},
	{"shift", "冲刺", "Shift", core.RGB(0x58e0fb), core.RGB(0x2f66d8)},
	{"e", "喵叫", "E", core.RGB(0xd9a3ff), core.RGB(0x8244c9)},
	{"q", "治愈", "Q", core.RGB(0x65ebbb), core.RGB(0x049886)},
}
var tabs = [...]struct{ key, name string }{
	{"c", "角色"}, {"b", "背包"}, {"j", "任务"}, {"m", "地图"},
}

func (g *game) skillTitle(i int) string {
	a := skills[i]
	name := a.name
	if a.key == "e" {
		if i := g.station(); i >= 0 {
			name = outing[i].verb
		}
		if g.fishing > 0 {
			name = "收竿"
		}
		for _, q := range errands {
			if q.cat.distance(g.Pos) <= 35 {
				name = "交谈"
			}
		}
		if beacon.distance(g.Pos) < 36 {
			name = "点灯"
		}
	}
	return name
}

func (s *scene) actions(d *core.Drawing, g *game) {
	enamel(d, 458, 709, 380, 84, 32)
	stitched(d, 468, 749, 360, 40)
	for _, x := range []float32{457, 839} {
		gem(d, x, 751, 8, jade)
	}
	for i, a := range skills {
		x := float32(516 + i*88)
		name := g.skillTitle(i)
		y := float32(729)
		active := a.key == "space" && g.jump.air || a.key == "shift" && g.dash > 0 || a.key == "e" && g.pulse > 120 || a.key == "q" && g.heal > healCooldown-24
		if active || g.hover == a.key {
			y -= 5
			halo(d, x, y, 66, 66, a.light)
		}
		if g.hover == a.key && g.toast == 0 {
			hint := [...]string{"轻点小跳，长按高跳", fmt.Sprintf("向前冲刺 · 冷却 %.1f 秒", float64(g.dashDelay())/60), "喵叫引路，靠近时交互", fmt.Sprintf("恢复 %d 生命 · 冷却 12 秒", g.healPower())}[i]
			if a.key == "e" && g.level() >= 2 {
				hint = "引路并拾取 3 米内金鱼干"
			}
			panel(d, x-124, 620, 248, 41, 18, dusk)
			label(d, hint, x, 640, 17, paper)
		}
		medal(d, x, y, 36, a.dark, nightInk)
		ring(d, x, y, 37, 2, brass)
		s.illustration(d, i, x, y, 57)
		orbitLight(d, x, y, 33, float32(g.uiTick)*.027+float32(i)*1.57, a.light)
		if a.key == "shift" {
			cooldown(d, x, y, g.cool, g.dashDelay())
		}
		if a.key == "q" {
			cooldown(d, x, y, g.heal, healCooldown)
		}
		bevel(d, x+7, y-42, 39, 20, 7, ivory, gold)
		label(d, a.shortcut, x+26.5, y-32, 13, nightInk)
		label(d, name, x, 774, 15, ivory)
	}
}

func (s *scene) panelButtons(d *core.Drawing, g *game) {
	active := [...]bool{g.previewing(), g.bag && !g.journal, g.journal, g.atlas}
	for i, t := range tabs {
		x := float32(1044 + 64*i)
		if active[i] {
			ring(d, x, 738, 29, 3, gold)
			gem(d, x, 705, 5, gold)
		} else if g.hover == t.key {
			ring(d, x, 738, 29, 3, gold)
			disk(d, x, 690, 14, dusk)
			label(d, []string{"C", "B", "J", "M"}[i], x, 690, 16, gold)
		}
		medal(d, x, 738, 25, oceanInk, nightInk)
		glyph(d, t.key, x, 738, .78)
		panel(d, x-23, 763, 46, 23, 10, dusk)
		label(d, t.name, x, 774, 14, paper)
	}
}
func (s *scene) mini(d *core.Drawing, g *game) {
	const x, y = 1188, 108
	disk(d, x, y+4, 83, core.RGBA(0x573933, .3))
	disk(d, x, y, 84, nightInk)
	d.Save().BeginPath().Ellipse(x, y, 76, 76).Clip()
	d.SetFillColor(core.RGB(0x68c6d2)).FillRect(x-76, y-76, 152, 152)
	d.DrawImageIn(core.ImageSource{Pixels: s.chart}, x-float32(g.Pos.X)/3, y-float32(g.Pos.Y)/3, width/3, height/3)
	for _, p := range layout.props {
		if p.kind == "tree" || p.kind == "stone" || p.kind == "sign" || p.kind == "fence" || p.distance(g.Pos) > 255 {
			continue
		}
		px, py := x+float32(p.X-g.Pos.X)/3, y+float32(p.Y-g.Pos.Y)/3
		s.sprite(d, p.kind, px, py-6, 34)
		if p.kind == "mill" {
			s.sprite(d, "sails", px, py-10, 25)
		}
	}
	for i, stop := range outing {
		if stop.distance(g.Pos) < 245 {
			s.illustration(d, [...]int{11, 10, 4}[i], x+float32(stop.X-g.Pos.X)/3, y+float32(stop.Y-g.Pos.Y)/3, 18)
		}
	}
	mark := func(p point, c core.Color) {
		px, py := x+float32(p.X-g.Pos.X)/3, y+float32(p.Y-g.Pos.Y)/3
		disk(d, px, py, 5, cocoa)
		disk(d, px, py, 3, c)
	}
	for i, q := range errands {
		if !g.Helped[i] {
			mark(q.cat, orange)
		}
		if !g.Found[i] {
			mark(q.lost, paper)
		}
	}
	for i, f := range fish {
		if !g.Fish[i] {
			mark(f, core.RGB(0xffdf39))
		}
	}
	dest, _ := g.guide()
	dist := dest.distance(g.Pos)
	if dist > 35 {
		scale := min(1.0/3, 65/dist)
		dx, dy := float32((dest.X-g.Pos.X)*scale), float32((dest.Y-g.Pos.Y)*scale)
		d.Save().Translate(x+dx, y+dy).Rotate(math.Pi / 4)
		panel(d, -7, -7, 14, 14, 2, nightInk)
		panel(d, -5, -5, 10, 10, 2, gold)
		d.Restore()
	}
	d.Save().Translate(x, y).Rotate(float32(g.yaw))
	for i, c := range []core.Color{paper, orange} {
		r := float32(12 - 3*i)
		d.SetFillColor(c).BeginPath().MoveTo(0, -1.42*r).LineTo(r, r).LineTo(0, .56*r).LineTo(-r, r).ClosePath().Fill()
	}
	d.Restore()
	d.Restore()
	s.clockDial(d, g)
	disk(d, x, y-75, 14, cocoa)
	label(d, "N", x, y-75, 15, paper)
}

var mapShade = core.RGBA(0x17272c, .59)

func (s *scene) mapView(d *core.Drawing, g *game) {
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	bevel(d, 84, 61, 1128, 688, 32, paper, core.RGB(0xf6e4c2))
	rim(d, 89, 66, 1118, 678, 28, 3, brass)
	rim(d, 123, 163, 726, 546, 24, 3, honey)
	closeButton(d, 1167, 105)
	glyph(d, "m", 147, 114, .98)
	label(d, "岛屿地图", 244, 117, 29, cocoa)
	label(d, fmt.Sprintf("足迹 %d / 7    ·    星火 %d / 3    ·    金鱼干 %d / 15", count(g.Visited[:]), count(g.Helped[:]), count(g.Fish[:])), 600, 120, 20, cocoa)
	d.Save().BeginPath().RoundRect(126, 166, 720, 540, 22).Clip()
	d.DrawImageIn(core.ImageSource{Pixels: s.chart}, 126, 166, 720, 540)
	d.Restore()
	xy := func(p point) (float32, float32) { return 126 + float32(p.X)*.375, 166 + float32(p.Y)*.375 }
	for _, site := range sites {
		x, y := xy(site.point)
		s.sprite(d, site.building, x-17, y-26, 49)
		if site.building == "mill" {
			d.Save().Translate(x-17, y-33).Rotate(.39)
			s.sprite(d, "sails", 0, 0, 36)
			d.Restore()
		}
	}
	for i, f := range fish {
		if !g.Fish[i] {
			x, y := xy(f)
			s.sprite(d, "fish", x, y, 24)
		}
	}
	for i, place := range sites {
		x, y := xy(place.point)
		c := cocoa
		if g.Visited[i] {
			c = core.RGB(0x24796a)
		}
		if g.selection == i {
			c = orange
			panel(d, 878, 160+float32(i)*60, 288, 52, 14, core.RGB(0xffdfb7))
		}
		row := float32(186 + i*60)
		disk(d, x, y, 17, paper)
		disk(d, x, y, 14, c)
		disk(d, 906, row, 14, c)
		label(d, fmt.Sprint(i+1), x, y, 17, paper)
		label(d, fmt.Sprint(i+1), 906, row, 17, paper)
		label(d, place.name, 994, row, 21, cocoa)
		status := "未到达"
		if g.Visited[i] {
			status = "可旅行"
		}
		label(d, status, 1117, row, 16, c)
	}
	x, y := xy(g.Pos)
	disk(d, x, y, 8, paper)
	disk(d, x, y, 5, orange)
	dest, msg := g.guide()
	x, y = xy(dest)
	d.SetStrokeColor(orange).SetLineWidth(3).BeginPath().Ellipse(x, y, 20, 20).Stroke()
	if dest != g.Pos {
		d.SetStrokeColor(paper).SetLineWidth(2).BeginPath().Ellipse(x, y, 23, 23).Stroke()
	}
	label(d, msg, 1003, 118, 19, orange)
	fill, action := jade, s.controlText("前往此处   E", "前往此处")
	if !g.Visited[g.selection] {
		fill, action = muted, "到达后解锁"
	}
	panel(d, 878, 634, 288, 56, 20, fill)
	label(d, action, 1022, 662, 18, paper)
	label(d, "橙点是你，圆圈标出目标", 1022, 615, 18, cocoa)
}
