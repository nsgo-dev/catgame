package island

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
)

func (s *scene) townHUD(d *core.Drawing, g *game) {
	a := g.play
	if a.cafe {
		s.cafeHUD(d, g)
		return
	}
	enamel(d, 36, 30, 313, 91, 24)
	s.sprite(d, "catInn", 91, 74, 96)
	leftText(d, "山茶温泉镇", 149, 62, 24, ivory)
	caption := fmt.Sprintf("泉灯物语   %d / %d", g.SpringsStory, len(story))
	leftText(d, caption, 149, 93, 16, gold)
	if !s.touch {
		s.gameButton(d, "Esc   回岛", 1183, 68, 157, false)
	}
	enamel(d, 1013, 133, 246, 321, 24)
	target := g.storyTarget()
	for i, stop := range district {
		y := float32(173 + i*60)
		fg := ivory
		if target == i {
			fg = gold
			panel(d, 1024, y-26, 224, 53, 17, core.RGBA(0xffbf4a, .19))
		}
		s.sprite(d, stop.art, 1057, y, 53)
		leftText(d, stop.name, 1093, y, 16, fg)
		v := direction(a.at, stop.at)
		if stop.at.distance(a.at) < 41 {
			checkmark(d, 1222, y)
		} else {
			d.Save().Translate(1222, y).Rotate(float32(math.Atan2(v.X, -v.Y) - g.yaw))
			d.SetFillColor(fg).BeginPath().MoveTo(0, -12).LineTo(9, 9).LineTo(0, 5).LineTo(-9, 9).ClosePath().Fill().Restore()
		}
	}
	if target >= 0 {
		enamel(d, 435, 39, 426, 58, 24)
		label(d, story[g.SpringsStory].task, 648, 68, 20, gold)
	} else {
		enamel(d, 452, 39, 392, 58, 24)
		label(d, "泉灯物语  ·  万家灯火", 648, 68, 20, gold)
	}
	hint := "WASD  漫步     Shift  冲刺     L  手账"
	if id := a.closestStop(); id >= 0 {
		hint = "E   " + district[id].verb
	}
	if a.bath > 0 {
		hint = "浸泡中 · 温泉疗愈"
	}
	if !s.touch || a.bath > 0 {
		s.gameButton(d, hint, 648, 740, 438, a.closestStop() >= 0)
	}
	if a.notice > 0 {
		panel(d, 326, 626, 644, 54, 24, dusk)
		label(d, s.inputHint(a.note), 648, 654, 18, ivory)
	}
}

func (s *scene) cafeHUD(d *core.Drawing, g *game) {
	a := g.play
	enamel(d, 38, 30, 346, 90, 26)
	s.sprite(d, "catLatte", 94, 72, 80)
	leftText(d, "猫爪咖啡馆", 148, 61, 24, ivory)
	leftText(d, fmt.Sprintf("已售 %d  ·  连续出餐 %d", g.TeaOrders, g.TeaStreak), 148, 93, 16, gold)
	enamel(d, 797, 37, 234, 60, 23)
	pawCoin(d, 839, 66)
	leftText(d, fmt.Sprint(g.Coins), 871, 66, 20, gold)
	s.gameButton(d, "Esc   歇业", 1160, 68, 162, false)
	i := g.customer()
	guest := locals[i]
	m := g.Neighbors[i]
	enamel(d, 757, 122, 488, 626, 32)
	leftText(d, guest.name+"   ·   "+guest.job, 796, 166, 21, ivory)
	label(d, fmt.Sprintf("信赖 %+d", m.Trust), 1152, 166, 16, gold)
	line := guest.hello
	if m.Last != "" {
		line = "还记得「" + m.Last + "」吗？"
	}
	leftText(d, line, 796, 207, 16, moon)
	bevel(d, 787, 239, 425, 162, 22, paper, core.RGB(0xf2d49f))
	order := drinks[g.orderID()]
	s.sprite(d, order.art, 873, 318, 149)
	leftText(d, order.name, 963, 290, 23, cocoa)
	var names []string
	for j, v := range ingredients {
		if order.mask&(1<<j) != 0 {
			names = append(names, v)
		}
	}
	leftText(d, strings.Join(names, " + "), 963, 344, 16, cocoa)
	if a.brewing == 0 {
		leftText(d, "选配料", 796, 447, 18, ivory)
		label(d, "自家莓果或薄荷优先使用  +4", 1090, 447, 14, gold)
		for j, v := range ingredients {
			x := float32(834 + j*110)
			s.gameButton(d, fmt.Sprintf("%d  %s", j+1, v), x, 515, 101, a.ingredients&(1<<j) != 0)
		}
		label(d, "开始后，在光点进入色带时出餐", 1000, 593, 16, moon)
		s.gameButton(d, "E    开始制作", 1000, 670, 384, true)
	} else {
		label(d, "金色区间出餐 · 绿色火候最佳", 1000, 465, 18, ivory)
		panel(d, 801, 530, 398, 18, 9, nightInk)
		panel(d, 944, 530, 192, 18, 9, honey)
		panel(d, 1010, 526, 60, 26, 10, jade)
		disk(d, 801+398*float32(a.brewing)/114, 539, 12, paper)
		s.gameButton(d, "E    出餐", 1000, 670, 384, true)
	}
	if a.notice > 0 {
		panel(d, 42, 663, 683, 56, 23, dusk)
		label(d, s.inputHint(a.note), 383, 692, 18, ivory)
	}
}

func (s *scene) townCanvas(d *core.Drawing, g *game) {
	a := g.play
	d.SetFillColor(core.RGB(0x486e62)).FillRect(0, 0, 1296, 810)
	if a.cafe {
		panel(d, 70, 179, 600, 436, 34, paper)
		s.sprite(d, drinks[g.orderID()].art, 364, 385, 320)
		return
	}
	panel(d, 0, 345, 1296, 120, 0, core.RGB(0x397f95))
	panel(d, 583, 337, 130, 136, 9, honey)
	for _, p := range district {
		s.sprite(d, p.art, 648+float32(p.at.X)*1.68, 405+float32(p.at.Y)*1.68, 116)
	}
	s.face(d, g.catIndex(), 648+float32(a.at.X)*1.68, 405+float32(a.at.Y)*1.68, 76)
}
