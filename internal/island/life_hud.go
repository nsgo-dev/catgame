package island

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/core"
	"math"
)

func (s *scene) journalLife(d *core.Drawing, g *game) {
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	enamel(d, 93, 60, 1110, 690, 33)
	s.sprite(d, "catKeeper", 167, 112, 93)
	leftText(d, "猫生手账", 224, 111, 32, ivory)
	leftText(d, talents[g.talent()], 418, 114, 18, moon)
	s.gameButton(d, "I    成长手册", 773, 113, 195, false)
	stitched(d, 905, 90, 163, 49)
	pawCoin(d, 940, 114)
	label(d, fmt.Sprint(g.Coins), 1006, 114, 20, gold)
	closeButton(d, 1148, 111)
	if g.friends {
		label(d, "伙伴邀约", 648, 205, 28, gold)
		for i, q := range errands {
			x := float32(346 + 302*i)
			bevel(d, x-140, 248, 280, 350, 25, ivory, core.RGB(0xf2d5a9))
			disk(d, x, 349, 79, core.RGB(0xffdc98))
			d.DrawImageFrom(s.assets["friends"], float32(i*224), 0, 224, 224, x-93, 258, 186, 186)
			label(d, q.name, x, 454, 23, cocoa)
			for j := range 10 {
				c := core.RGB(0xbfa57f)
				if j < g.Bond[i] {
					c = core.RGB(0xe34c52)
				}
				gem(d, x+float32(j)*19-85, 495, 7, c)
			}
			title := "去找它"
			if g.Bond[i] >= 2 {
				title = "邀请同行"
			}
			if i == g.friendID() {
				title = "送它回家"
			}
			s.gameButton(d, fmt.Sprintf("%d    %s", i+1, title), x, 549, 199, i == g.friendID())
		}
		label(d, s.controlText("靠近后按 T 互动  ·  好感 2 可邀请  ·  同行时按 P 玩毛线球", "靠近后点动作互动  ·  好感 2 可邀请  ·  同行时可玩球"), 648, 660, 19, ivory)
		label(d, s.controlText("Esc   回到手账", "关闭返回手账"), 648, 704, 16, moon)
		return
	}
	for i, p := range pages {
		x, y := float32(140+i%4*258), float32(178+i/4*160)
		tone := []uint32{0x327967, 0x377f8c, 0x83619e, 0x9e6941, 0x396444, 0x5c4883, 0x215687, 0x196b81, 0x853854, 0xb3517b, 0xa94839, 0x387b99}[i]
		bevel(d, x, y, 244, 145, 20, core.RGB(tone), nightInk)
		d.Save().BeginPath().RoundRect(x, y, 244, 145, 20).Clip()
		halo(d, x+62, y+68, 114, 108, core.RGBA(0xffeab8, .44))
		for j := range 5 {
			sparkle(d, x+float32((i*17+j*73)%219)+12, y+float32(14+(i*73+j*51)%83), 3, brass)
		}
		s.sprite(d, p.art, x+58, y+61, 103)
		d.Restore()
		label(d, p.title, x+171, y+52, 20, ivory)
		detail := [...]string{"翻墙探路", "潜行扑击", "结伴同行", "家园经营", "晶石机关", "矿车解谜", "限氧探险", "寻访星鲸", "节拍挑战", "接花瓣", "摆摊送餐", "堆雪人"}[i]
		if i >= 4 && g.Trips[i-4] > 0 {
			detail = fmt.Sprintf("完成 %d 次", g.Trips[i-4])
		}
		if i == 0 && g.SecretRoof {
			detail = "秘径已发现"
		}
		if i == 1 {
			detail = fmt.Sprintf("捕获 %d 次", g.Hunts[0]+g.Hunts[1]+g.Hunts[2])
		}
		if i == 2 && g.friendID() >= 0 {
			detail = errands[g.friendID()].name + " 同行"
		}
		label(d, detail, x+171, y+83, 15, moon)
		if i == 8+int(g.Tide%4) {
			detail = "当期节庆   +10"
		} else {
			detail = []string{"岛屿生活", "奇境远征", "四季庆典"}[i/4]
		}
		panel(d, x+10, y+109, 224, 28, 12, core.RGBA(0x101929, .42))
		label(d, detail, x+122, y+123, 14, gold)
		if g.page == i {
			rim(d, x-4, y-4, 252, 153, 24, 3, gold)
			gem(d, x+122, y-3, 8, honey)
		}
	}
	leftText(d, s.inputHint(pages[g.page].tip), 151, 697, 19, ivory)
	s.gameButton(d, "N   岛上奇遇", 635, 697, 193, false)
	s.gameButton(d, "K   猫爪咖啡馆", 854, 697, 202, false)
	s.gameButton(d, "Y   山茶温泉镇", 1066, 697, 201, true)
}
func (s *scene) actionWheel(d *core.Drawing, g *game) {
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	disk(d, 648, 398, 282, core.RGBA(0x142d3e, .88))
	ring(d, 648, 398, 281, 2, brass)
	ring(d, 648, 398, 164, 2, brass)
	for i, text := range actions {
		a := float64(i) * 2 * math.Pi / float64(len(actions))
		x, y := 648+float32(218*math.Sin(a)), 398-float32(218*math.Cos(a))
		bg, fg := oceanInk, ivory
		if i == g.gesture {
			bg, fg = gold, cocoa
		}
		disk(d, x, y, 47, bg)
		ring(d, x, y, 47, 2, brass)
		if i < 9 {
			label(d, fmt.Sprint(i+1), x, y-18, 15, fg)
		} else {
			paw(d, x, y-18, .4, fg)
		}
		label(d, text, x, y+10, 18, fg)
	}
	s.portrait(d, g.catIndex(), 648, 361, 76)
	ring(d, 648, 361, 77, 3, gold)
	label(d, actions[g.gesture], 648, 478, 25, gold)
	panel(d, 430, 709, 436, 49, 23, oceanInk)
	label(d, s.controlText("指向动作松开 T  ·  或点选  ·  Esc 取消", "点选动作，轻触空白处取消"), 648, 733, 17, paper)
}
func (s *scene) lifeHUD(d *core.Drawing, g *game) {
	panel(d, 201, 191, 141, 38, 19, dusk)
	label(d, "I  "+seasons[g.season()]+" · 成长手册", 271, 210, 15, gold)
	if g.lesson > 0 {
		panel(d, 32, 350, 324, 42, 20, dusk)
		label(d, lessonTips[g.lesson-1], 194, 371, 15, gold)
	}
	panel(d, 195, 151, 117, 31, 15, dusk)
	label(d, "心情 · "+feelings[g.mood()], 254, 166, 15, gold)
	if g.IslandEvent != 0 {
		enamel(d, 32, 265, 298, 70, 19)
		leftText(d, "N   "+incidents[g.IslandEvent-1].name, 51, 287, 16, gold)
		leftText(d, g.eventTip(), 51, 314, 14, ivory)
	}
	enamel(d, 1014, 591, 256, 53, 18)
	paw(d, 1039, 617, .49, gold)
	label(d, "L  猫生手账", 1103, 617, 17, ivory)
	panel(d, 1162, 602, 1, 30, 0, brass)
	label(d, "T  动作", 1216, 617, 17, gold)
	if id := g.friendID(); id >= 0 {
		panel(d, 34, 191, 161, 38, 19, dusk)
		d.DrawImageFrom(s.assets["friends"], float32(id*224), 0, 224, 224, 34, 189, 40, 40)
		leftText(d, errands[id].name+"  P 玩球", 79, 210, 15, paper)
	}
	if g.stalking {
		enamel(d, 491, 549, 314, 56, 20)
		label(d, "潜行中 · 松开 R 扑击", 648, 567, 17, ivory)
		panel(d, 516, 586, 264, 7, 3, nightInk)
		panel(d, 516, 586, 264*float32(g.chargeTicks)/60, 7, 3, jade)
	} else if _, v := g.nearby(); v != "" && g.soaring == 0 && !g.jump.air {
		panel(d, 474, 565, 348, 43, 20, dusk)
		label(d, "G   "+v, 648, 586, 17, gold)
	} else if g.Pos.distance(critters[0].at) < 102 {
		panel(d, 506, 565, 284, 43, 20, dusk)
		label(d, "按住 R 潜行 · 松开扑击", 648, 586, 17, ivory)
	}
}
func (s *scene) tripHUD(d *core.Drawing, g *game) {
	a := g.play
	p := pages[a.page]
	goal, n, total := a.goal()
	enamel(d, 30, 27, 321, 98, 24)
	s.sprite(d, p.art, 82, 74, 87)
	leftText(d, p.title, 136, 57, 23, ivory)
	healthBar(d, 135, 79, 186, g.hp(), g.maxHP())
	enamel(d, 425, 30, 446, 79, 23)
	label(d, s.inputHint(goal), 648, 55, 19, ivory)
	for j := range total {
		c := brass
		if j < n {
			c = jade
		}
		gem(d, 648+(float32(j)-float32(total-1)/2)*23, 85, 8, c)
	}
	enamel(d, 935, 32, 171, 60, 22)
	label(d, clockText(a.remaining()), 1021, 62, 23, gold)
	if !s.touch {
		s.gameButton(d, "Esc  暂停", 1189, 62, 136, false)
	}
	if a.page == fireworks {
		enamel(d, 388, 595, 520, 71, 26)
		panel(d, 427, 624, 442, 12, 6, nightInk)
		panel(d, 650, 617, 156, 26, 13, honey)
		x := 427 + 442*float32(a.beat())
		disk(d, x, 630, 16, ivory)
		disk(d, x, 630, 8, jade)
	}
	if a.notice > 0 && !a.finished {
		panel(d, 432, 521, 432, 50, 20, dusk)
		label(d, s.inputHint(a.note), 648, 546, 18, ivory)
	}
	if !a.finished && !a.paused {
		if s.touch {
			return
		}
		hint := "WASD  移动     空格  跳跃     Shift  冲刺     L  手账"
		if a.page == sail {
			hint = "WASD  掌舵      Shift  加速      E  呼唤      L  手账"
		}
		if a.page == fireworks {
			hint = "E  点燃烟花      L  手账"
		}
		if a.page == market || a.stage == 2 {
			hint = "WASD  移动      E  互动      Shift  冲刺      L  手账"
		}
		panel(d, 362, 714, 572, 55, 24, dusk)
		label(d, hint, 648, 742, 18, ivory)
		return
	}
	d.SetFillColor(mapShade).FillRect(0, 0, 1296, 810)
	enamel(d, 304, 218, 688, 349, 35)
	title, detail, button := "暂停中", p.title, "继续"
	if a.finished {
		title, detail, button = "再来一次吧", fmt.Sprintf("%s    %d / %d", p.title, n, total), "再试一次"
		if a.won {
			title = "挑战成功"
			detail = fmt.Sprintf("%s   ·   爪印币 +%d", p.title, a.payment)
			button = "再玩一次"
		}
	}
	s.sprite(d, p.art, 648, 281, 106)
	label(d, title, 648, 355, 31, gold)
	label(d, detail, 648, 406, 20, ivory)
	s.gameButton(d, "L   手账", 446, 484, 171, false)
	s.gameButton(d, button, 648, 484, 184, true)
	s.gameButton(d, "回到主岛", 850, 484, 171, false)
}
