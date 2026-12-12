package island

import (
	"fmt"
	"math"
)

const (
	hollow = 4 + iota
	mine
	grotto
	sail
	fireworks
	blossom
	market
	snowball
)

var pages = [...]struct{ title, art, tip string }{
	{"屋顶秘径", "catBox", "爬树 · 翻墙 · 捣蛋"},
	{"草丛潜猎", "catBug", "蓝蝶 · 田鼠 · 瓢虫"},
	{"伙伴邀约", "catYarn", "交朋友 · 结伴出游"},
	{"薄荷小屋", "catPot", "种植 · 养鱼 · 烹饪"},
	{"古木树洞", "catGem0", "按顺序唤醒三颗绿晶"},
	{"废弃矿井", "catGem1", "将矿车推入发光轨道终点"},
	{"水下洞穴", "catGem2", "收集气泡点亮水晶，留意氧气"},
	{"星鲸航路", "catSkiff", "绕过风暴，停靠三座小岛"},
	{"海上花火祭", "catLamp", "光点进入金色区域时按 E"},
	{"樱花吹雪", "catCherry", "接住飘落的樱花"},
	{"夏夜市集", "catStall", "按客人的订单到摊位取餐"},
	{"冬日雪人赛", "catSnow", "滚出雪球，推到金环里"},
}
var shrines = [...]point{{-86, 21}, {-33, -81}, {83, -31}}
var ports = [...]point{{-122, 39}, {-24, -126}, {126, 1}}
var stalls = [...]point{{-88, -31}, {0, -58}, {88, -31}}
var counter = point{0, 90}
var snowBase = point{0, -72}
var mineEnd = point{0, -61}
var snacks = [...]string{"烤鱼", "花茶", "莓果"}
var foods = [...]string{"catSnack", "catCup", "catBerries"}

type tripState struct {
	page, oxygen, cargo, power, fireAt, festivalBonus int
	indoor, hosting                                   bool
	fishPlay                                          int
	petals                                            [5]bool
}

func (g *game) startTrip(page int) {
	g.startArena(yard)
	a := g.play
	a.mode = excursion
	a.page = page
	a.at = point{0, 95}
	if page == market {
		a.at = point{0, 25}
	}
	a.oxygen = 1000
	a.cargo = -1
	a.limit = [...]int{85, 90, 85, 85, 45, 55, 75, 75}[page-hollow] * 60
	if page == 8+int(g.Tide%4) {
		a.festivalBonus = 10
	}
	g.dir = point{0, -1}
	g.pitch, g.distance = 1.07, 21.9
	a.target = point{0, 14}
	switch page {
	case sail:
		a.at = point{0, 125}
		g.distance = 25.1
	case fireworks:
		a.at = point{0, 32}
		g.pitch = .46
		g.distance = 13.4
	case snowball:
		a.target = point{0, 49}
	}
	g.sound(startCue)
}
func (g *game) endTrip(won bool) {
	a := g.play
	if a.finished {
		return
	}
	a.finished, a.won = true, won
	g.opened = g.uiTick
	if won {
		i := a.page - hollow
		a.payment = 18 + a.festivalBonus
		if g.Trips[i] == 0 {
			a.payment += 20
		}
		g.Trips[i]++
		g.Coins += a.payment
		g.action(saveCue)
	} else {
		g.sound(failCue)
	}
}
func (g *game) tripKey(k string) {
	a := g.play
	switch k {
	case "l":
		g.page = a.page
		g.leaveArena()
		g.book = true
		return
	case "leave":
		g.leaveArena()
		return
	case "escape":
		if a.finished {
			g.leaveArena()
		} else {
			a.paused = !a.paused
		}
		return
	case "r":
		g.startTrip(a.page)
		return
	}
	if a.finished || a.paused {
		if k == "enter" || k == "e" {
			if a.finished {
				g.startTrip(a.page)
			} else {
				a.paused = false
			}
		}
		return
	}
	if k == "space" && a.page != sail && a.page != fireworks {
		g.jump.buffer = 7
		return
	}
	if k == "shift" && g.cool == 0 && a.page != fireworks {
		g.cool = 58
		g.dash = 10
		g.action(dashCue)
		return
	}
	if k != "e" && k != "enter" && k != "space" {
		return
	}
	switch {
	case a.page <= grotto && a.stage > 0:
		if a.stage == 2 && a.at.distance(a.target) <= 54 && a.reload == 0 {
			a.life--
			a.reload = 26
			a.hit = 18
			g.dir = direction(a.at, a.target)
			g.action(comboCue)
			if a.life == 0 {
				g.endTrip(true)
			}
		} else if a.stage == 1 {
			a.tell("闪开红圈，等守卫撞晕")
		} else {
			a.tell("靠近守卫再扑击")
		}
	case a.page == fireworks && a.reload == 0:
		a.reload = 18
		if a.inBeat() {
			a.count++
			a.fireAt = a.elapsed
			g.action(comboCue)
			if a.count >= 6 {
				g.endTrip(true)
			}
		} else {
			g.sound(blockCue)
			a.tell("再试试 · 看准金色区间")
			a.notice = 28
		}
	case a.page == market:
		if a.cargo < 0 {
			for i, p := range stalls {
				if p.distance(a.at) < 39 {
					if i != a.order() {
						g.sound(blockCue)
						a.tell("客人要的是" + snacks[a.order()])
						return
					}
					a.cargo = i
					g.action(placeCue)
					a.tell("送到下方客人手里")
					return
				}
			}
			a.tell("靠近对应摊位按 E")
		} else if a.at.distance(counter) < 40 {
			a.count++
			a.cargo = -1
			g.action(catchCue)
			if a.count == 4 {
				g.endTrip(true)
			}
		} else {
			a.tell("靠近客人按 E 交餐")
		}
	case a.page == sail && a.count == 3:
		if a.at.distance(a.whale()) < 61 {
			g.endTrip(true)
		} else {
			g.sound(callCue)
			a.tell("靠近星鲸再呼唤")
		}
	}
}
func (a *arena) order() int    { return (a.stage + a.count*2 + 1) % 3 }
func (a *arena) beat() float64 { return .5 - .5*math.Cos(float64(a.elapsed)*math.Pi/61) }
func (a *arena) inBeat() bool  { return math.Abs(a.beat()-.68) < .176 }
func (a *arena) whale() point {
	return point{56 * math.Sin(float64(a.elapsed)*.011), 52 + 26*math.Cos(float64(a.elapsed)*.019)}
}
func (a *arena) storm(i int) point {
	t := float64(a.elapsed)*.017 + float64(i)*math.Pi
	return point{float64(i*2-1)*57 + 29*math.Cos(t), 70 * math.Sin(t)}
}
func (a *arena) petal(i int) (point, float64) {
	t := (a.elapsed + i*53) % 268
	f := float64(t) / 268
	return point{85*math.Sin(float64(i)*1.88+float64(a.elapsed+i*53-t)*.009) + 28*math.Sin(f*4), 100 - 216*f}, (1 - f) * 2.7
}
func (a *arena) goal() (string, int, int) {
	switch a.page {
	case hollow, mine, grotto:
		if a.stage == 1 {
			return "躲开红圈和冲锋，等守卫停下", 4 - a.life, 4
		}
		if a.stage == 2 {
			return "守卫晕了！靠近连按 E 扑击", 4 - a.life, 4
		}
		if a.page == mine {
			return pages[mine].tip, a.count, 1
		}
		if a.page == grotto {
			return fmt.Sprintf("触碰蓝色气泡 · 氧气 %d%%", a.oxygen/10), a.count, 3
		}
		return "依次触碰金环中的水晶", a.count, 3
	case sail:
		if a.count == 3 {
			return "靠近星鲸，按 E 唱和", 3, 4
		}
		return pages[sail].tip, a.count, 4
	case fireworks:
		return pages[fireworks].tip, a.count, 6
	case blossom:
		return "接住低空的粉色花瓣", a.count, 9
	case market:
		if a.cargo >= 0 {
			return "送到下方客人身边按 E", a.count, 4
		}
		return "到摊位按 E 取" + snacks[a.order()], a.count, 4
	case snowball:
		return fmt.Sprintf("推雪球至金环 · 大小 %d%%", min(100, a.power*2)), a.count, 3
	}
	return "", 0, 0
}
func (g *game) tripDamage(n int) {
	if g.hurt > 0 || g.dash > 0 || g.jump.height > .8 {
		return
	}
	a := g.play
	a.damage += n
	g.hurt = 68
	g.action(hurtCue)
	if g.hp() == 0 {
		g.endTrip(false)
	}
}
func (g *game) stepTrip(dx, dy float64) {
	a := g.play
	if a.remaining() == 0 {
		g.endTrip(false)
		return
	}
	start := a.at
	wish := direction(point{}, point{dx, dy})
	if a.page == fireworks {
		return
	}
	speed := 1.92
	if a.page == sail {
		speed = 1.58
		a.aim = point{a.aim.X*.938 + wish.X*.062, a.aim.Y*.938 + wish.Y*.062}
		wish = a.aim
	}
	if g.dash > 0 {
		g.dash--
		speed = 4.14
		wish = g.dir
	}
	if wish.distance(point{}) > .08 {
		g.dir = direction(point{}, wish)
	}
	takeoff := g.jump.launch()
	if takeoff {
		g.action(jumpCue)
	}
	if a.page != sail {
		wish = g.jump.steer(wish, takeoff)
		g.jump.integrate(0, 0)
	}
	limit := 135.
	if a.page == sail {
		limit = 165
	}
	a.at = start.along(wish, speed).inside(limit)
	moved := a.at.distance(start)
	g.moving = moved > .04
	g.gait.advance(moved, g.jump.air)
	switch a.page {
	case hollow, mine, grotto:
		if a.stage != 0 {
			g.guardian()
			return
		}
		if a.page == mine {
			g.pushBall(start, 22)
			if a.target.distance(mineEnd) < 19 {
				a.count = 1
			}
			if a.count == 0 {
				return
			}
		} else {
			if a.page == grotto {
				a.oxygen--
				if a.oxygen <= 0 {
					g.endTrip(false)
					return
				}
			}
			if a.at.distance(shrines[a.count]) < 26 {
				a.count++
				a.oxygen = 1000
				g.action(checkpointCue)
			}
			if a.count < 3 {
				return
			}
		}
		a.life = 4
		a.stage = 1
		a.phase = 0
		a.target = point{0, -25}
		a.count = 0
		a.tell("洞穴守卫醒了！")
		g.sound(warnCue)
	case sail:
		for i := range 2 {
			if a.at.distance(a.storm(i)) < 26 {
				g.tripDamage(14)
				if a.finished {
					return
				}
			}
		}
		if a.count < 3 && a.at.distance(ports[a.count]) < 43 {
			a.count++
			g.action(checkpointCue)
			a.tell([]string{"抵达薄荷屿", "抵达樱花屿", "星鲸回应了你的呼唤"}[a.count-1])
		}
	case blossom:
		for i := range 5 {
			p, y := a.petal(i)
			if y > 2.55 {
				a.petals[i] = false
			}
			if !a.petals[i] && a.at.distance(p) < 29 && y < 1.17+g.jump.height {
				a.petals[i] = true
				a.count++
				g.action(catchCue)
				if a.count == 9 {
					g.endTrip(true)
					return
				}
			}
		}
	case snowball:
		g.pushBall(start, 18+float64(min(a.power, 50))*.14)
		if a.target.distance(snowBase) < 25 && a.power >= 50 {
			a.count++
			a.power = 0
			g.action(placeCue)
			a.target = point{0, 49}
			if a.count == 3 {
				g.endTrip(true)
			}
		}
	}
}
func (g *game) pushBall(start point, radius float64) {
	a := g.play
	if a.at.distance(a.target) >= radius || g.jump.height > .6 {
		return
	}
	aim := direction(start, a.target)
	// Let a mostly straight push follow the player's heading so tiny offsets do not accumulate into a miss.
	push := direction(start, a.at)
	if aim.X*push.X+aim.Y*push.Y > .89 {
		aim = push
	}
	dist := radius - a.at.distance(a.target)
	a.target = a.target.along(aim, dist).inside(107)
	if dist > .01 {
		a.power++
	}
	a.at = a.target.along(aim, -radius)
}
func (g *game) guardian() {
	a := g.play
	a.phase++
	if a.stage == 2 {
		if a.phase >= 122 {
			a.stage = 1
			a.phase = 0
			g.sound(warnCue)
		}
		return
	}
	if a.phase < 66 {
		a.aim = direction(a.target, a.at)
		a.origin = a.at
		return
	}
	if a.phase < 99 {
		a.target = a.target.along(a.aim, 4.26).inside(110)
		if a.target.distance(a.at) < 31 {
			g.tripDamage(20)
		}
		return
	}
	a.stage = 2
	a.phase = 0
	g.emit(stunCue, a.target, 1)
}
