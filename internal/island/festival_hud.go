package island

import (
	"fmt"
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo/core"
)

func pawCoin(d *core.Drawing, x, y float32) {
	medal(d, x, y, 14, gold, honey)
	paw(d, x, y, .43, saddle)
}

func (s *scene) invitation(d *core.Drawing, g *game) {
	enamel(d, 1014, 507, 256, 76, 19)
	s.sprite(d, "catCrab", 1049, 545, 61)
	leftText(d, "海风游乐季", 1083, 534, 17, gold)
	leftText(d, fmt.Sprintf("F  活动 · %ds", g.tideLeft()), 1083, 558, 14, ivory)
	panel(d, 1200, 517, 1, 56, 0, brass)
	s.sprite(d, "catCushion", 1234, 532, 44)
	label(d, "H 小院", 1234, 561, 14, moon)
}

func (s *scene) gameButton(d *core.Drawing, text string, x, y, w float32, primary bool) {
	if s.touch {
		text = touchButtonText(text)
	}
	if primary {
		bevel(d, x-w/2, y-22, w, 44, 20, ivory, gold)
		label(d, text, x, y, 17, cocoa)
	} else {
		panel(d, x-w/2, y-22, w, 44, 20, oceanInk)
		rim(d, x-w/2, y-22, w, 44, 20, 1.5, brass)
		label(d, text, x, y, 17, ivory)
	}
}
func clockText(ticks int) string {
	return fmt.Sprintf("%d:%02d.%d", ticks/3600, ticks/60%60, ticks/6%10)
}
func (s *scene) gameBoard(d *core.Drawing, g *game) {
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	enamel(d, 81, 77, 1134, 651, 35)
	s.sprite(d, "catFinish", 159, 152, 111)
	leftText(d, "海风游乐季", 232, 135, 34, ivory)
	leftText(d, "个人挑战", 233, 178, 17, moon)
	total := 0
	for _, v := range g.Wins {
		total += v
	}
	leftText(d, fmt.Sprintf("胜场  %d", total), 335, 178, 17, gold)
	stitched(d, 914, 121, 164, 53)
	pawCoin(d, 947, 147)
	label(d, fmt.Sprint(g.Coins), 1014, 148, 21, gold)
	closeButton(d, 1158, 142)
	for i, spec := range games {
		x := float32(117 + i*270)
		tone := [...]core.Color{core.RGB(0x31899d), core.RGB(0x7751a4), core.RGB(0xb94a44), core.RGB(0x26756a)}[i]
		panel(d, x, 227, 252, 370, 21, nightInk)
		bevel(d, x, 220, 252, 370, 21, paper, core.RGB(0xf7e3bc))
		if g.activity == i {
			rim(d, x-5, 215, 262, 380, 24, 3, gold)
			gem(d, x+126, 214, 9, honey)
		}
		d.Save().BeginPath().RoundRect(x+7, 227, 238, 152, 16).Clip()
		bevel(d, x+6, 225, 240, 156, 15, tone, oceanInk)
		halo(d, x+126, 317, 122, 103, core.RGBA(0xffde8e, .47))
		for j := range 8 {
			sparkle(d, x+24+float32(j*57%211), 249+float32(j*31%104), 3+float32(math.Cos(float64(g.uiTick)*.047+float64(j))), gold)
		}
		bob := float32(3 * math.Sin(float64(g.uiTick)*.052+float64(i)))
		if i == race {
			s.sprite(d, "catFloat", x+90, 343+bob, 118)
			s.sprite(d, "catSunset", x+166, 300-bob, 98)
			s.sprite(d, spec.art, x+150, 284-bob, 97)
		} else if i == rescue {
			d.DrawImageFrom(s.assets["friends"], float32(g.visitor()*224), 0, 224, 224, x+66, 232+bob, 120, 120)
			s.sprite(d, spec.art, x+126, 342+bob, 141)
		} else {
			s.sprite(d, spec.art, x+126, 305+bob, 174)
		}
		d.Restore()
		disk(d, x+31, 251, 15, nightInk)
		label(d, strconv.Itoa(i+1), x+31, 251, 16, ivory)
		label(d, spec.name, x+126, 407, 24, cocoa)
		label(d, spec.goal, x+126, 442, 16, muted)
		best := fmt.Sprintf("限时 %d 秒", spec.seconds)
		if g.Best[i] > 0 {
			best = "最佳 " + clockText(g.Best[i])
		}
		label(d, best, x+126, 475, 16, tone)
		panel(d, x+19, 505, 214, 60, 18, tone)
		label(d, "出发", x+83, 535, 20, ivory)
		pawCoin(d, x+139, 535)
		payout := spec.reward
		if g.Wins[i] == 0 {
			payout += 15
		}
		if i == rescue && g.LastRescue != g.Tide+1 {
			payout += 20
		}
		label(d, fmt.Sprintf("+%d", payout), x+184, 535, 18, gold)
	}
	s.sprite(d, "catBuoy", 153, 654, 69)
	leftText(d, fmt.Sprintf("涨潮求援   ·   %s被困在浅滩", errands[g.visitor()].name), 202, 642, 20, ivory)
	bonus := "本轮救援额外奖励 20 枚爪印币"
	if g.LastRescue == g.Tide+1 {
		bonus = "本轮奖励已领取"
	}
	leftText(d, fmt.Sprintf("%s   ·   %d 秒后换潮", bonus, g.tideLeft()), 202, 674, 16, moon)
	s.gameButton(d, "H    我的小院", 1030, 654, 238, true)
}

func (g *game) festivalClick(x, y float32) string {
	near := func(cx, cy, w, h float32) bool { return x >= cx-w/2 && x < cx+w/2 && y >= cy-h/2 && y < cy+h/2 }
	if g.board {
		if near(1158, 142, 56, 56) {
			return "escape"
		}
		if near(1030, 654, 240, 52) {
			return "h"
		}
		for i := range games {
			if near(float32(243+i*270), 405, 252, 370) {
				g.activity = i
				return strconv.Itoa(i + 1)
			}
		}
		return ""
	}
	a := g.play
	if a.paused || a.finished {
		if near(648, 512, 246, 50) {
			return "enter"
		}
		if near(431, 512, 160, 50) {
			return "f"
		}
		if near(865, 512, 160, 50) {
			return "leave"
		}
		if near(648, 578, 216, 46) {
			if a.paused {
				return "r"
			}
			return "h"
		}
		return ""
	}
	if a.mode == yard {
		if near(1204, 71, 106, 54) {
			return "h"
		}
		if !a.editing {
			for i, k := range []string{"e", "q", "f", "h"} {
				if near(float32(399+i*166), 746, 156, 56) {
					return k
				}
			}
		} else {
			if x >= 893 && x < 1235 && y >= 203 && y < 431 {
				a.choice = 1 + int(x-893)/114 + int(y-203)/114*3
				a.notice = 0
				return "select"
			}
			if near(1064, 588, 284, 52) {
				return "enter"
			}
			if near(1064, 653, 230, 45) {
				a.choice = 0
				return "enter"
			}
			if x >= 200 && x < 716 && near(458, 744, 516, 68) {
				return strconv.Itoa(1 + int(x-200)/86)
			}
		}
		return ""
	}
	if near(1194, 67, 128, 56) {
		return "escape"
	}
	if a.mode == chase && near(366, 737, 114, 56) {
		return "r"
	}
	for i, k := range []string{"space", "shift", "e", "q"} {
		if near(float32(516+i*88), 741, 84, 104) {
			return k
		}
	}
	return ""
}

func (s *scene) arenaHUD(d *core.Drawing, g *game) {
	touch := s.touch
	if g.play.mode == springs || g.play.cafe {
		s.townHUD(d, g)
		return
	}
	if g.play.mode == excursion {
		s.tripHUD(d, g)
		return
	}
	a := g.play
	if a.mode == yard {
		s.yardHUD(d, g)
		return
	}
	spec := games[a.mode]
	if a.impact > 0 {
		ramp(d, 0, 190, core.RGBA(0xff4433, .43), core.RGBA(0xff4433, 0))
		d.FillRect(0, 0, 1296, 190)
	}
	enamel(d, 30, 32, 288, 92, 23)
	s.portrait(d, g.catIndex(), 77, 77, 43)
	leftText(d, spec.name, 132, 58, 20, ivory)
	healthBar(d, 131, 78, 161, g.hp(), g.maxHP())
	if !touch {
		s.gameButton(d, "暂停  Esc", 1194, 67, 133, false)
	}
	enamel(d, 485, 23, 326, 84, 23)
	color := gold
	if a.remaining() <= 600 {
		color = core.RGB(0xff8675)
	}
	label(d, clockText(a.remaining()), 648, 52, 29, color)
	panel(d, 514, 81, 268, 7, 3, nightInk)
	panel(d, 514, 81, 268*float32(a.remaining())/float32(a.limit), 7, 3, color)
	hint := spec.tip
	if touch {
		hint = [...]string{"长按跳跃跳远，落水回到上个落点", "潜行靠近发条鼠，点按扑击", "躲开冲锋，靠近后长按猫拳", "靠近呼唤小猫，慢慢避开浪花"}[a.mode]
	}
	switch a.mode {
	case race:
		for i := range 8 {
			c := nightInk
			if i < a.count {
				c = jade
			} else if i == a.count {
				c = honey
			}
			gem(d, float32(543+i*30), 132, 10, c)
		}
		enamel(d, 820, 39, 88, 51, 19)
		label(d, fmt.Sprintf("%d / 8", a.count), 864, 64, 18, ivory)
	case chase:
		for i := range 4 {
			x := float32(573 + i*50)
			disk(d, x, 138, 21, dusk)
			if i < a.count {
				checkmark(d, x, 138)
			} else {
				s.sprite(d, "catClockmouse", x, 138, 36)
			}
		}
		text := "R  潜行"
		if a.quiet {
			text = "R  起身"
		}
		if !touch {
			s.gameButton(d, text, 366, 737, 114, a.quiet)
		}
		if a.at.distance(a.target) <= 44 {
			hint = s.controlText("进入扑击范围 · 按 E", "点按扑击")
		}
	case crab:
		enamel(d, 435, 117, 426, 49, 19)
		label(d, "蟹王", 487, 141, 17, gold)
		healthBar(d, 527, 131, 305, a.life, kingHP)
		switch a.stage {
		case 1:
			hint = "冲锋预警 · 侧向移动或冲刺"
		case 2:
			hint = "躲开冲锋！"
		case 3:
			hint = s.controlText("蟹王晕眩 · 靠近按住 E 连击", "蟹王晕眩 · 靠近长按连击")
		case 4:
			hint = s.controlText("空格跳过浪圈", "跳过浪圈")
		}
	case rescue:
		enamel(d, 502, 116, 292, 49, 20)
		leftText(d, fmt.Sprintf("%s   %d / 3", errands[g.rescueCat()].name, a.count), 520, 140, 18, ivory)
		for i := range 3 {
			c := muted
			if a.life > i {
				c = core.RGB(0xff736d)
			}
			heart(d, float32(653+i*45), 141, .67, c)
		}
		if a.following {
			hint = "带小猫回到救生圈 · 避开红色水圈"
		}
		if !a.following && a.at.distance(a.target) <= 41 {
			hint = s.controlText("按 E 呼唤小猫", "点按呼唤")
		}
	}
	if a.notice > 0 && !(a.mode == crab && (a.stage == 1 || a.stage == 2 || a.stage == 4)) {
		hint = s.inputHint(a.note)
	}
	if touch && !a.paused && !a.finished {
		panel(d, 418, 500, 460, 46, 23, dusk)
		label(d, hint, 648, 523, 22, ivory)
		return
	}
	w := float32(64 + 18*len([]rune(hint)))
	panel(d, 648-w/2, 623, w, 42, 21, dusk)
	label(d, hint, 648, 644, 17, ivory)
	enamel(d, 458, 709, 380, 84, 32)
	for i, skill := range skills {
		x := float32(516 + i*88)
		title := skill.name
		if i == 2 {
			title = [...]string{"回正", "扑击", "猫拳", "呼唤"}[a.mode]
		}
		if i == 2 && a.mode == crab && a.stage == 3 {
			pulse := float32(math.Sin(float64(a.charge) * .26))
			halo(d, x, 729, 64, 64, core.RGBA(0x46ffc9, .63+.17*pulse))
			ring(d, x, 729, 42+2*pulse, 3, moon)
			title = "连击"
		}
		medal(d, x, 729, 36, skill.dark, nightInk)
		if i == 2 && (a.mode == crab || a.mode == chase) {
			paw(d, x, 728, 1.06, ivory)
		} else {
			s.illustration(d, i, x, 729, 57)
		}
		if i == 1 {
			cooldown(d, x, 729, g.cool, g.dashDelay())
		}
		if i == 2 && a.reload > 0 {
			cooldown(d, x, 729, a.reload, 37)
		}
		if i == 3 {
			cooldown(d, x, 729, g.heal, healCooldown)
		}
		bevel(d, x+7, 687, 39, 20, 7, ivory, gold)
		label(d, skill.shortcut, x+26, 697, 13, cocoa)
		label(d, title, x, 774, 15, ivory)
	}
	if a.finished || a.paused {
		d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
		enamel(d, 300, 166, 696, 480, 33)
		age := g.uiTick - g.opened
		iconSize := float32(153)
		if a.finished && age < 24 {
			iconSize *= 1 - .33*float32(math.Pow(1-float64(age)/24, 3))
		}
		s.sprite(d, spec.art, 648, 255, iconSize)
		heading, summary, button, extra := "挑战暂停", spec.goal, "继续  Enter", "重新开始  R"
		if a.finished {
			button, extra = "再来一次  Enter", "我的小院  H"
			heading = "再试一次"
			summary = fmt.Sprintf("用时 %s    ·    %s", clockText(a.spent()), spec.goal)
			if a.won {
				heading = "挑战成功"
				for i := range 42 {
					u := float64(age-i%12) / 72
					if u < 0 || u >= 1 {
						continue
					}
					side := float64(i%2*2 - 1)
					x := 648 + side*(306-192*u+float64(i%7)*49*u)
					y := 489 - (738+float64(i%5)*88)*u + 1200*u*u
					c := [...]core.Color{gold, moon, ivory, orange}[i%4]
					sparkle(d, float32(x), float32(y), float32((1-u)*(5+3*math.Sin(float64(i)+u*17))), c)
				}
				if a.record {
					heading = "新纪录！"
				}
				summary = fmt.Sprintf("%s   ·   用时 %s   ·   爪印币 +%d", spec.name, clockText(a.spent()), a.payment)
				for i := 0; i < a.stars; i++ {
					u := min(1, max(0, float64(age-4-i*6)/11))
					if u > 0 {
						sparkle(d, float32(648+(i*2-a.stars+1)*25), 312, float32(11*u+5*math.Sin(math.Pi*u)), gold)
					}
				}
			} else if a.remaining() == 0 {
				heading = "时间到"
			} else if a.mode == rescue && a.life <= 0 {
				heading = "小猫受惊了"
			} else {
				heading = "体力耗尽"
			}
		}
		label(d, heading, 648, 363, 34, gold)
		label(d, summary, 648, 423, 20, ivory)
		s.gameButton(d, "活动  F", 431, 512, 160, false)
		s.gameButton(d, button, 648, 512, 246, true)
		s.gameButton(d, "返回岛上", 865, 512, 160, false)
		s.gameButton(d, extra, 648, 578, 216, false)
	}
}
func (s *scene) yardHUD(d *core.Drawing, g *game) {
	a := g.play
	enamel(d, 34, 30, 309, 79, 24)
	title := "我的小院"
	if a.indoor {
		title = "薄荷小屋"
	}
	leftText(d, title, 61, 69, 24, ivory)
	pawCoin(d, 226, 69)
	label(d, fmt.Sprint(g.Coins), 279, 69, 19, gold)
	if !a.editing {
		enamel(d, 1017, 141, 246, 344, 24)
		s.gameButton(d, "K   咖啡馆", 1140, 517, 220, true)
		s.gameButton(d, "Y   温泉镇", 1140, 571, 220, false)
		for i, t := range g.homeLabels() {
			s.gameButton(d, t, 1140, 171+48*float32(i), 218, i == 0)
		}
		label(d, fmt.Sprintf("薄荷 %d   鱼 %d   餐点 %d", g.Herbs, g.Trout, g.Dishes), 1140, 455, 16, ivory)
		for i, text := range []string{"E   布置", "Q   休息", "F   活动", "H   回岛"} {
			s.gameButton(d, text, float32(399+i*166), 746, 156, i == 0)
		}
		s.gameButton(d, "回岛 H", 1204, 71, 106, false)
	} else {
		s.gameButton(d, "完成 H", 1204, 71, 106, true)
		enamel(d, 863, 128, 401, 567, 28)
		leftText(d, title+"布置", 897, 168, 23, ivory)
		label(d, fmt.Sprintf("位置  %d / %d", a.slot+1, len(spots)), 1176, 168, 16, gold)
		for i, f := range furnishings[1:7] {
			x, y := float32(950+i%3*114), float32(260+i/3*114)
			bevel(d, x-51, y-51, 102, 102, 15, paper, ivory)
			if a.choice == i+1 {
				rim(d, x-54, y-54, 108, 108, 18, 4, honey)
			}
			s.sprite(d, f.model, x, y-10, 81)
			label(d, f.name, x, y+35, 14, cocoa)
		}
		f := furnishings[a.choice]
		for i, other := range furnishings[7:] {
			x := float32(950 + i*114)
			bevel(d, x-51, 430, 102, 65, 13, paper, ivory)
			if a.choice == 7+i {
				rim(d, x-54, 427, 108, 71, 14, 3, gold)
			}
			s.sprite(d, other.model, x, 451, 49)
			label(d, other.name, x, 482, 13, cocoa)
		}
		p := g.itemPlacement(a.slot)
		s.gameButton(d, "R  旋转", 817, 744, 137, false)
		s.gameButton(d, "T  "+dyes[p.Dye], 965, 744, 137, true)
		panel(d, 373, 46, 488, 51, 21, dusk)
		label(d, s.controlText("拖动或 WASD 移动  ·  E 确认  ·  H 退出", "拖动家具，点按确认摆放"), 617, 71, 17, ivory)
		action := "确认摆放"
		detail := "已拥有 · 可重复摆放"
		if f.price > 0 && !g.Owned[a.choice] {
			action = fmt.Sprintf("购买并摆放   %d", f.price)
			detail = "解锁后可重复摆放"
		}
		if a.choice == 0 {
			action = "收起"
			detail = "摆件保留在小院"
		}
		label(d, detail, 1064, 526, 16, moon)
		s.gameButton(d, action, 1064, 588, 284, true)
		s.gameButton(d, "收起当前摆件", 1064, 653, 230, false)
		enamel(d, 189, 705, 538, 76, 25)
		s.gameButton(d, fmt.Sprintf("Z   换页  %d / %d", 1+a.slot/slotsPerPage, len(spots)/slotsPerPage), 1153, 744, 194, false)
		for j := range slotsPerPage {
			i := a.slot/slotsPerPage*slotsPerPage + j
			x := float32(243 + j*86)
			selected := i == a.slot
			if selected {
				disk(d, x, 744, 28, gold)
			} else {
				disk(d, x, 744, 26, ivory)
			}
			id := g.decorSlots()[i]
			if id > 0 && id < len(furnishings) {
				s.sprite(d, furnishings[id].model, x, 744, 45)
			} else {
				label(d, strconv.Itoa(i+1), x, 744, 18, cocoa)
			}
		}
	}
	if a.notice > 0 {
		panel(d, 288, 624, 340, 49, 23, dusk)
		label(d, s.inputHint(a.note), 458, 648, 18, gold)
	}
}
