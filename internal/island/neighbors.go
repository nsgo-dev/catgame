package island

import (
	"fmt"
	"math"
	"math/rand/v2"
)

var locals = [...]struct {
	name, job, hello string
	favorite         int
}{
	{"铃音", "花匠", "花开的时候，连猫咪都香香的。", 2},
	{"阿栗", "甜点师", "闻到了吗？第一炉松饼出炉啦。", 1},
	{"舟平", "摆渡人", "潮水快涨了，记得走桥。", 0},
}
var breaks = [...]point{{960, 716}, {900, 723}, {980, 621}}
var incidents = [...]struct {
	name, tip string
	at        point
}{
	{"走失的小猫", "用 G 安抚小猫，再送回居民身边", point{1003, 767}},
	{"会跑的光点", "追上红点，按 G 拍中三次", point{954, 618}},
	{"风吹落的花灯", "用 G 捡起花灯，送回居民身边", point{878, 724}},
}

const (
	content = iota
	playful
	startled
	cross
	sleepy
	curious
)

var feelings = [...]string{"自在", "开心", "紧张", "生气", "犯困", "好奇"}

func (g *game) remember(i int, why string, change int) {
	m := &g.Neighbors[i]
	m.Trust = max(-5, min(10, m.Trust+change))
	m.Last = why
	if change < 0 {
		m.Pranks++
	}
	if change > 0 {
		m.Favors++
	}
}
func (g *game) mood() int {
	if g.hidden || g.hurt > 0 {
		return startled
	}
	if g.performing > 0 && g.gesture == 5 {
		return cross
	}
	for _, p := range g.people {
		if p.alarm > 72 {
			return startled
		}
	}
	if g.reply > 0 || g.perky > 0 || g.fetch > 0 {
		return playful
	}
	if g.stalking || g.interested {
		return curious
	}
	if g.Needs[1] > 80 || g.resting > 0 || g.idle > 260 || g.performing > 0 && (g.gesture == 2 || g.gesture == 8) {
		return sleepy
	}
	return content
}
func (g *game) watchIsland() {
	g.perky = max(0, g.perky-1)
	if g.IslandEvent == 0 && g.Tide >= g.EventAfter && g.Clock%tideTicks >= 720 {
		g.IslandEvent = 1 + rand.IntN(len(incidents))
		g.EventOwner = rand.IntN(len(locals))
		g.say(incidents[g.IslandEvent-1].name + " · N 去看看")
		g.sound(callCue)
	}
	g.interested = false
	if g.play != nil || g.hidden || g.perch != 0 || g.soaring > 0 || g.jump.air || g.dash > 0 || g.leapTicks > 0 || g.performing > 0 || g.moving || g.idle < 36 {
		return
	}
	look := point{}
	distance := 50.
	inspect := func(p point) {
		if n := p.distance(g.Pos); n > 3 && n < distance {
			distance = n
			look = p
		}
	}
	for i, p := range g.prey {
		if g.respawn[i] == 0 {
			inspect(p)
		}
	}
	if g.fallen[3] == 0 {
		inspect(antics[3].at)
	}
	inspect(antics[2].at)
	if g.IslandEvent != 0 {
		inspect(g.incidentAt())
	}
	if look != (point{}) {
		g.interested = true
		target := direction(g.Pos, look)
		angle := math.Atan2(g.dir.X, g.dir.Y)
		delta := math.Atan2(target.X*g.dir.Y-target.Y*g.dir.X, target.X*g.dir.X+target.Y*g.dir.Y)
		angle += max(-.09, min(.09, delta))
		g.dir = point{math.Sin(angle), math.Cos(angle)}
		if g.idle == 94 && g.IslandEvent == 2 {
			g.sound(stalkCue)
		}
	}
}
func (g *game) incidentAt() point {
	if g.IslandEvent == 0 {
		return point{}
	}
	if g.IslandEvent == 2 {
		p := [...]point{{954, 618}, {978, 577}, {925, 555}}[g.EventStep]
		return p.offset(11*math.Sin(float64(g.tick)*.06), 9*math.Cos(float64(g.tick)*.048))
	}
	if g.EventStep > 0 {
		return g.people[g.EventOwner].at
	}
	return incidents[g.IslandEvent-1].at
}
func (g *game) trackIncident() {
	if g.IslandEvent == 0 {
		g.say("附近还很平静 · 在岛上逛逛吧")
		return
	}
	p := g.incidentAt()
	if g.EventStep == 0 && g.Pos.distance(p) > 30 {
		g.fishing = 0
		g.resetMotion()
		g.jump = jumpState{}
		g.Pos = g.landingNear(p.offset(0, 46))
		g.yaw = 0
		g.dir = direction(g.Pos, p)
	}
	g.pulse = 144
	g.target = p
	g.say(g.eventTip())
}
func (g *game) eventTip() string {
	if g.IslandEvent == 2 {
		return fmt.Sprintf("追光点  %d / 3 · G 拍击", g.EventStep)
	}
	if g.EventStep > 0 {
		return "送到" + locals[g.EventOwner].name + "身边 · N 指路"
	}
	return incidents[g.IslandEvent-1].tip
}
func (g *game) resolveIncident() {
	if g.IslandEvent == 2 {
		g.action(pounceCue)
		g.EventStep++
		if g.EventStep < 3 {
			g.trackIncident()
			return
		}
	} else if g.EventStep == 0 {
		g.EventStep++
		g.action(callCue)
		g.trackIncident()
		return
	}
	g.remember(g.EventOwner, incidents[g.IslandEvent-1].name, 2)
	g.Coins += 18
	g.Encounters++
	g.perky = 220
	g.say(locals[g.EventOwner].name + " · 这份心意我记住啦！爪印币 +18")
	g.EventAfter = g.Tide + 1
	g.IslandEvent, g.EventStep, g.pulse = 0, 0, 0
	g.action(saveCue)
}
func (g *game) petBy(i int) {
	p := &g.people[i]
	m := g.Neighbors[i]
	p.pet = 140
	p.alarm = 0
	g.perky = 148
	g.action(callCue)
	line := locals[i].hello
	if m.Trust < 0 {
		line = "上次捣蛋的事，我可没忘哦。"
		g.remember(i, "和好", 1)
	} else if m.Last != "" {
		line = "还记得上次的「" + m.Last + "」吗？"
	}
	g.say(locals[i].name + " · " + line)
}
