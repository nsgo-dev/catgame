package island

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/core"
	"math"
)

var chapters = [...]string{"日常照料", "猫咪家庭", "旅行指南", "自然图鉴", "技能与成就"}
var journeys = [...]struct{ icon, title, tip string }{
	{"catKite", "御风滑翔", "穿越金环，借气流爬升"},
	{"catExpress", "环岛列车", "沿途停靠，可在任一站下车"},
	{"catMask", "珊瑚潜水", "调整深度，观察海洋生物"},
}

func (g *game) normalizeSeasons() {
	g.SeasonShift = max(0, g.SeasonShift%4)
	g.KitName = max(0, g.KitName%len(youngNames))
	if g.Family < 0 || g.Family > len(errands) {
		g.Family = 0
	}
	for i, x := range g.Skills {
		g.Skills[i] = min(3, max(0, x))
	}
	for i := range g.Needs {
		g.changeNeed(i, 0)
	}
}
func (g *game) seasonsKey(k string) bool {
	if g.motion.mode != 0 {
		g.travelKey(k)
		return true
	}
	if !g.handbook {
		if g.play != nil || g.paused() && !g.book {
			return false
		}
		if k == "x" && !g.book && (g.jump.air || g.perch != 0) && g.soaring == 0 {
			p, h := g.heightPath()
			h += g.jump.height
			dir := g.dir
			g.depart(gliding)
			g.dir = dir
			g.motion.at = p
			g.motion.alt = float64(floorHeight(p)) + h + 4
			g.yaw = math.Atan2(dir.X, -dir.Y)
			return true
		}
		if k != "i" {
			return false
		}
		g.handbook = true
		g.book, g.friends = false, false
		g.caption = ""
		return true
	}
	g.caption = ""
	switch k {
	case "escape", "i":
		g.handbook = false
	case "a", "left":
		g.section = (g.section + 4) % 5
	case "d", "right":
		g.section = (g.section + 1) % 5
	case "l":
		g.handbook = false
		g.book = true
		g.friends = g.section == 1
	case "1", "2", "3", "4", "5":
		i := int(k[0] - '1')
		switch g.section {
		case 0:
			if i < 4 {
				g.care(i)
			} else {
				g.nextSeason()
			}
		case 1:
			switch i {
			case 0:
				if g.Family == 0 {
					g.adopt()
				} else {
					g.feedChild()
				}
			case 1:
				g.KitName = (g.KitName + 1) % len(youngNames)
			case 2:
				if g.Family != 0 {
					g.teach()
				}
			case 3:
				if g.Family != 0 {
					g.StayingHome = !g.StayingHome
					g.lesson = 0
					g.child = point{}
				}
			}
		case 2:
			if i < 3 {
				g.depart(i + 1)
			}
		case 4:
			if i < 3 {
				g.unlockSkill(i)
			} else if i == 3 {
				g.claim()
			} else {
				g.spread = 1 - g.spread
			}
		}
	}
	return true
}

type pageButton struct {
	key, text   string
	x, y, width float32
	primary     bool
}

func (g *game) pageButtons() []pageButton {
	var out []pageButton
	for i, c := range chapters {
		out = append(out, pageButton{fmt.Sprintf("tab%d", i), c, float32(240 + 204*i), 186, 185, g.section == i})
	}
	switch g.section {
	case 0:
		for i, c := range []string{"吃点心", "小憩", "梳洗", "玩耍"} {
			out = append(out, pageButton{fmt.Sprint(i + 1), fmt.Sprintf("%d   %s", i+1, c), 1033, float32(284 + 87*i), 159, false})
		}
		out = append(out, pageButton{"5", "5   换季", 303, 569, 200, true})
	case 1:
		out = append(out, pageButton{"2", "2   换名字", 318, 565, 186, false})
		if g.Family == 0 {
			out = append(out, pageButton{"1", "1   组建家庭", 690, 557, 218, true}, pageButton{"l", "L   伙伴邀约", 963, 557, 218, false})
		} else {
			follow := "4   留在小院"
			if g.StayingHome {
				follow = "4   一起外出"
			}
			out = append(out, pageButton{"1", "1   喂食", 628, 557, 148, false}, pageButton{"3", "3   一起练习", 818, 557, 194, true}, pageButton{"4", follow, 1030, 557, 190, false})
		}
	case 2:
		for i := range journeys {
			out = append(out, pageButton{fmt.Sprint(i + 1), fmt.Sprintf("%d   出发", i+1), float32(307 + 341*i), 574, 218, true})
		}
	case 4:
		for i := range skillNames {
			out = append(out, pageButton{fmt.Sprint(i + 1), fmt.Sprintf("%d  升级", i+1), 465, float32(319 + 106*i), 109, g.Skills[i] < 3 && g.points() > 0})
		}
		out = append(out, pageButton{"4", "4   领取奖励", 764, 616, 218, true}, pageButton{"5", fmt.Sprintf("5   翻页   %d / 2", g.spread+1), 1017, 616, 202, false})
	}
	return out
}
func (g *game) seasonsClick(x, y float32) string {
	if g.motion.mode != 0 {
		if x > 1100 && y < 105 {
			return "escape"
		}
		if y > 690 && y < 770 && g.motion.mode == railway && g.motion.stop > 0 {
			return "e"
		}
		return ""
	}
	if !g.handbook {
		if !g.paused() && g.play == nil && x >= 201 && x <= 342 && y >= 191 && y <= 231 {
			return "i"
		}
		if g.book && x > 668 && x < 879 && y > 90 && y < 137 {
			return "i"
		}
		return ""
	}
	if x > 1114 && x < 1180 && y > 76 && y < 142 {
		return "escape"
	}
	for _, b := range g.pageButtons() {
		if abs32(b.x-x) <= b.width/2 && abs32(b.y-y) <= 23 {
			if len(b.key) == 4 {
				g.section = int(b.key[3] - '0')
				g.caption = ""
				return "select"
			}
			return b.key
		}
	}
	return ""
}
func meterBar(d *core.Drawing, x, y, w float32, value int) {
	panel(d, x, y, w, 13, 6, nightInk)
	if value > 0 {
		c := jade
		if value < 25 {
			c = orange
		}
		panel(d, x, y, w*float32(value)/100, 13, 6, c)
	}
}
func (s *scene) handbookView(d *core.Drawing, g *game) {
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	enamel(d, 93, 60, 1110, 690, 33)
	s.sprite(d, "catScroll", 167, 111, 84)
	leftText(d, "成长手册", 223, 111, 31, ivory)
	leftText(d, fmt.Sprintf("第 %d 天  ·  %s日", g.Tide/4+1, seasons[g.season()]), 416, 113, 18, moon)
	label(d, fmt.Sprintf("技能点  %d", g.points()), 982, 112, 19, gold)
	closeButton(d, 1148, 111)
	tip := s.controlText("A / D   翻阅     ·     I   收起", "轻触标签翻阅")
	switch g.section {
	case 0:
		bevel(d, 147, 240, 312, 391, 28, ivory, core.RGB(0xffdda2))
		s.portrait(d, g.catIndex(), 303, 365, 99)
		label(d, seasons[g.season()]+"日 · "+feelings[g.mood()], 303, 500, 24, cocoa)
		for i, c := range condition {
			y := float32(284 + 87*i)
			leftText(d, c, 517, y, 20, ivory)
			meterBar(d, 595, y-6, 255, 100-g.Needs[i])
			label(d, fmt.Sprint(100-g.Needs[i]), 894, y, 19, gold)
		}
		leftText(d, fmt.Sprintf("料理  %d     鳟鱼  %d     莓果  %d", g.Dishes+g.Meals, g.Trout, g.Berries), 517, 614, 17, moon)
		tip = "每天自动换季   ·   饥饿或疲惫会延长冲刺冷却"
	case 1:
		bevel(d, 147, 240, 342, 391, 28, ivory, core.RGB(0xffdda2))
		idx := g.catIndex()
		if g.Family != 0 {
			idx = g.kitIndex()
		}
		s.portrait(d, idx, 318, 371, 89)
		label(d, youngNames[g.KitName], 318, 499, 25, cocoa)
		if g.Family == 0 {
			leftText(d, "一起迎接幼猫", 556, 310, 30, gold)
			leftText(d, "邀请一位好感达到 2 的伙伴同行。", 556, 383, 20, ivory)
			leftText(d, "幼猫会保留你现在的品种，毛色随伙伴变化。", 556, 427, 19, moon)
			if i := g.friendID(); i >= 0 {
				leftText(d, fmt.Sprintf("同行 · %s    好感 %d", errands[i].name, g.Bond[i]), 556, 478, 19, gold)
			}
		} else {
			leftText(d, youngNames[g.KitName]+"  ·  "+g.childAge(), 554, 281, 26, gold)
			leftText(d, "共同照顾  "+errands[g.Family-1].name, 854, 281, 18, moon)
			meterBar(d, 555, 333, 466, g.growth())
			label(d, fmt.Sprint(g.growth())+"%", 1079, 339, 19, gold)
			leftText(d, fmt.Sprintf("喂食  %d      追踪  %d      跳跃  %d      觅食  %d", g.KitMeals, g.Lessons[0], g.Lessons[1], g.Lessons[2]), 555, 405, 20, ivory)
			text := s.inputHint(lessonTips[g.training()%3])
			if g.growth() == 100 {
				text = "成年 · 同行捕猎额外获得 3 枚爪印币"
			}
			leftText(d, text, 555, 474, 18, gold)
			tip = "每潮可免费喂一次奶   ·   前三餐和前五潮增加成长值"
		}
	case 2:
		for i, a := range journeys {
			x := float32(307 + 341*i)
			bevel(d, x-157, 239, 314, 391, 25, ivory, core.RGB(0xf5d5a3))
			s.sprite(d, a.icon, x, 339, 173)
			label(d, a.title, x, 442, 25, cocoa)
			label(d, s.inputHint(a.tip), x, 485, 17, cocoa)
			label(d, []string{fmt.Sprintf("穿环 %d 次", g.FlightGates), fmt.Sprintf("车站 %d / 7", count(g.Stations[:])), fmt.Sprintf("海洋图鉴 %d / 4", count(g.Seen[8:]))}[i], x, 523, 16, cocoa)
		}
		tip = s.controlText("在岛上跳起或停在树梢时，也可以按 X 展开滑翔翼", "在岛上跳起后点按滑翔")
	case 3:
		for i, a := range species {
			x, y := float32(148+i%4*253), float32(241+i/4*132)
			stitched(d, x, y, 239, 117)
			icon, name := a.icon, a.name
			if !g.Seen[i] {
				icon = "catScroll"
				name = "未发现"
			}
			s.sprite(d, icon, x+48, y+58, 80)
			leftText(d, name, x+93, y+41, 19, gold)
			leftText(d, a.where, x+93, y+78, 16, ivory)
		}
		tip = fmt.Sprintf("已记录  %d / 12    ·    靠近岛上风物自动记录，潜水时%s", count(g.Seen[:]), s.controlText("按 E 观察", "点按观察"))
	case 4:
		for i, c := range skillNames {
			y := float32(319 + 106*i)
			leftText(d, c, 173, y-19, 21, gold)
			panel(d, 248, y-21, 114, 4, 2, brass)
			for j := range 3 {
				color := nightInk
				if j < g.Skills[i] {
					color = gold
				}
				x := float32(248 + j*57)
				disk(d, x, y-19, 13, brass)
				disk(d, x, y-19, 11, color)
				if j < g.Skills[i] {
					paw(d, x, y-19, .37, cocoa)
				}
			}
			leftText(d, perks[i], 173, y+19, 16, ivory)
		}
		for j := range 6 {
			i := g.spread*6 + j
			a := honors[i]
			y := float32(258 + j*55)
			s.sprite(d, a.icon, 610, y, 47)
			leftText(d, a.name, 644, y, 17, ivory)
			leftText(d, s.inputHint(a.task), 785, y, 16, moon)
			text := "进行中"
			if g.Stamps[i] {
				text = "已领取"
			} else if g.fulfilled(i) {
				text = "可领取"
			}
			label(d, text, 1098, y, 16, gold)
		}
		tip = fmt.Sprintf("成就 %d / 12   ·   每项奖励 1 技能点与 15 枚爪印币", count(g.Stamps[:]))
	}
	for _, b := range g.pageButtons() {
		s.gameButton(d, b.text, b.x, b.y, b.width, b.primary)
	}
	if g.caption != "" {
		tip = s.inputHint(g.caption)
	}
	label(d, tip, 648, 690, 18, moon)
}
func (s *scene) travelHUD(d *core.Drawing, g *game) {
	m := g.motion
	enamel(d, 35, 33, 368, 81, 22)
	s.sprite(d, journeys[m.mode-1].icon, 85, 74, 78)
	if !s.touch {
		s.gameButton(d, "Esc   返回", 1181, 67, 160, false)
	}
	var status, guide string
	switch m.mode {
	case gliding:
		status = fmt.Sprintf("高度 %.1f m    穿环 %d", m.alt, g.FlightGates)
		guide = "WASD  转向       金环  上升       X  收翼落地"
	case railway:
		status = "下一站  " + sites[lineStops[(m.leg+1)%7]].name
		guide = "拖动环顾     ·     到站后按 E 下车"
		if m.stop > 0 {
			status = "到达  " + sites[lineStops[m.leg]].name
			guide = fmt.Sprintf("E  下车     ·     %d 秒后发车", (m.stop+59)/60)
		}
		for i := range lineStops {
			c := moon
			if i == m.leg {
				c = gold
			}
			disk(d, 498+50*float32(i), 73, 8, c)
		}
	case diving:
		status = fmt.Sprintf("深度 %.0f m    氧气 %d 秒", m.depth, (m.air+59)/60)
		meterBar(d, 134, 91, 223, m.air*100/g.maxAir())
		guide = "WASD  游动      空格  下潜      Q  上浮补氧      E  观察"
		if i, dist := g.nearestSpecimen(); i >= 0 {
			p := reef[i]
			dir := direction(m.at, p.point)
			angle := math.Atan2(dir.X, -dir.Y) - g.yaw
			x, y := float32(648+375*math.Sin(angle)), float32(376-190*math.Cos(angle))
			text := fmt.Sprintf("%s   深 %.0f m   距 %.1f m", species[8+i].name, p.depth, dist/unit)
			if dist <= 33 {
				x, y = 648, 185
				text = fmt.Sprintf("调整至 %.0f m", p.depth)
				if math.Abs(m.depth-p.depth) <= 1 {
					text = s.controlText("E   观察", "观察") + species[8+i].name
				}
			}
			panel(d, x-119, y-22, 238, 44, 22, dusk)
			label(d, text, x, y, 17, ivory)
		} else {
			guide = "海洋图鉴已集齐   ·   Esc 返回岸边"
		}
	}
	leftText(d, status, 135, 69, 19, ivory)
	if !s.touch {
		enamel(d, 311, 704, 674, 61, 25)
		label(d, guide, 648, 734, 20, ivory)
	}
	if g.toast > 0 {
		panel(d, 406, 624, 484, 44, 22, dusk)
		label(d, s.inputHint(g.message), 648, 646, 18, gold)
	}
}
func (s *scene) travelCanvas(d *core.Drawing, g *game) {
	d.SetFillColor(core.RGB(0x126684)).FillRect(0, 0, 1296, 810)
	m := g.motion
	if m.mode == diving {
		for i, p := range reef {
			s.sprite(d, species[8+i].icon, 648+3*float32(p.X-m.at.X), 405+3*float32(p.Y-m.at.Y), 87)
		}
	} else {
		d.DrawImageIn(core.ImageSource{Pixels: s.ground}, 108, 0, 1080, 810)
		for i, p := range thermals {
			if m.mode == gliding {
				rim(d, 108+float32(p.X)*.5625-14, float32(p.Y)*.5625-14, 28, 28, 14, 3, gold)
			} else if i < 7 {
				disk(d, 108+float32(sites[i].X)*.5625, float32(sites[i].Y)*.5625, 9, gold)
			}
		}
	}
	x, y := float32(648), float32(405)
	if m.mode != diving {
		x = 108 + float32(m.at.X)*.5625
		y = float32(m.at.Y) * .5625
	}
	s.sprite(d, journeys[m.mode-1].icon, x, y, 90)
}
