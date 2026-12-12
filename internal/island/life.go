package island

import (
	"fmt"
	"math"
)

// Only permanent unlocks and completed activities belong in the island save.
type lifeSave struct {
	seasonsSave
	townSave
	Bond                                            [3]int
	Buddy                                           int
	Hunts                                           [3]int
	Trips                                           [8]int
	RoomDecor                                       [len(spots)]int
	Herbs, Dishes, GardenTime, MintReady, FishReady int
	SecretRoof                                      bool
}

type resident struct {
	at, dir    point
	walking    bool
	pet, alarm int
}

type trailMark struct {
	at   point
	time int
}

type lifeState struct {
	seasonsState
	interested                                 bool
	perky                                      int
	book, friends, wheel, heldWheel            bool
	page, gesture, performing, idle, affection int
	pal, toy                                   point
	palGait                                    gait
	fetch, reply                               int
	people                                     [3]resident
	fallen                                     [4]int
	hidden                                     bool
	stalking, holding                          bool
	chargeTicks, leapTicks, leapLength, quarry int
	prey                                       [3]point
	respawn                                    [3]int
	marks                                      [18]trailMark
	splashed                                   int
	perch, soaring, duration                   int
	from, destination                          point
	fromHeight, height                         float64
}

var antics = [...]struct {
	at          point
	model, verb string
}{
	{point{979, 710}, "catCup", "推倒茶杯"},
	{point{938, 740}, "catPot", "拨翻花盆"},
	{point{1010, 743}, "catBox", "躲进纸箱"},
	{point{959, 768}, "catSnack", "偷吃烤鱼"},
}
var paths = [...][2]point{
	{{948, 612}, {1002, 690}}, {{872, 695}, {922, 756}}, {{1021, 716}, {977, 652}},
}
var critters = [...]struct {
	at          point
	model, name string
}{
	{point{975, 615}, "catMoth", "蓝蝶"}, {point{922, 587}, "catMouse", "田鼠"}, {point{1017, 571}, "catBug", "瓢虫"},
}
var pools = [...]point{{956, 700}, {1000, 760}, {930, 610}, {888, 726}, {988, 502}, {700, 280}, {388, 641}, {1315, 406}}
var actions = [...]string{"撒娇", "蹭蹭", "趴下", "翻肚皮", "踩奶", "炸毛", "舔爪", "伸懒腰", "打哈欠", "晒太阳", "追尾巴"}
var route = [...]struct {
	at     point
	height float64
	name   string
}{
	{point{}, 0, "地面"}, {point{837, 685}, 4.48, "树梢"}, {point{854, 674}, 1.08, "木栅栏"}, {point{879, 675}, 1.03, "矮墙"}, {point{898, 637}, 3.29, "屋顶"}, {point{914, 570}, 4.91, "树屋秘径"}, {point{941, 582}, 0, "林间草地"},
}
var talents = [...]string{"美食家 · 吃鱼多恢复 20 点生命", "好嗓门 · 远距离呼唤伙伴", "林地健将 · 攀爬更快，踏雪加速", "飞跃 · 空中可接冲刺", "亲和 · 互动双倍好感"}

func (g *game) talent() int {
	switch cats[g.catIndex()].ID {
	case "orange":
		return 0
	case "siamese":
		return 1
	case "maine":
		return 2
	case "bengal":
		return 3
	case "ragdoll":
		return 4
	}
	return g.catIndex() % len(talents)
}
func (g *game) friendID() int {
	if g.Buddy < 1 || g.Buddy > len(errands) {
		return -1
	}
	return g.Buddy - 1
}
func (g *game) greet(i int) {
	delta := 1
	if g.talent() == 4 {
		delta = 2
	}
	g.Bond[i] = min(10, g.Bond[i]+delta)
	g.reply = 96
	g.sound(callCue)
	g.say(fmt.Sprintf("%s  ·  好感 %d / 10", errands[i].name, g.Bond[i]))
}
func (g *game) makeFriend(i int) {
	g.book, g.friends = false, false
	if g.friendID() == i {
		g.Buddy = 0
		g.fetch = 0
		g.say(errands[i].name + " 回家休息了")
		return
	}
	if g.Bond[i] < 2 {
		g.Pos = g.landingNear(errands[i].cat.offset(0, 32))
		g.jump = jumpState{}
		g.resetMotion()
		g.dir = direction(g.Pos, errands[i].cat)
		g.say("靠近" + errands[i].name + " · 按 T 撒娇或蹭蹭，好感 2 可同行")
		return
	}
	g.Buddy = i + 1
	g.pal = g.landingNear(g.Pos.offset(-24, 9))
	g.fetch = 0
	g.action(callCue)
	g.say(errands[i].name + " 加入旅途 · 按 P 一起玩毛线球")
}
func (g *game) landingNear(p point) point {
	if g.isle.canWalk(p) {
		return p
	}
	for radius := 8.; radius < 90; radius += 8 {
		for j := range 16 {
			a := float64(j) * math.Pi / 8
			q := p.offset(radius*math.Sin(a), radius*math.Cos(a))
			if g.isle.canWalk(q) {
				return q
			}
		}
	}
	return sites[0].point
}
func (g *game) emote(i int) {
	g.wheel, g.heldWheel = false, false
	g.gesture, g.performing, g.idle = i, 148, 0
	g.action(callCue)
	g.say(actions[i])
	if i == 9 && g.islandWeather().kind != sunny {
		g.say("等放晴再晒太阳吧")
	}
	for j := range g.people {
		p := &g.people[j]
		if p.at.distance(g.Pos) < 49 {
			if i == 5 {
				p.alarm = 72
				p.pet = 0
				g.say("吓了一跳，居民往后躲开了")
			} else {
				p.pet = 130
				p.alarm = 0
				g.say("居民蹲下来摸了摸你")
			}
		}
	}
	radius := 55.
	if g.talent() == 1 {
		radius = 148
	}
	for j, e := range errands {
		if j == g.friendID() || g.Pos.distance(e.cat) < radius {
			g.reply = 100
			if i == 5 {
				g.say(e.name + " 吓得退了一步")
				return
			}
			if g.affection == 0 {
				g.greet(j)
				g.affection = 65
			} else {
				g.say(e.name + " 轻轻回应你")
			}
			return
		}
	}
}
func (g *game) nearby() (int, string) {
	if g.hidden {
		return 2, "钻出纸箱"
	}
	if g.perch != 0 {
		if g.perch < 0 {
			return -1, "跳回地面"
		}
		return -1, "跃向" + route[g.perch+1].name + "   空格 下地"
	}
	if g.IslandEvent != 0 && g.incidentAt().distance(g.Pos) < 30 {
		return 6, "回应奇遇"
	}
	d := 39.
	id := 0
	name := ""
	for i, a := range antics {
		if n := a.at.distance(g.Pos); n < d && g.fallen[i] == 0 {
			id, name, d = i+1, a.verb, n
		}
	}
	for _, obj := range g.isle.props {
		if obj.kind == "tree" && obj.distance(g.Pos) < d {
			name = "爬树"
			id = -1
			d = obj.distance(g.Pos)
		}
	}
	for i := 1; i <= 3; i++ {
		if n := route[i].at.distance(g.Pos); n < d {
			name = "登上" + route[i].name
			id = -1
			d = n
		}
	}
	if id == 0 {
		for i, p := range g.people {
			if g.Pos.distance(p.at) < 46 {
				return 7 + i, locals[i].name + " · 求摸摸"
			}
		}
	}
	return id, name
}
func (g *game) climb(down bool) {
	next := g.perch + 1
	dest := point{}
	h := 0.
	if down || g.perch < 0 {
		next = 0
		dest = g.landingNear(g.destination.offset(0, 30))
	} else if g.perch == 0 {
		nearest := 40.
		for _, obj := range g.isle.props {
			if obj.kind == "tree" && obj.distance(g.Pos) < nearest {
				nearest = obj.distance(g.Pos)
				next = -1
				dest = obj.offset(0, 14)
				h = 4.65 * (.8 + float64(int(obj.X*7+obj.Y*9)%43)/75)
				if obj.point == (point{828, 681}) {
					next = 1
				}
			}
		}
		for i := 1; i <= 3; i++ {
			if n := route[i].at.distance(g.Pos); n < nearest {
				next, nearest = i, n
			}
		}
	}
	if next > 0 {
		dest, h = route[next].at, route[next].height
	}
	if next == len(route)-1 {
		dest = g.landingNear(dest)
	}
	if g.perch == 0 {
		g.from, g.fromHeight = g.Pos, 0
	} else {
		g.from, g.fromHeight = g.destination, g.height
	}
	g.perch, g.destination, g.height = next, dest, h
	g.duration = 41
	if g.talent() == 2 {
		g.duration = 28
	}
	g.soaring = g.duration
	g.dir = direction(g.from, dest)
	g.jump = jumpState{}
	g.dash = 0
	g.action(jumpCue)
}
func (g *game) heightPath() (point, float64) {
	if g.perch == 0 && g.soaring == 0 {
		return g.Pos, 0
	}
	if g.soaring == 0 {
		return g.destination, g.height
	}
	t := 1 - float64(g.soaring)/float64(g.duration)
	p := g.from.along(direction(g.from, g.destination), g.from.distance(g.destination)*t)
	return p, g.fromHeight + (g.height-g.fromHeight)*t + 1.33*math.Sin(math.Pi*t)
}
func (g *game) mischief() {
	if g.hidden {
		g.hidden = false
		g.say("探出头来")
		return
	}
	id, _ := g.nearby()
	switch id {
	case -1:
		g.climb(false)
	case 0:
		g.say("靠近杯子、花盆、纸箱、烤鱼，或树干再按 G")
	case 6:
		g.resolveIncident()
	case 7, 8, 9:
		g.petBy(id - 7)
	case 3:
		g.hidden = true
		g.Pos = antics[2].at
		g.dash = 0
		g.say("躲好啦 · G 出来")
		for i := range g.people {
			g.people[i].alarm = 0
		}
	default:
		a := antics[id-1]
		g.dir = direction(g.Pos, a.at)
		g.fallen[id-1] = 620
		g.action(strikeCue)
		g.say(a.verb + " ！快躲进纸箱")
		if id == 4 {
			g.snack()
		}
		nearest := 0
		for i, p := range g.people {
			if p.at.distance(g.Pos) < g.people[nearest].at.distance(g.Pos) {
				nearest = i
			}
		}
		g.remember(nearest, a.verb, -1)
		g.people[nearest].alarm = 340
		g.people[nearest].pet = 0
	}
}
func (g *game) snack() {
	g.changeNeed(0, -30)
	heal := 25
	if g.talent() == 0 {
		heal += 20
	}
	g.Injury = max(0, g.Injury-heal)
	g.action(healCue)
}
func (g *game) releaseHunt() {
	g.stalking, g.holding = false, false
	d := 21. + float64(g.chargeTicks)*.91
	g.quarry = -1
	for i, p := range g.prey {
		if n := p.distance(g.Pos); n < d && g.respawn[i] == 0 {
			g.quarry, d = i, n
			g.dir = direction(g.Pos, p)
		}
	}
	g.leapTicks = 6 + g.chargeTicks/5
	g.leapLength = g.leapTicks
	g.chargeTicks = 0
	g.action(pounceCue)
}
func (g *game) huntHeight() float64 {
	if g.leapTicks == 0 {
		return 0
	}
	return .08 * float64(g.leapLength) * math.Sin(math.Pi*float64(g.leapTicks)/float64(g.leapLength))
}
func (g *game) stepLife(dx, dy float64) bool {
	g.affection = max(0, g.affection-1)
	g.reply = max(0, g.reply-1)
	for i := range g.fallen {
		g.fallen[i] = max(0, g.fallen[i]-1)
	}
	g.tend()
	g.walkVillage()
	g.watchIsland()
	g.followKit()
	for i, c := range critters {
		if g.respawn[i] > 0 {
			g.respawn[i]--
			continue
		}
		if g.leapTicks > 0 && g.quarry == i {
			continue
		}
		t := float64(g.tick) * (.022 + float64(i)*.006)
		p := c.at.offset(23*math.Sin(t), 15*math.Cos(t*.76))
		if !g.stalking && g.Pos.distance(p) < 36 {
			p = p.along(direction(g.Pos, p), 17)
		}
		g.prey[i] = g.landingNear(p)
	}
	if g.soaring > 0 {
		g.soaring--
		g.gait.advance(1.55, true)
		if g.soaring == 0 {
			if g.perch == len(route)-1 || g.perch == 0 {
				g.Pos = g.destination
				g.perch = 0
			}
			g.action(landCue)
			if g.perch == 5 && !g.SecretRoof {
				g.SecretRoof = true
				g.Coins += 35
				g.action(saveCue)
				g.say("发现树屋秘径 · 爪印币 +35")
			}
		}
		return true
	}
	if g.perch != 0 {
		if g.perch == 2 || g.perch == 3 {
			x := g.destination.X
			g.destination.X = min(898, max(837, x+1.14*dx))
			if g.destination.X >= 872 {
				g.perch = 3
			} else {
				g.perch = 2
			}
			g.gait.advance(math.Abs(x-g.destination.X), false)
			if dx != 0 {
				g.dir = direction(point{}, point{dx, 0})
			}
		}
		return true
	}
	if g.hidden {
		return true
	}
	if g.stalking && g.chargeTicks < 60 {
		g.chargeTicks++
		if g.chargeTicks == 60 {
			g.sound(chargeCue)
		}
	}
	if g.leapTicks > 0 {
		g.leapTicks--
		step := 3.9
		if g.quarry >= 0 {
			step = min(step, g.Pos.distance(g.prey[g.quarry]))
		}
		p := g.Pos.along(g.dir, step)
		if g.isle.support(p) <= g.huntHeight() {
			g.Pos = p
		}
		g.gait.advance(step, true)
		if i := g.quarry; i >= 0 && g.Pos.distance(g.prey[i]) < 17 {
			g.respawn[i] = 640
			g.Hunts[i]++
			bonus := 5
			if g.growth() == 100 && !g.StayingHome {
				bonus += 3
			}
			g.Coins += bonus
			g.leapTicks = 0
			g.action(catchCue)
			g.say(fmt.Sprintf("扑中%s · 爪印币 +%d", critters[i].name, bonus))
			g.lessonDone(2)
		} else if g.leapTicks == 0 {
			g.say("扑空啦 · 靠近后按住 R 蓄力")
		}
		if g.leapTicks == 0 {
			g.jump.height = g.isle.support(g.Pos)
		}
		return true
	}
	if dx != 0 || dy != 0 || g.jump.air || g.jump.buffer > 0 || g.dash > 0 || g.stalking {
		g.idle, g.performing = 0, 0
	} else {
		g.performing = max(0, g.performing-1)
		g.idle++
		if g.idle%460 == 300 {
			g.gesture = 4 + (g.idle/460)%7
			g.performing = 148
		}
		if g.performing == 1 && g.gesture == 9 && g.islandWeather().kind == sunny {
			g.Injury = max(0, g.Injury-5)
		}
	}
	w := g.islandWeather()
	if w.snow > .35 && g.moving && !g.jump.air && g.tick%6 == 0 {
		g.marks[g.tick/6%len(g.marks)] = trailMark{g.Pos, g.tick}
	}
	if w.rain > .25 && g.moving && !g.jump.air && g.tick > g.splashed+19 {
		for _, p := range pools {
			if p.distance(g.Pos) < 16 {
				g.splashed = g.tick
				g.action(splashCue)
				break
			}
		}
	}
	return false
}
func (g *game) walkVillage() {
	for i := range g.people {
		p := &g.people[i]
		clock := (g.Clock + i*330) % 18000
		work := clock < 4500 || clock >= 13500
		target := paths[i][0]
		if work {
			target = paths[i][1]
			if clock > 2000 && clock < 3200 {
				target = breaks[i]
			}
		}
		if p.at == (point{}) {
			p.at = paths[i][0]
			p.dir = point{0, 1}
		}
		speed := .39
		if p.alarm > 0 {
			p.alarm--
			if p.alarm >= 72 {
				target = g.Pos
				speed = 1.43
				if p.at.distance(g.Pos) < 17 {
					p.alarm = 0
					p.pet = 75
					g.say("被逮到了，罚摸头一次！")
					g.sound(callCue)
				}
			} else {
				target = p.at.along(direction(g.Pos, p.at), 18)
			}
		}
		if p.pet > 0 {
			p.pet--
			p.dir = direction(p.at, g.Pos)
			target = g.Pos
			speed = .94
		}
		p.walking = p.at.distance(target) > 1 && (p.pet == 0 || p.at.distance(target) > 18)
		if p.walking {
			p.dir = direction(p.at, target)
			p.at = g.walkAround(p.at, target, speed)
		}
	}
	id := g.friendID()
	if id < 0 {
		return
	}
	if g.pal == (point{}) || g.pal.distance(g.Pos) > 176 {
		g.pal = g.landingNear(g.Pos.offset(-25, 8))
		g.fetch = 0
	}
	target := g.Pos
	stop := 29.
	if g.fetch > 0 {
		g.fetch--
		target = g.toy
		stop = 4
		if g.pal.distance(target) < 7 {
			g.fetch = 0
			g.greet(id)
			g.action(catchCue)
		}
	}
	if g.reply > 0 {
		stop = 18
		if g.gesture == 5 {
			stop = 56
			target = g.pal.along(direction(g.Pos, g.pal), 65)
		}
	}
	step := 0.
	if d := g.pal.distance(target); d > stop {
		step = min(2.55, d-stop)
		g.pal = g.walkAround(g.pal, target, step)
	}
	g.palGait.advance(step, false)
}

// Follow the nearest free tangent around a trunk or a quest character.
func (g *game) walkAround(at, target point, speed float64) point {
	dir := direction(at, target)
	for i := 0; i <= 10; i++ {
		theta := float64(i) * math.Pi / 16
		for _, side := range []float64{1, -1} {
			c, s := math.Cos(theta), side*math.Sin(theta)
			p := at.along(point{dir.X*c - dir.Y*s, dir.Y*c + dir.X*s}, speed)
			if g.isle.canWalk(p) {
				return p
			}
			if i == 0 {
				break
			}
		}
	}
	return at
}
