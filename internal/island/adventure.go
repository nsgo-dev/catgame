package island

import (
	"fmt"
	"math"
)

const (
	redPack = iota + 1
	windPack
	sunBell
	jadeDrop
	starCrown
	leafHat
)

type wearable struct {
	name, model, effect, source string
}

var wardrobe = [...]wearable{
	{},
	{"小莓行囊", "pack", "生命上限 +10", "初始装备"},
	{"乘风邮包", "wings", "移动速度 +18%", "完成营地野餐"},
	{"琥珀铃", "chime", "冲刺冷却 −0.3 秒", "完成一份猫咪委托"},
	{"潮汐玉", "jade", "生命上限 +30", "在贝壳海湾钓到鱼"},
	{"星星王冠", "tiara", "生命上限 +50", "收齐 15 条金鱼干"},
	{"雏菊叶帽", "beret", "治愈效果 +15", "采摘晴风草甸的莓果"},
}

type adventure struct {
	Equipped               [3]int
	Picked, Caught, Cooked bool
	Berries, Trout, Meals  int
	CrownStored            bool
	Regrow, Feast          int
}

func (p progress) owns(id int) bool {
	switch id {
	case redPack:
		return true
	case windPack:
		return p.Cooked
	case sunBell:
		return count(p.Helped[:]) > 0
	case jadeDrop:
		return p.Caught
	case starCrown:
		return count(p.Fish[:]) == len(fish)
	case leafHat:
		return p.Picked
	}
	return false
}

func (p progress) loadout() [3]int {
	slots := p.Equipped
	for i, id := range slots {
		if !p.owns(id) || (id-1)/2 != i {
			slots[i] = 0
		}
	}
	// The original game wore the crown automatically on completing the collection.
	if slots[2] == 0 && !p.CrownStored && p.owns(starCrown) {
		slots[2] = starCrown
	}
	return slots
}

func (p progress) wears(id int) bool { return p.loadout()[(id-1)/2] == id }

func (g *game) equip(id int) {
	if !g.owns(id) {
		return
	}
	slot := (id - 1) / 2
	if g.wears(id) {
		id = 0
	}
	g.Equipped[slot] = id
	if slot == 2 {
		g.CrownStored = true
	}
	g.Injury = min(g.maxHP(), g.Injury)
	g.flash = 22
}

// Derive experience from unique achievements. Reloading or repeating a recipe never grants duplicate XP.
func (p progress) experience() int {
	xp := max(0, count(p.Visited[:])-1)*15 + count(p.Fish[:])*10 + count(p.Helped[:])*40
	for _, done := range []bool{p.Picked, p.Caught, p.Cooked, p.Lit} {
		if done {
			xp += 30
		}
	}
	return xp
}

func (p progress) level() int { return 1 + p.experience()/60 }
func (p progress) maxHP() int {
	hp := 100 + 5*(p.level()-1)
	if p.wears(redPack) {
		hp += 10
	}
	if p.wears(jadeDrop) {
		hp += 30
	}
	if p.wears(starCrown) {
		hp += 50
	}
	return hp
}

func (p progress) healPower() int {
	amount := 30
	if p.level() >= 4 {
		amount += 10
	}
	if p.wears(leafHat) {
		amount += 15
	}
	return amount
}

func (p progress) dashDelay() int {
	ticks := 60
	if p.Needs[1] > 75 || p.Needs[0] > 75 {
		ticks += 12
	}
	if p.wears(sunBell) {
		ticks -= 18
	}
	if p.level() >= 3 {
		ticks -= 6
	}
	return ticks
}

func (p progress) pace() float64 {
	if p.wears(windPack) {
		return 1.18
	}
	return 1
}

func (g *game) noteRewards(before progress) {
	xp := g.experience() - before.experience()
	if xp <= 0 {
		return
	}
	g.bonus = xp
	g.reward = 135
	g.prize = ""
	if g.level() > before.level() {
		g.prize = fmt.Sprintf("升至 Lv.%d", g.level())
	}
	for id := 1; id < len(wardrobe); id++ {
		if g.owns(id) && !before.owns(id) {
			g.prize += "  " + wardrobe[id].name
		}
	}
}

const picnicQuest = len(errands) + 1

var outing = [...]struct {
	point
	title, verb, model string
}{
	{point{925, 771}, "晴风草甸采莓", "采摘", "bush"},
	{point{1100, 1308}, "贝壳海湾垂钓", "抛竿", "pier"},
	{point{537, 1061}, "松针营地烹饪", "烹饪", "stove"},
}

func (g *game) picnicGoal() (point, string) {
	i := 0
	if g.Berries > 0 {
		i = 1
		if g.Trout > 0 {
			i = 2
		}
	}
	return outing[i].point, outing[i].title
}

func (g *game) station() int {
	for i, s := range outing {
		if s.distance(g.Pos) < 33 {
			return i
		}
	}
	return -1
}

func (g *game) reel() float64 { return .5 - .5*math.Cos(float64(g.fishing)*math.Pi/55) }

func (g *game) useStation(i int) {
	switch i {
	case 0:
		if g.Regrow > 0 {
			g.say(fmt.Sprintf("莓果还需 %d 秒成熟", (g.Regrow+59)/60))
			return
		}
		g.Berries++
		g.Picked = true
		g.Regrow = 60 * 25
		g.say("采到甜莓  +1")
	case 1:
		if g.fishing == 0 {
			g.fishing = 1
			g.toast = 0
			return
		}
		if math.Abs(g.reel()-.56) < .16 {
			g.Caught = true
			g.Trout++
			g.say("钓到银鳞鱼  +1")
		} else {
			g.say("鱼儿游走了，再试一次吧")
		}
		g.fishing = 0
	case 2:
		if g.Trout < 1 || g.Berries < 1 {
			g.say("需要甜莓和银鳞鱼各一份")
			return
		}
		g.Trout--
		g.Berries--
		g.Meals++
		g.Cooked = true
		if g.Tracked == picnicQuest {
			g.Tracked = 0
		}
		g.say("做好了莓香烤鱼 · 可在背包食用")
	}
	if g.Tracked == picnicQuest {
		g.target, _ = g.picnicGoal()
		g.pulse = 150
	}
}

func (g *game) eat() {
	if g.Meals == 0 {
		return
	}
	g.Meals--
	g.Needs[0] = 0
	g.Injury = 0
	g.Feast = 60 * 60
	g.closePanels()
	g.say("莓香烤鱼 · 满血，60 秒内冲刺免伤")
}
