package island

import (
	"fmt"
	"math"
)

type townSave struct {
	SpringsStory                                   int
	TeaOrders, PerfectTea, TeaStreak               int
	Served                                         [3]int
	Neighbors                                      [3]memory
	IslandEvent, EventStep, EventOwner, Encounters int
	EventAfter                                     uint64
	Arrangement                                    [2][len(spots)]placement
}

type memory struct {
	Trust, Pranks, Favors int
	Last                  string
}

type townVisit struct {
	cafe                            bool
	brewing, ingredients, toastTime int
	cafeView                        orbit
	cafeAt, cafeFacing              point
	bath                            int
	draft                           placement
}

const (
	frontDesk = iota
	koiPond
	teaShop
	hotBath
	lanternCourt
)

var district = [...]struct {
	name, verb, art string
	at              point
}{
	{"山茶旅馆", "和千穗交谈", "catInn", point{0, -165}},
	{"锦鲤池", "投喂锦鲤", "catKoi", point{108, -51}},
	{"猫爪咖啡馆", "进店营业", "catLatte", point{109, 113}},
	{"露天风吕", "泡温泉", "catBath", point{-113, -113}},
	{"祈愿庭", "许愿", "catCharm", point{-106, 117}},
}
var story = [...]struct {
	station    int
	task, line string
}{
	{frontDesk, "拜访旅馆老板千穗", "千穗 · 泉灯熄了，去找衔着灯芯的锦鲤吧。"},
	{koiPond, "去溪边喂锦鲤", "锦鲤吐出了灯芯！给守灯人做份点心吧。"},
	{teaShop, "在咖啡馆完成一份订单", "守灯人 · 灯芯要用温泉的热气唤醒。"},
	{hotBath, "泡一次露天温泉", "灯芯亮了，趁着余温去祈愿庭点灯。"},
	{lanternCourt, "点亮祈愿庭的泉灯", "泉灯重燃 · 旅馆为你留了一盏归家的灯。爪印币 +60"},
}

func (g *game) enterTown() {
	g.book, g.friends = false, false
	g.startArena(yard)
	a := g.play
	a.mode = springs
	a.at = point{0, 156}
	g.dir = point{0, -1}
	g.orbit = orbit{pitch: .61, distance: 12.8}
	g.sound(startCue)
}
func (g *game) storyTarget() int {
	if g.SpringsStory >= len(story) {
		return -1
	}
	return story[g.SpringsStory].station
}
func (g *game) advanceStory(place int) bool {
	if place != g.storyTarget() {
		return false
	}
	g.play.tell(story[g.SpringsStory].line)
	g.play.notice = 260
	g.SpringsStory++
	g.action(checkpointCue)
	if g.SpringsStory == len(story) {
		g.Coins += 60
		g.action(saveCue)
	}
	return true
}
func (a *arena) closestStop() int {
	for i, s := range district {
		if a.at.distance(s.at) < 41 {
			return i
		}
	}
	return -1
}
func (g *game) townKey(k string) {
	a := g.play
	if k == "escape" || k == "y" || k == "l" {
		g.leaveArena()
		g.book = k == "l"
		return
	}
	if a.bath > 0 {
		return
	}
	switch k {
	case "shift":
		if g.cool == 0 {
			g.dash = 11
			g.cool = 50
			g.action(dashCue)
		}
	case "space":
		g.jump.buffer = 7
	case "e", "enter", "g":
		at := a.closestStop()
		if at < 0 {
			a.tell("靠近灯笼标记，按 E 互动")
			return
		}
		if g.jump.air {
			return
		}
		switch at {
		case teaShop:
			g.openCafe()
			return
		case hotBath:
			a.bath = 178
			a.at = district[hotBath].at
			g.dash = 0
			g.Injury = 0
			g.Needs[1], g.Needs[2] = 0, 0
			g.dir = point{0, 1}
			g.sound(splashCue)
			a.tell("泉水暖暖的 · 恢复全部生命")
			return
		case frontDesk:
			a.tell("千穗 · 晚风有点凉，泡过汤再走吧。")
			g.sound(callCue)
		case koiPond:
			g.record(7)
			g.sound(splashCue)
			a.tell("锦鲤涌上水面，抢着吃鱼粮。")
			a.toastTime = 176
		case lanternCourt:
			g.action(saveCue)
			a.tell("愿你和伙伴一路平安。")
		}
		g.advanceStory(at)
	}
}
func townWalkable(p point) bool {
	if math.Abs(p.X) > 185 || math.Abs(p.Y) > 193 {
		return false
	}
	if math.Abs(p.Y) < 37 && math.Abs(p.X) > 30 {
		return false
	}
	if p.Y < -177 && math.Abs(p.X) < 77 {
		return false
	}
	if p.X > 133 && p.Y > 66 {
		return false
	}
	if p.X < -133 && p.Y > 66 {
		return false
	}
	return true
}
func (g *game) stepTown(dx, dy float64) {
	a := g.play
	a.toastTime = max(0, a.toastTime-1)
	if a.bath > 0 {
		a.bath--
		if a.bath == 0 {
			g.action(healCue)
			g.advanceStory(hotBath)
			a.at = a.at.offset(0, 36)
		}
		return
	}
	v := direction(point{}, point{dx, dy})
	speed := 1.78
	if g.dash > 0 {
		speed = 3.95
		v = g.dir
		g.dash--
	}
	takeoff := g.jump.launch()
	if takeoff {
		g.action(jumpCue)
	}
	v = g.jump.steer(v, takeoff)
	g.jump.integrate(0, 0)
	start := a.at
	for _, d := range []point{{v.X * speed, 0}, {0, v.Y * speed}} {
		p := a.at.offset(d.X, d.Y)
		if townWalkable(p) {
			a.at = p
		}
	}
	n := start.distance(a.at)
	g.moving = n > .001
	if g.moving {
		g.dir = direction(point{}, v)
	}
	g.gait.advance(n, g.jump.air)
}

var drinks = [...]struct {
	name, art string
	mask      int
}{
	{"猫爪拿铁", "catLatte", 3}, {"莓果松饼", "catCake", 6}, {"薄荷冰茶", "catCup", 9}, {"莓果薄荷奶", "catBerries", 14},
}
var ingredients = [...]string{"茶底", "鲜奶", "莓果", "薄荷"}

func (g *game) customer() int { return g.TeaOrders % len(locals) }
func (g *game) orderID() int {
	if g.storyTarget() == teaShop && g.play.mode == springs {
		return 1
	}
	i := g.customer()
	if g.Served[i]%3 != 2 {
		return locals[i].favorite
	}
	return 3
}
func (g *game) openCafe() {
	a := g.play
	a.cafe = true
	a.cafeView = g.orbit
	a.cafeAt = a.at
	a.cafeFacing = g.dir
	a.at = point{-22, 20}
	a.notice = 0
	a.brewing = 0
	a.ingredients = 0
	g.orbit = orbit{pitch: .42, distance: 10.8}
	g.dir = point{0, 1}
	g.jump = jumpState{}
	g.resetMotion()
	g.sound(startCue)
}
func (g *game) cafeKey(k string) {
	a := g.play
	if k == "k" || k == "escape" {
		a.cafe = false
		a.at = a.cafeAt
		g.dir = a.cafeFacing
		g.orbit = a.cafeView
		a.notice = 0
		g.resetMotion()
		return
	}
	if a.brewing == 0 && len(k) == 1 && k[0] >= '1' && k[0] <= '4' {
		a.ingredients ^= 1 << int(k[0]-'1')
		g.sound(placeCue)
		return
	}
	if k != "e" && k != "enter" && k != "space" {
		return
	}
	if a.brewing == 0 {
		if a.ingredients != drinks[g.orderID()].mask {
			a.tell("配料不对 · 再点一次可取消")
			g.sound(blockCue)
			return
		}
		a.brewing = 1
		g.sound(chargeCue)
		return
	}
	time := a.brewing
	a.brewing = 0
	if time < 41 || time > 96 {
		g.TeaStreak = 0
		a.tell("火候差了一点 · 按 E 重做")
		g.sound(blockCue)
		return
	}
	i := g.customer()
	mem := &g.Neighbors[i]
	bonus := 0
	if time >= 60 && time <= 77 {
		g.PerfectTea++
		bonus = 8
	}
	if a.ingredients&8 != 0 && g.Herbs > 0 {
		g.Herbs--
		bonus += 4
	}
	if a.ingredients&4 != 0 && g.Berries > 0 {
		g.Berries--
		bonus += 4
	}
	g.TeaStreak++
	g.TeaOrders++
	g.Served[i]++
	a.ingredients = 0
	pay := 10 + bonus + min(5, g.TeaStreak) + max(0, mem.Trust)
	g.Coins += pay
	g.remember(i, "咖啡馆招待", 1)
	praise := "谢谢招待"
	if time >= 60 && time <= 77 {
		praise = "火候完美"
	}
	a.tell(fmt.Sprintf("%s · %s   爪印币 +%d", locals[i].name, praise, pay))
	a.notice = 130
	g.action(catchCue)
	if a.mode == springs && g.advanceStory(teaShop) {
		a.note += fmt.Sprintf("  +%d", pay)
	}
}
func (g *game) stepCafe() {
	a := g.play
	if a.brewing > 0 {
		a.brewing++
		if a.brewing > 114 {
			a.brewing = 0
			g.TeaStreak = 0
			a.tell("煮过头了 · 按 E 重新制作")
			g.sound(blockCue)
		}
	}
}
