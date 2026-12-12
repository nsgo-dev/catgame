package island

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/core"
	"math"
)

func (g *game) track(i int) {
	if i < len(errands) && g.Helped[i] {
		return
	}
	g.Tracked = i + 1
	g.closePanels()
	g.target, g.message = g.guide()
	g.pulse, g.toast = 150, 150
}

// Coordinates are in the same 1296 by 810 space as the overlay, including when the game window is wider.
func (g *game) hudClick(x, y float32) string {
	if k := g.seasonsClick(x, y); k != "" || g.handbook || g.motion.mode != 0 {
		return k
	}
	if k := g.lifeClick(x, y); k != "" || g.wheel || g.book || g.play != nil && (g.play.mode == excursion || g.play.mode == springs || g.play.cafe) {
		return k
	}
	if g.board || g.play != nil {
		return g.festivalClick(x, y)
	}
	if !g.paused() && y >= 505 && y <= 585 && x >= 1014 && x <= 1270 {
		if x >= 1201 {
			return "h"
		}
		return "f"
	}
	near := func(cx, cy, r float32) bool { return (cx-x)*(cx-x)+(cy-y)*(cy-y) <= r*r }
	if g.atlas {
		if near(1167, 105, 26) {
			return "escape"
		}
		if x >= 878 && x <= 1166 {
			if y >= 160 && y < 580 {
				g.selection = int(y-160) / 60
				return "select"
			}
			if y >= 632 && y <= 692 {
				return "enter"
			}
		}
		for i, p := range sites {
			if near(126+float32(p.X)*.375, 166+float32(p.Y)*.375, 23) {
				g.selection = i
				return "select"
			}
		}
		return ""
	}
	if g.paused() {
		if key := panelAt(x, y); key != "" {
			return key
		}
		if g.journal {
			if near(1042, 172, 24) {
				return "j"
			}
			if x >= 254 && x <= 1042 {
				if y >= 566 && y <= 648 {
					g.track(len(errands))
					return "select"
				}
				if y >= 240 && y < 555 {
					g.track(int(y-240) / 105)
					return "select"
				}
			}
			return ""
		}
		if g.character {
			if near(366, 77, 24) {
				return "c"
			}
			if k := g.catClick(x, y); k != "" {
				g.bagOnTop = false
				return k
			}
			if !g.browsing && x >= 42 && x <= 390 && y >= 381 && y < 636 {
				slot := int(y-381) / 85
				g.bagTab = 1
				g.item = slot * 2
				if id := g.loadout()[slot]; id != 0 {
					g.item = id - 1
				}
				g.bagOnTop = true
				if !g.bag {
					return "b"
				}
				return "select"
			}
		}
		if g.bag {
			if near(1230, 77, 24) {
				return "b"
			}
			if x >= 900 && x < 1260 {
				g.bagOnTop = true
				switch {
				case y >= 123 && y < 177:
					g.bagTab = int(x-900) / 120
					g.item = 0
				case y >= 184 && y < 424:
					i := int(x-900)/120 + 3*(int(y-184)/120)
					if g.bagTab != 2 || i < 3 {
						g.item = i
					}
				case x >= 951 && x <= 1209 && y >= 581 && y <= 633:
					switch g.bagTab {
					case 0:
						if g.item == 2 && g.owns(starCrown) {
							g.equip(starCrown)
						}
					case 1:
						g.equip(g.item + 1)
					case 2:
						if g.item == 2 {
							g.eat()
						}
					}
				default:
					return ""
				}
				return "select"
			}
		}
		return ""
	}
	if near(1188, 108, 86) {
		return "m"
	}
	if x >= 25 && x <= 333 && y >= 30 && y <= 125 {
		return "c"
	}
	if x >= 1014 && x <= 1270 && y >= 217 && y < 493 {
		if y < 268 && x > 1216 {
			g.folded = !g.folded
			return "select"
		}
		if g.folded && y >= 268 {
			return ""
		}
		if y >= 419 {
			g.track(len(errands))
			return "select"
		}
		if y < 268 || y >= 415 || count(g.Helped[:]) == len(errands) {
			return "j"
		}
		i := int(y-268) / 49
		if g.Helped[i] {
			return "j"
		}
		g.track(i)
		return "select"
	}
	return bottomAction(x, y)
}

func panelAt(x, y float32) string {
	for i, t := range tabs {
		if math.Abs(float64(x-1044-64*float32(i))) <= 30 && y >= 709 && y <= 788 {
			return t.key
		}
	}
	return ""
}

func bottomAction(x, y float32) string {
	if y < 680 {
		return ""
	}
	if key := panelAt(x, y); key != "" {
		return key
	}
	for i, a := range skills {
		if math.Abs(float64(x-516-88*float32(i))) <= 44 && y <= 788 {
			return a.key
		}
	}
	return ""
}

func closeButton(d *core.Drawing, x, y float32) {
	disk(d, x, y, 19, core.RGB(0xf4e6d5))
	d.SetStrokeColor(cocoa).SetLineWidth(3).SetLineCap(core.CapRound).BeginPath().MoveTo(x-6, y-6).LineTo(x+6, y+6).MoveTo(x+6, y-6).LineTo(x-6, y+6).Stroke()
}

func (s *scene) panelFrame(d *core.Drawing, x, y, w, h float32, key, title, shortcut string) {
	panel(d, x-2, y+7, w+4, h, 29, core.RGBA(0x201629, .42))
	bevel(d, x, y, w, h, 28, paper, core.RGB(0xf8e7c9))
	rim(d, x+4, y+4, w-8, h-8, 24, 3, honey)
	rim(d, x+10, y+10, w-20, h-20, 20, 1, core.RGB(0xe1b67c))
	enamel(d, x, y, w, 82, 26)
	medal(d, x+47, y+41, 27, oceanInk, nightInk)
	glyph(d, key, x+47, y+41, .88)
	leftText(d, title, x+88, y+41, 24, ivory)
	if !s.touch {
		stitched(d, x+203, y+26, 36, 30)
		label(d, shortcut, x+221, y+41, 15, gold)
	}
	closeButton(d, x+w-44, y+41)
}

func (s *scene) menuView(d *core.Drawing, g *game) {
	if !g.previewing() || !s.live {
		d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	}
	if g.journal {
		s.panelFrame(d, 210, 131, 876, 545, "j", "任务日志", "J")
		s.jobs(d, g)
	} else {
		if g.character {
			s.profile(d, g)
		}
		if g.bag {
			s.bag(d, g)
		}
	}
	s.panelButtons(d, g)
}

func (s *scene) profile(d *core.Drawing, g *game) {
	if !s.live {
		s.portrait(d, g.catIndex(), 648, 410, 134)
	}
	if g.browsing {
		s.panelFrame(d, 22, 36, 388, 632, "c", "猫咪图鉴", "C")
		s.gallery(d, g)
	} else {
		s.panelFrame(d, 22, 36, 388, 632, "c", "角色信息", "C")
		enamel(d, 42, 133, 348, 122, 18)
		leftText(d, fmt.Sprintf("Lv.%d   探险家", g.level()), 62, 162, 20, ivory)
		xp := fmt.Sprintf("%d / 60 XP", g.experience()%60)
		if g.level() == 9 {
			xp = "已满级"
		}
		label(d, xp, 315, 162, 15, gold)
		experienceBar(d, g, 62, 185, 308)
		healthBar(d, 62, 207, 308, g.hp(), g.maxHP())
		for i, row := range [][2]string{
			{"移速", fmt.Sprintf("%.0f%%", 100*g.pace())},
			{"冲刺冷却", fmt.Sprintf("%.1f 秒", float64(g.dashDelay())/60)},
			{"治疗效果", fmt.Sprintf("+%d", g.healPower())},
			{"岛屿足迹", fmt.Sprintf("%d / 7", count(g.Visited[:]))},
		} {
			x, y := float32(53+i%2*174), float32(282+i/2*34)
			leftText(d, row[0], x, y, 16, muted)
			label(d, row[1], x+119, y, 17, oceanInk)
		}
		leftText(d, "随身装备", 52, 358, 20, cocoa)
		lighthouse := "灯塔未点亮"
		if g.Lit {
			lighthouse = "灯塔已点亮"
		}
		label(d, lighthouse, 335, 358, 15, brass)
		label(d, fmt.Sprintf("星火 %d / 3    ·    金鱼干 %d / 15", count(g.Helped[:]), count(g.Fish[:])), 216, 646, 15, cocoa)
		for i, id := range g.loadout() {
			y := float32(423 + i*85)
			enamel(d, 42, y-38, 348, 76, 18)
			medal(d, 86, y, 29, oceanInk, nightInk)
			title, effect := [...]string{"背饰", "挂坠", "头饰"}[i], "点击选择装备"
			if id != 0 {
				s.illustration(d, id+3, 86, y, 52)
				title, effect = wardrobe[id].name, wardrobe[id].effect
			} else {
				label(d, "+", 86, y, 29, ivory)
			}
			leftText(d, title, 134, y-13, 18, ivory)
			leftText(d, effect, 134, y+13, 15, moon)
			d.SetStrokeColor(gold).SetLineWidth(2.5).BeginPath().MoveTo(356, y-6).LineTo(362, y).LineTo(356, y+6).Stroke()
		}
	}
	g.catPicker(d)
	enamel(d, 358, 708, 580, 71, 20)
	if s.touch {
		label(d, "点选品种换猫   ·   拖动小猫旋转", 648, 756, 17, ivory)
	} else if g.browsing {
		label(d, "左右键换猫      上下键翻页      拖动旋转      回车完成", 648, 756, 15, ivory)
	} else {
		label(d, "左右键换猫      拖动旋转      B 背包      V 音效      Esc 返回", 648, 756, 15, ivory)
	}
	label(d, "Lv.2 喵叫拾取    ·    Lv.3 冲刺加速冷却    ·    Lv.4 治愈强化", 648, 731, 16, gold)
}

type collectible struct{ art, name, amount, detail string }

func (g *game) inventory() [6]collectible {
	n := count(g.Fish[:])
	crown := "未解锁"
	if g.wears(starCrown) {
		crown = "已佩戴"
	} else if n == len(fish) {
		crown = "已解锁"
	}
	items := [6]collectible{
		{"fish", "金鱼干", fmt.Sprintf("%d / %d", n, len(fish)), "集齐 15 条可获得星星王冠。"},
		{"spark", "星火", fmt.Sprintf("%d / %d", count(g.Helped[:]), len(errands)), "收集三颗，点亮白帆灯塔。"},
		{"crown", "星星王冠", crown, "收集全部金鱼干后自动佩戴。"},
	}
	for i, q := range errands {
		state, detail := "未找到", "去"+sites[region(q.cat)].name+"找"+q.name+"。"
		if g.Met[i] {
			detail = "去" + sites[region(q.lost)].name + "寻找" + q.item + "。"
		}
		if g.Found[i] {
			state, detail = "携带中", "带回去交给"+q.name+"。"
		}
		if g.Helped[i] {
			state, detail = "已交还", q.name+"送给你一颗星火。"
		}
		items[i+3] = collectible{errandArt[i], q.item, state, detail}
	}
	return items
}

func (s *scene) itemArt(d *core.Drawing, item collectible, x, y, size float32) {
	if item.art == "spark" {
		sparkle(d, x, y, size*.39, honey)
		sparkle(d, x, y, size*.24, gold)
		sparkle(d, x+size*.24, y-size*.29, size*.11, orange)
	} else {
		s.sprite(d, item.art, x, y, size)
	}
}
func (s *scene) bag(d *core.Drawing, g *game) {
	inventory := g.inventory()
	items := inventory[:]
	switch g.bagTab {
	case 1:
		for i, gear := range wardrobe[1:] {
			state := "未获得"
			if g.owns(i + 1) {
				state = "可装备"
			}
			if g.wears(i + 1) {
				state = "已装备"
			}
			items[i] = collectible{gear.model, gear.name, state, gear.effect}
		}
	case 2:
		items = []collectible{
			{"berries", "甜莓", fmt.Sprintf("× %d", g.Berries), "晴风草甸采摘，营地烹饪用。"},
			{"trout", "银鳞鱼", fmt.Sprintf("× %d", g.Trout), "在贝壳海湾把握时机收竿。"},
			{"meal", "莓香烤鱼", fmt.Sprintf("× %d", g.Meals), "回满生命，冲刺免伤 60 秒。"},
		}
	}
	art := func(i int, x, y, w float32) {
		switch g.bagTab {
		case 1:
			s.illustration(d, i+4, x, y, w)
		case 2:
			if i == 2 {
				disk(d, x, y, w*.45, paper)
				ring(d, x, y, w*.45, 2, honey)
				s.illustration(d, 10, x-w*.06, y, w*.73)
				s.illustration(d, 11, x+w*.21, y+w*.16, w*.34)
			} else {
				s.illustration(d, 11-i, x, y, w)
			}
		default:
			s.itemArt(d, items[i], x, y, w)
		}
	}
	tier := func(i int) int {
		switch g.bagTab {
		case 1:
			return [...]int{1, 3, 2, 2, 3, 1}[i]
		case 2:
			return [...]int{0, 1, 2}[i]
		}
		return [...]int{1, 3, 3, 2, 2, 2}[i]
	}
	shades := [...]core.Color{core.RGB(0x627b78), core.RGB(0x198974), core.RGB(0x79559d), core.RGB(0xbf6f21)}
	s.panelFrame(d, 886, 36, 388, 632, "b", "随身背包", "B")
	for i, name := range []string{"收藏", "装备", "食材"} {
		x := float32(905 + i*120)
		if g.bagTab == i {
			enamel(d, x, 130, 110, 42, 16)
			label(d, name, x+55, 151, 17, gold)
		} else {
			panel(d, x, 130, 110, 42, 16, core.RGB(0xe7d4b3))
			label(d, name, x+55, 151, 17, cocoa)
		}
	}
	for i, item := range items {
		x, y := float32(906+i%3*120), float32(190+i/3*120)
		tone := shades[tier(i)]
		bevel(d, x, y, 108, 108, 15, paper, ivory)
		rim(d, x, y, 108, 108, 15, 2, tone)
		if i == g.item {
			rim(d, x-4, y-4, 116, 116, 18, 3, brass)
			gem(d, x+54, y-3, 6, orange)
		}
		d.Save()
		if item.amount == "未获得" || item.amount == "未解锁" || item.amount == "未找到" {
			d.SetAlpha(.46)
		}
		art(i, x+54, y+41, 72)
		d.Restore()
		panel(d, x+4, y+80, 100, 24, 10, tone)
		label(d, item.amount, x+54, y+92, 14, paper)
	}
	if g.bagTab == 2 {
		label(d, "松针营地", 1080, 346, 20, cocoa)
		label(d, "甜莓 × 1   +   银鳞鱼 × 1    →    莓香烤鱼", 1080, 381, 16, muted)
	}
	item := items[g.item]
	enamel(d, 905, 438, 350, 208, 21)
	halo(d, 979, 506, 72, 72, core.RGBA(0xfec94b, .31))
	ring(d, 979, 506, 51, 1.4, core.RGBA(0xffe3a5, .42))
	art(g.item, 979, 506, 94)
	if g.flash > 0 {
		orbitLight(d, 979, 506, 52, float32(g.flash)*.31, gold)
	}
	panel(d, 1054, 464, 71, 26, 12, shades[tier(g.item)])
	label(d, []string{"普通", "精良", "稀有", "传说"}[tier(g.item)], 1089, 477, 15, paper)
	leftText(d, item.name, 1054, 519, 21, gold)
	label(d, item.detail, 1080, 565, 16, paper)
	action := item.amount
	if g.bagTab == 1 {
		id := g.item + 1
		if !g.owns(id) {
			action = wardrobe[id].source
		} else if g.wears(id) {
			action = "卸下"
		} else {
			action = "装备"
		}
	} else if g.bagTab == 2 && g.item == 2 && g.Meals > 0 {
		action = "食用"
	} else if g.bagTab == 0 && g.item == 2 && g.owns(starCrown) {
		if g.wears(starCrown) {
			action = "卸下"
		} else {
			action = "装备"
		}
	}
	if action == "装备" || action == "卸下" || action == "食用" {
		bevel(d, 951, 585, 258, 45, 21, ivory, gold)
		label(d, action, 1080, 608, 19, cocoa)
	} else {
		label(d, action, 1080, 608, 17, moon)
	}
}

func (s *scene) jobs(d *core.Drawing, g *game) {
	dest, _ := g.guide()
	for i, q := range errands {
		y := float32(292 + 105*i)
		p, text := g.objective(i)
		fill := core.RGB(0xf4eadb)
		status := "追踪"
		if g.Helped[i] {
			status, text = "已完成", "已交还"+q.item+"，获得一颗星火"
		} else if p == dest {
			status, fill = "追踪中", core.RGB(0xffe6b7)
		}
		panel(d, 254, y-46, 788, 92, 18, fill)
		disk(d, 306, y, 34, paper)
		s.sprite(d, errandArt[i], 306, y, 58)
		panel(d, 358, y-29, 53, 25, 10, saddle)
		label(d, "主线", 385, y-16, 14, gold)
		leftText(d, q.name+"的"+q.item, 422, y-16, 20, cocoa)
		sparkle(d, 755, y-13, 10, honey)
		leftText(d, "星火 ×1", 773, y-13, 16, brass)
		leftText(d, "+40 XP", 765, y+14, 15, jade)
		if !g.Helped[i] {
			text = fmt.Sprintf("%s   ·   %s   %.0f m", text, sites[region(p)].name, p.distance(g.Pos)/unit)
		}
		leftText(d, text, 362, y+17, 17, muted)
		if g.Helped[i] {
			checkmark(d, 916, y)
		} else {
			panel(d, 892, y-21, 122, 42, 20, nightInk)
		}
		if g.Helped[i] {
			label(d, status, 973, y, 17, jade)
		} else {
			label(d, status, 953, y, 17, ivory)
		}
	}
	enamel(d, 254, 563, 788, 85, 18)
	s.illustration(d, 11, 306, 606, 56)
	leftText(d, "支线 · 森林野餐", 362, 590, 19, gold)
	_, hint := g.picnicGoal()
	leftText(d, hint, 362, 621, 16, paper)
	s.illustration(d, 5, 767, 603, 54)
	leftText(d, "乘风邮包", 800, 601, 16, moon)
	action := "追踪"
	if g.Cooked {
		action = "再做一次"
	}
	if g.Tracked == picnicQuest {
		action = "追踪中"
	}
	panel(d, 898, 584, 116, 42, 20, gold)
	label(d, action, 956, 605, 17, cocoa)
}
