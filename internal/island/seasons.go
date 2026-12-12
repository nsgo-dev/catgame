package island

import (
	"fmt"
	"math"
)

// Deficits make older saves start with a rested, healthy cat.
type seasonsSave struct {
	Needs                              [4]int
	SeasonShift                        int
	Seen                               [12]bool
	Stamps                             [12]bool
	Skills                             [3]int
	FlightGates, RailStops, ReefVisits int
	Stations                           [7]bool
	Family                             int
	KitBreed                           string
	KitName                            int
	Lessons                            [3]int
	KitMeals, KitDays                  int
	StayingHome                        bool
	LastMilk                           uint64
}

type seasonsState struct {
	handbook              bool
	section, spread       int
	caption               string
	motion                travel
	wet, bend, velocity   float64
	shake, rinse, resting int
	child                 point
	childGait             gait
	lesson                int
}

var seasons = [...]string{"春", "夏", "秋", "冬"}
var condition = [...]string{"饱腹", "精力", "清洁", "幸福"}
var youngNames = [...]string{"年糕", "琥珀", "小满", "布丁", "芋圆", "芝麻"}
var lessons = [...]string{"追踪", "跳跃", "觅食"}
var species = [...]struct{ name, icon, where string }{
	{"樱花", "catCherry", "春日草甸"}, {"萤火虫", "catLamp", "夏夜草甸"}, {"金南瓜", "catPumpkin", "秋日田边"}, {"初雪", "catSnow", "冬日草甸"},
	{"蓝蝶", "catMoth", "潜猎草地"}, {"田鼠", "catMouse", "潜猎草地"}, {"瓢虫", "catBug", "潜猎草地"}, {"溪中锦鲤", "catKoi", "山茶温泉镇"},
	{"桃花水母", "catJelly", "珊瑚浅滩"}, {"红海星", "catStarfish", "近海沙床"}, {"月光鲸", "catWhale", "沉船西侧"}, {"珊瑚群", "catGem2", "遗迹深处"},
}
var honors = [...]struct{ name, task, icon string }{
	{"出发吧", "踏足两个地区", "catKite"}, {"临时家长", "与伙伴组建家庭", "catBowl"}, {"御风者", "穿过三个风环", "catKite"},
	{"下一站", "乘火车抵达一站", "catExpress"}, {"环岛旅行", "乘车抵达七站", "catExpress"}, {"深蓝来信", "潜水发现一种生物", "catMask"},
	{"小小博物家", "记录六种见闻", "catScroll"}, {"四季旅人", "记录四季风物", "catCherry"}, {"初为老师", "教幼猫三堂课", "catYarn"},
	{"独当一面", "幼猫长大", "catKeeper"}, {"深海图鉴", "找齐四种海洋生物", "catWhale"}, {"万物手记", "完成十二篇图鉴", "catScroll"},
}
var skillNames = [...]string{"御风", "潜泳", "育幼"}
var perks = [...]string{"每级减缓下落 12%", "每级增加 15 秒氧气", "每级增加 20% 成长经验"}

func (g *game) season() int       { return (int(g.Tide/4%4) + g.SeasonShift) % 4 }
func (g *game) darkOutside() bool { return g.Clock >= 4500 && g.Clock < 13500 }
func (g *game) fulfilled(i int) bool {
	switch i {
	case 0:
		return count(g.Visited[:]) >= 2
	case 1:
		return g.Family != 0
	case 2:
		return g.FlightGates >= 3
	case 3:
		return g.RailStops > 0
	case 4:
		return count(g.Stations[:]) == 7
	case 5:
		return count(g.Seen[8:]) > 0
	case 6:
		return count(g.Seen[:]) >= 6
	case 7:
		return count(g.Seen[:4]) == 4
	case 8:
		return g.training() >= 3
	case 9:
		return g.growth() >= 100
	case 10:
		return count(g.Seen[8:]) == 4
	case 11:
		return count(g.Seen[:]) == 12
	}
	return false
}
func (g *game) points() int {
	return min(3, g.level()) + count(g.Stamps[:]) - g.Skills[0] - g.Skills[1] - g.Skills[2]
}
func (g *game) unlockSkill(i int) {
	if g.Skills[i] >= 3 {
		g.caption = "这项技能已满级"
		return
	}
	if g.points() <= 0 {
		g.caption = "提升等级或领取成就可获得技能点"
		return
	}
	g.Skills[i]++
	g.caption = skillNames[i] + "升级了"
	g.sound(checkpointCue)
}
func (g *game) claim() {
	n := 0
	for i := range honors {
		if !g.Stamps[i] && g.fulfilled(i) {
			g.Stamps[i] = true
			n++
		}
	}
	if n == 0 {
		g.caption = "当前没有待领取的成就"
		return
	}
	g.Coins += n * 15
	g.caption = fmt.Sprintf("技能点 +%d    爪印币 +%d", n, n*15)
	g.sound(saveCue)
}
func (g *game) record(i int) {
	if g.Seen[i] {
		return
	}
	g.Seen[i] = true
	g.perky = 100
	if g.toast == 0 {
		g.say("图鉴新增 · " + species[i].name)
	}
	g.sound(checkpointCue)
}
func (g *game) changeNeed(i, loss int) { g.Needs[i] = max(0, min(100, g.Needs[i]+loss)) }
func (g *game) care(i int) {
	switch i {
	case 0:
		if g.Needs[0] == 0 {
			g.caption = "已经吃饱啦"
			return
		}
		if g.Dishes > 0 {
			g.Dishes--
			g.snack()
			g.changeNeed(0, -85)
		} else if g.Meals > 0 {
			g.eat()
			g.handbook = false
		} else if g.Trout > 0 {
			g.Trout--
			g.changeNeed(0, -55)
		} else if g.Berries > 0 {
			g.Berries--
			g.changeNeed(0, -35)
		} else {
			g.caption = "采莓、钓鱼或到小院做烤鱼"
			return
		}
		g.caption = "吃饱后又有精神了"
		g.changeNeed(1, -12)
	case 1:
		g.Needs[1] = 0
		g.resting = 180
		g.emote(2)
		g.handbook = false
		g.say("趴下来打个盹 · 精力恢复")
	case 2:
		g.Needs[2] = 0
		g.shake = 36
		g.handbook = false
		g.sound(splashCue)
		g.say("清清爽爽，甩掉水珠")
	case 3:
		g.changeNeed(3, -35)
		g.perky = 160
		g.handbook = false
		g.emote(10)
	}
	g.sound(healCue)
}
func (g *game) nextSeason() {
	g.SeasonShift = (g.SeasonShift + 1) % 4
	g.handbook = false
	g.say("季节更替 · " + seasons[g.season()] + "日小岛")
	g.sound(placeCue)
}

var seasonalSpots = [...]point{{987, 727}, {954, 597}, {895, 754}, {879, 701}, {683, 285}, {381, 648}, {555, 1041}, {1021, 1229}, {1407, 453}, {1614, 850}}

func (g *game) stepNature() {
	w := g.islandWeather()
	g.rinse = max(0, g.rinse-1)
	g.resting = max(0, g.resting-1)
	if g.shake > 0 {
		g.shake--
		g.wet *= .88
	}
	if g.motion.mode == diving {
		g.wet = 1
	} else if w.rain > .15 && !g.hidden {
		g.wet = min(1, g.wet+float64(w.rain)*.003)
	} else {
		if g.wet > .55 && !g.moving && g.shake == 0 && g.motion.mode == 0 && g.perch == 0 {
			g.shake = 36
			g.sound(splashCue)
		}
		g.wet = max(0, g.wet-.0008)
	}
	// A damped spring follows changing wind and the slipstream of running.
	target := .14*math.Sin(float64(g.tick)*.053) + float64(w.cloud)*.43
	if g.moving {
		target += .26
	}
	if g.dash > 0 || g.motion.mode == gliding {
		target += .49
	}
	g.velocity = (g.velocity + (target-g.bend)*.095) * .78
	g.bend += g.velocity
	if g.tick%600 == 0 {
		g.changeNeed(0, 2)
		g.changeNeed(1, 1)
		g.changeNeed(3, 1)
		if g.moving {
			g.changeNeed(1, 2)
			g.changeNeed(2, 1)
		}
		if w.rain > .3 {
			g.changeNeed(2, 2)
		}
		if g.idle > 300 {
			g.changeNeed(1, -6)
		}
		if g.perky > 0 || g.friendID() >= 0 {
			g.changeNeed(3, -2)
		}
	}
	if g.motion.mode != 0 {
		return
	}
	if g.tick%12 == 0 {
		season := g.season()
		for _, p := range seasonalSpots {
			if g.Pos.distance(p) < 43 && (season != 1 || g.darkOutside()) {
				g.record(season)
				break
			}
		}
		for i, p := range g.prey {
			if p != (point{}) && g.Pos.distance(p) < 49 && g.respawn[i] == 0 {
				g.record(4 + i)
			}
		}
		if g.wet > .25 && g.moving && w.rain > .25 {
			for _, p := range pools {
				if g.Pos.distance(p) < 16 && g.rinse == 0 {
					g.changeNeed(2, 5)
					g.rinse = 150
				}
			}
		}
	}
}
func (g *game) training() int { return g.Lessons[0] + g.Lessons[1] + g.Lessons[2] }
func (g *game) growth() int {
	if g.Family == 0 {
		return 0
	}
	return min(100, g.training()*(10+g.Skills[2]*2)+min(3, g.KitMeals)*10+min(5, g.KitDays)*2)
}
func (g *game) childAge() string {
	if g.growth() == 100 {
		return "成年"
	}
	if g.growth() >= 40 {
		return "少年"
	}
	return "幼崽"
}
func (g *game) adopt() {
	i := g.friendID()
	if g.Family != 0 {
		return
	}
	if i < 0 || g.Bond[i] < 2 {
		g.caption = "先在 L · 伙伴邀约中邀请好感达到 2 的伙伴"
		return
	}
	g.Family = i + 1
	g.KitBreed = cats[g.catIndex()].ID
	g.caption = errands[i].name + " 和你一起照顾 " + youngNames[g.KitName]
	g.sound(saveCue)
}
func (g *game) feedChild() {
	if g.LastMilk != g.Tide+1 {
		g.LastMilk = g.Tide + 1
	} else if g.Berries > 0 {
		g.Berries--
	} else if g.Trout > 0 {
		g.Trout--
	} else {
		g.caption = "下一潮可再领奶，也可采莓或钓鱼"
		return
	}
	g.KitMeals++
	g.changeNeed(3, -14)
	g.perky = 180
	g.caption = youngNames[g.KitName] + " 吃饱了"
	g.sound(healCue)
}
func (g *game) lessonDone(n int) {
	if g.Family == 0 || g.StayingHome || g.lesson != n+1 {
		return
	}
	g.lesson = 0
	g.Lessons[n]++
	g.changeNeed(3, -10)
	g.perky = 160
	g.say(youngNames[g.KitName] + " 学会了" + lessons[n] + " · 成长 " + fmt.Sprint(g.growth()) + "%")
	g.action(saveCue)
}
func (g *game) teach() {
	if g.growth() == 100 {
		g.caption = "已经长大啦 · 同行时捕猎额外获得 3 枚爪印币"
		return
	}
	k := g.training() % 3
	g.lesson = k + 1
	g.StayingHome = false
	g.handbook = false
	g.say(lessonTips[k])
	g.sound(callCue)
}

var lessonTips = [...]string{"追踪课 · 在猎物附近按住 R 蓄力", "跳跃课 · 起跳并稳稳落地", "觅食课 · 接近猎物，按住 R 松开扑中"}

func (g *game) followKit() {
	if g.Family == 0 || g.StayingHome {
		return
	}
	p := g.Pos.offset(18, 16)
	if g.child == (point{}) || g.child.distance(p) > 145 {
		g.child = g.landingNear(p)
	}
	start := g.child
	if start.distance(p) > 8 {
		g.child = g.walkAround(start, p, 2.15)
	}
	g.childGait.advance(start.distance(g.child), false)
	if g.lesson == 1 && g.chargeTicks >= 35 {
		for i, p := range g.prey {
			if g.respawn[i] == 0 && p.distance(g.Pos) < 68 {
				g.lessonDone(0)
				break
			}
		}
	}
}
