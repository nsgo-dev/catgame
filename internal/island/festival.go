package island

import (
	"fmt"
	"math"
)

const (
	race = iota
	chase
	crab
	rescue
	yard
	excursion
	springs
)

var games = [...]struct {
	name, art, goal, tip  string
	seconds, gold, reward int
}{
	{"浮岛飞跃", "catFloat", "跳过八座海上浮台", "按住空格跳远，落水回到上个落点", 50, 18, 25},
	{"发条追踪", "catClockmouse", "扑中发条鼠四次", "R 切换潜行，靠近按 E 扑击", 45, 19, 30},
	{"巨钳擂台", "catCrab", "打败巨钳蟹王", "先躲冲锋，再靠近按住 E 反击", 75, 28, 45},
	{"潮汐救援", "catBuoy", "分三趟护送小猫回救生圈", "靠近按 E 呼唤，避开浪花，别走太快", 55, 20, 35},
}
var furnishings = [...]struct {
	name, model string
	price       int
}{
	{"留空", "", 0}, {"薄荷软垫", "catCushion", 0}, {"莓果猫窝", "catRose", 20}, {"雏菊花盆", "catDaisies", 30}, {"星光小灯", "catLantern", 45}, {"涌泉鸟浴", "catSpring", 60}, {"猫爬架", "catPerch", 85},
	{"榉木茶桌", "catTable", 16}, {"红绒长椅", "catBench", 22}, {"招福铃", "catCharm", 12},
}

// The first six positions are the original save order. New pages use the same floor and collision rules.
const slotsPerPage = 6

var spots = [...]point{
	{-60, -45}, {0, -45}, {60, -45}, {-60, 28}, {0, 28}, {60, 28},
	{-88, -9}, {-53, -9}, {-18, -9}, {17, -9}, {52, -9}, {87, -9},
	{-88, 67}, {-54, 67}, {-20, 67}, {20, 67}, {54, 67}, {88, 67},
}

// Store only completed awards and decorations. The island position is never replaced by local arena coordinates.
type festivalSave struct {
	Coins            int
	Best, Wins       [4]int
	Owned            [len(furnishings)]bool
	Decor            [len(spots)]int
	Tide, LastRescue uint64
}

const tideTicks = 75 * 60
const kingHP = 34

func (g *game) rescueCat() int { return (g.visitor() + g.play.count) % len(errands) }

func (g *game) strandKitten() {
	g.play.following = false
	g.play.guest = gait{}
	g.play.target = point{float64(g.rescueCat()-1) * 82, -85}
}

func (g *game) visitor() int  { return int(g.Tide % 3) }
func (g *game) tideLeft() int { return (tideTicks - g.Clock%tideTicks + 59) / 60 }
func (g *game) advanceTide() {
	if g.Clock%tideTicks != 0 {
		return
	}
	g.Tide++
	if g.Family > 0 {
		g.KitDays++
	}
	if g.motion.mode == 0 && g.fishing == 0 && g.toast == 0 {
		g.say(errands[g.visitor()].name + "被潮水困住了 · F 前往救援")
	}
}

// A short pursuit on the island uses the normal jump, dash and terrain collision rules.
type wildMouse struct {
	at, heading point
	remaining   int
}

func (g *game) roamMouse() {
	m := &g.mouse
	if m.remaining == 0 {
		if g.Clock%(tideTicks/2) != 480 || g.fishing > 0 {
			return
		}
		for _, turn := range [...]float64{0, .47, -.47, .89, -.89} {
			dir := point{math.Sin(g.yaw + turn), -math.Cos(g.yaw + turn)}
			clear := true
			for step := 8; step <= 88; step += 8 {
				if g.isle.support(g.Pos.along(dir, float64(step))) > 0 {
					clear = false
					break
				}
			}
			if clear {
				*m = wildMouse{at: g.Pos.along(dir, 88), heading: point{-dir.Y, dir.X}, remaining: 14 * 60}
				break
			}
		}
		return
	}
	m.remaining--
	distance := m.at.distance(g.Pos)
	if distance > 300 || g.fishing > 0 {
		m.remaining = 0
		return
	}
	speed := .26
	if distance < 59 {
		speed = 1.68
		if m.remaining%18 == 0 {
			m.heading = direction(g.Pos, m.at)
		}
	}
	next := m.at.along(m.heading, speed)
	if g.isle.support(next) > 0 || distance > 165 {
		m.heading = point{-m.heading.Y, m.heading.X}
		if distance > 165 {
			m.heading = direction(m.at, g.Pos)
		}
		next = m.at.along(m.heading, speed)
	}
	if g.isle.support(next) == 0 {
		m.at = next
	}
}

type platform struct {
	point
	top float64
}
type arena struct {
	townVisit
	tripState
	mode, elapsed, limit, count, penalty                     int
	at, target, aim, origin                                  point
	course                                                   [9]platform
	guest                                                    gait
	damage, life, charge, phase, stage                       int
	reload, swing, chain, combo, impact, hit                 int
	quiet, following, editing, paused, finished, won, record bool
	slot, choice, payment, stars                             int
	note                                                     string
	notice                                                   int
	// Restore the exact island view, including a jump interrupted by the board.
	view   orbit
	facing point
	pose   jumpState
}

func (a *arena) tell(text string) { a.note = text; a.notice = 85 }
func (a *arena) spent() int       { return a.elapsed + a.penalty }
func (a *arena) remaining() int   { return max(0, a.limit-a.spent()) }
func (g *game) inField() bool     { return g.play != nil && g.play.mode != yard && g.play.mode != springs }
func (g *game) festivalPaused() bool {
	return g.board || g.play != nil && (g.play.finished || g.play.paused)
}
func (g *game) openBoard() {
	if g.play != nil {
		g.leaveArena()
	}
	g.closePanels()
	g.fishing, g.toast, g.pulse, g.reward = 0, 0, 0, 0
	g.hover = ""
	g.board = true
}
func (g *game) leaveArena() {
	a := g.play
	if a == nil {
		return
	}
	g.orbit, g.dir, g.jump = a.view, a.facing, a.pose
	g.play = nil
	g.resetMotion()
}
func (g *game) resetMotion() {
	g.dash, g.cool, g.hurt, g.heal = 0, 0, 0, 0
	g.gait = gait{}
	clear(g.bursts[:])
	g.moving = false
	g.hover = ""
}
func (g *game) startArena(mode int) {
	if mode < race || mode > yard {
		return
	}
	g.leaveArena()
	g.closePanels()
	g.board = false
	g.toast, g.pulse, g.reward, g.fishing = 0, 0, 0, 0
	a := &arena{mode: mode, view: g.orbit, facing: g.dir, pose: g.jump, at: point{0, 78}, choice: 1}
	g.play = a
	g.orbit = orbit{pitch: 1.04, distance: 21.6}
	g.dir = point{0, -1}
	g.jump = jumpState{}
	g.resetMotion()
	if mode != yard {
		a.limit = games[mode].seconds * 60
		g.sound(startCue)
	}
	switch mode {
	case race:
		g.pitch, g.distance = .56, 10.6
		a.at = point{}
		sign := 1.
		if g.Wins[race]%2 != 0 {
			sign = -1
		}
		for i, x := range [...]float64{0, 0, 23, 40, 12, -14, -34, -17, 0} {
			a.course[i] = platform{point{sign * x, -float64(i) * 57}, [...]float64{0, .28, .55, .21, .62, .87, .45, .71, .98}[i]}
		}
	case chase:
		a.spawnMouse(g.Wins[chase])
	case crab:
		a.life = kingHP
		a.target = point{0, -50}
		a.charge = 100
	case rescue:
		a.phase = int(g.Tide % 301)
		g.strandKitten()
		a.origin = point{(1 - float64(g.visitor())) * 56, 91}
		a.life = 3
		g.pitch, g.distance = 1.08, 22
	case yard:
		g.pitch, g.distance = .53, 10.8
		g.dir = point{0, 1}
		a.at = point{0, 75}
		a.target = point{28, 69}
	}
}
func (g *game) finishArena(win bool) {
	a := g.play
	if a.finished || a.mode == yard {
		return
	}
	a.finished, a.won = true, win
	g.opened = g.uiTick
	if !win {
		g.sound(failCue)
		return
	}
	id := a.mode
	spec := games[id]
	elapsed := max(1, a.spent())
	a.stars = 1
	if elapsed <= spec.seconds*39 {
		a.stars = 2
	}
	if elapsed <= spec.gold*60 {
		a.stars = 3
	}
	a.payment = spec.reward + 5*(a.stars-1)
	if g.Wins[id] == 0 {
		a.payment += 15
	}
	if id == rescue && g.LastRescue != g.Tide+1 {
		a.payment += 20
		g.LastRescue = g.Tide + 1
	}
	if g.Best[id] == 0 || elapsed < g.Best[id] {
		g.Best[id] = elapsed
		a.record = true
	}
	g.Coins += a.payment
	g.Wins[id]++
}
func (g *game) decorate() {
	a := g.play
	id := a.choice
	p := g.itemPlacement(a.slot)
	if id != 0 && !g.validPlacement(p.At) {
		a.tell("这里太挤了，请移开一点")
		return
	}
	f := furnishings[id]
	if !g.Owned[id] && f.price > 0 {
		if g.Coins < f.price {
			a.tell(fmt.Sprintf("还差 %d 枚爪印币", f.price-g.Coins))
			return
		}
		g.Coins -= f.price
		g.Owned[id] = true
	}
	if g.decorSlots()[a.slot] != id || a.draft.Set {
		g.emit(placeCue, p.At, 0)
	}
	if id == 0 {
		a.draft = placement{}
	}
	g.Arrangement[a.roomID()][a.slot] = a.draft
	g.decorSlots()[a.slot] = id
	if id == 0 {
		a.tell("已收起摆件")
	} else {
		a.tell("已摆放 · " + f.name)
	}
}
func (g *game) festivalKey(k string) {
	if g.board {
		switch k {
		case "escape", "f":
			g.board = false
		case "h":
			g.startArena(yard)
		case "1", "2", "3", "4":
			g.startArena(int(k[0] - '1'))
		case "e", "enter":
			g.startArena(g.activity)
		case "left", "a", "up", "w":
			g.activity = (g.activity + 3) % 4
		case "right", "d", "down", "s":
			g.activity = (g.activity + 1) % 4
		}
		return
	}
	a := g.play
	if a.finished || a.paused {
		switch k {
		case "r":
			g.startArena(a.mode)
		case "f":
			g.openBoard()
		case "h":
			g.startArena(yard)
		case "escape":
			if a.finished {
				g.leaveArena()
			} else {
				a.paused = false
			}
		case "enter", "e":
			if a.finished {
				g.startArena(a.mode)
			} else {
				a.paused = false
			}
		case "leave":
			g.leaveArena()
		}
		return
	}
	if a.mode == yard {
		if a.editing && g.adjustDecor(k) {
			return
		}
		switch k {
		case "h", "escape":
			if a.editing {
				a.editing = false
			} else {
				g.leaveArena()
			}
		case "f":
			g.openBoard()
		case "e", "enter":
			if a.editing {
				g.decorate()
			} else {
				a.editing = true
				g.selectSpot(a.slot)
				a.notice = 0
			}
		case "q":
			g.Injury = 0
			g.action(healCue)
			g.heal = 0
			a.tell("在小院休息 · 生命已回满")
		case "left":
			if a.editing {
				a.choice = (a.choice + len(furnishings) - 1) % len(furnishings)
			}
		case "right":
			if a.editing {
				a.choice = (a.choice + 1) % len(furnishings)
			}
		case "1", "2", "3", "4", "5", "6":
			if a.editing {
				g.selectSpot(a.slot/slotsPerPage*slotsPerPage + int(k[0]-'1'))
			}
		case "space":
			if !a.editing {
				g.jump.buffer = 7
			}
		}
		return
	}
	switch k {
	case "escape", "f":
		a.paused = true
	case "shift":
		if g.cool == 0 && !g.jump.air {
			g.dash, g.cool = 10, g.dashDelay()
			g.action(dashCue)
		}
	case "space":
		g.jump.buffer = 7
	case "q":
		if g.heal == 0 && a.damage > 0 {
			a.damage = max(0, a.damage-g.healPower())
			g.heal = healCooldown
			g.action(healCue)
			a.tell("治愈 · 生命恢复")
		}
	case "e":
		a.action(g)
	case "r":
		if a.mode == chase {
			a.quiet = !a.quiet
			g.sound(stalkCue)
		}
	}
}

func direction(from, to point) point {
	d := from.distance(to)
	if d < .001 {
		return point{}
	}
	return point{(to.X - from.X) / d, (to.Y - from.Y) / d}
}
func (p point) along(dir point, n float64) point { return p.offset(dir.X*n, dir.Y*n) }
func (p point) inside(radius float64) point {
	if p.distance(point{}) <= radius {
		return p
	}
	return point{}.along(direction(point{}, p), radius)
}
func (a *arena) spawnMouse(seed int) {
	t := float64(seed)*2.39 + .38
	a.target = point{96 * math.Sin(t), -96 * math.Cos(t)}
	a.aim = point{math.Cos(t), math.Sin(t)}
}
func (a *arena) action(g *game) {
	if a.reload > 0 {
		return
	}
	dist := a.at.distance(a.target)
	switch a.mode {
	case chase:
		a.reload, a.swing = 37, 14
		g.action(pounceCue)
		if dist <= 44 {
			g.dir = direction(a.at, a.target)
		}
		a.quiet = false
	case crab:
		if a.stage != 3 {
			if a.swing == 0 {
				a.swing = 11
				if dist <= 48 && g.jump.height <= 1.15 {
					g.dir = direction(a.at, a.target)
					g.emit(blockCue, a.at.along(g.dir, dist*.5), 1)
					a.tell("硬壳挡住了！等蟹王晕眩")
					a.notice = 32
				} else {
					g.sound(pounceCue)
				}
			}
			return
		}
		a.swing, a.reload = 15, 19
		if dist > 48 || g.jump.height > 1.15 {
			g.sound(pounceCue)
			a.tell("再靠近一点")
			return
		}
		g.dir = direction(a.at, a.target)
		if a.chain <= 0 {
			a.combo = 0
		}
		a.combo = a.combo%3 + 1
		a.chain, a.hit = 58, 12
		power := 2
		if a.combo == 3 {
			power = 6
		}
		strike := strikeCue
		if a.combo == 3 {
			strike = comboCue
		}
		g.emit(strike, a.at.along(g.dir, dist*.52), .86)
		a.life = max(0, a.life-power)
		a.tell(fmt.Sprintf("%d 连击   −%d", a.combo, power))
		if a.life == 0 {
			g.finishArena(true)
		}
	case rescue:
		if dist > 41 {
			a.tell("靠近小猫再呼唤")
			return
		}
		a.following = true
		g.action(callCue)
		a.tell("跟紧我 · 回到救生圈")
		a.swing, a.reload = 18, 25
	case race:
		g.yaw = 0
		a.tell("下一跳已标出")
	}
}
func (g *game) stepArena(dx, dy float64) {
	a := g.play
	g.tick++
	a.notice = max(0, a.notice-1)
	if a.editing {
		return
	}
	a.elapsed++
	g.cool = max(0, g.cool-1)
	g.heal = max(0, g.heal-1)
	g.hurt = max(0, g.hurt-1)
	a.reload = max(0, a.reload-1)
	a.chain = max(0, a.chain-1)
	a.hit = max(0, a.hit-1)
	a.impact = max(0, a.impact-1)
	if a.cafe {
		g.stepCafe()
		return
	}
	if a.mode == springs {
		g.stepTown(dx, dy)
		return
	}
	if a.mode == excursion {
		g.stepTrip(dx, dy)
		return
	}
	if a.mode != yard && a.remaining() == 0 {
		g.finishArena(false)
		return
	}
	speed := 1.52 * g.pace()
	wish := direction(point{}, point{dx, dy})
	if a.quiet {
		speed *= .53
	}
	if g.dash > 0 {
		wish = g.dir
		speed = 4.3
		g.dash--
	}
	if a.mode == chase && a.swing > 5 {
		wish = g.dir
		speed = 3.7
	}
	if a.mode == race {
		// Carry the rider by the same displacement used for the platform mesh and landing checks.
		for _, i := range [...]int{3, 5, 7} {
			p := &a.course[i]
			phase := .035 * float64(a.elapsed)
			dx := float64(i+9) * (math.Sin(phase) - math.Sin(phase-.035))
			if !g.jump.air && a.at.distance(p.point) <= 28 && math.Abs(g.jump.height-p.top) < .01 {
				a.at.X += dx
			}
			p.X += dx
		}
	}
	takeoff := g.jump.launch()
	if takeoff {
		g.action(jumpCue)
	}
	move := g.jump.steer(wish, takeoff)
	if move != (point{}) {
		g.dir = direction(point{}, move)
	}
	start := a.at
	a.at = a.at.along(move, speed)
	ground := 0.
	if a.mode == race {
		ground = -4
		for _, p := range a.course {
			if a.at.distance(p.point) <= 28 && p.top <= g.jump.height+.002 {
				ground = p.top
				break
			}
		}
	} else if a.mode == yard {
		a.at.X = min(92, max(-92, a.at.X))
		a.at.Y = min(92, max(-92, a.at.Y))
		for i := range spots {
			p := g.itemPlacement(i).At
			if g.decorSlots()[i] > 0 && a.at.distance(p) < 17 && g.jump.height < .5 && start.distance(p) >= 17 {
				a.at = start
			}
		}
	} else {
		a.at = a.at.inside(139)
	}
	g.jump.integrate(0, ground)
	if g.jump.landing == landingTicks && a.mode != race {
		g.action(landCue)
	}
	distance := a.at.distance(start)
	g.moving = distance > .001
	g.gait.advance(distance, g.jump.air || g.dash > 0)
	switch a.mode {
	case race:
		if g.jump.height < -1.45 {
			g.emit(splashCue, a.at, -.84)
			a.at = a.course[a.count].point
			g.jump = jumpState{height: a.course[a.count].top}
			g.dash = 0
			a.penalty += 120
			a.tell("落水 · 加时 2 秒")
		} else if !g.jump.air {
			next := a.course[a.count+1]
			if a.at.distance(next.point) <= 28 && math.Abs(g.jump.height-next.top) < .01 {
				a.count++
				g.action(checkpointCue)
				if a.count == len(a.course)-1 {
					g.finishArena(true)
				}
			}
		}
	case chase:
		if a.swing > 0 && a.at.distance(a.target) < 18 && g.jump.height < .85 {
			a.count++
			a.swing, a.hit = 0, 20
			g.emit(catchCue, a.target, .55)
			if a.count == 4 {
				g.finishArena(true)
				return
			}
			a.spawnMouse(a.count + g.Wins[chase])
			a.tell(fmt.Sprintf("抓到了！  %d / 4", a.count))
		} else {
			away := direction(a.at, a.target)
			t := float64(a.elapsed) / 60
			alert := a.at.distance(a.target) < 72 && (!a.quiet || a.at.distance(a.target) < 26) && a.swing == 0
			pace := .48
			if alert {
				pace = 2.13
				a.aim = direction(point{}, away.offset(.45*math.Cos(5*t), .45*math.Sin(5*t)))
			} else if a.elapsed%120 < 46 {
				pace = 0
			}
			if a.target.distance(point{}) > 110 {
				a.aim = direction(a.target, point{72 * math.Sin(3*t), 67 * math.Cos(3*t)})
			}
			a.target = a.target.along(a.aim, pace).inside(119)
		}
	case crab:
		a.fight(g)
	case rescue:
		a.escort(g)
	case yard:
		g.stepHome()
	}
	a.swing = max(0, a.swing-1)
}
func (a *arena) hurt(g *game, n int) {
	if g.hurt > 0 || g.dash > 0 {
		return
	}
	g.hurt = 60
	a.damage += n
	a.impact = 14
	g.action(hurtCue)
	a.tell(fmt.Sprintf("生命 −%d", n))
	if a.damage >= g.maxHP() {
		g.finishArena(false)
	}
}
func (a *arena) waveRadius() float64 { return float64(82-a.charge) * 3.9 }
func (a *arena) fight(g *game) {
	a.charge--
	fast := a.life <= kingHP/2
	switch a.stage {
	case 0:
		if a.at.distance(a.target) > 1 {
			a.aim = direction(a.target, a.at)
		}
		if a.charge > 0 && a.target.distance(a.at) > 53 {
			a.target = a.target.along(a.aim, .49)
		}
		if a.charge == 0 {
			a.stage = 1
			g.sound(warnCue)
			a.charge = 56
			if fast {
				a.charge = 41
			}
			a.origin = a.target
		}
	case 1:
		if a.charge == 0 {
			a.stage = 2
			g.emit(chargeCue, a.target, 0)
			a.charge = 35
		}
	case 2:
		speed := 5.4
		if fast {
			speed = 6.8
		}
		a.target = a.target.along(a.aim, speed).inside(120)
		if a.target.distance(a.at) < 32 && g.jump.height < 1.08 {
			a.hurt(g, 32)
		}
		if a.charge == 0 || a.target.distance(point{}) >= 119.99 || a.target.distance(a.origin) > 172 {
			a.stage = 3
			a.notice = 0
			g.emit(stunCue, a.target, .7)
			a.charge = 111
		}
	case 3:
		if a.charge == 0 {
			a.stage = 4
			g.emit(waveCue, a.target, 0)
			a.notice = 0
			a.charge = 82
		}
	case 4:
		if math.Abs(a.waveRadius()-a.at.distance(a.target)) < 8 && g.jump.height < .57 {
			a.hurt(g, 24)
		}
		if a.charge == 0 {
			a.stage = 0
			a.charge = 72
			if fast {
				a.charge = 46
			}
		}
	}
}
func (a *arena) ripple(i int) (point, int) {
	n := a.elapsed + i*44
	t := float64(n/132)*2.4 + float64(i)*1.8 + float64(a.phase)
	return point{81 * math.Sin(t), 65 * math.Cos(t*1.68)}, n % 132
}

const guestScale = .396

func (a *arena) follow(distance float64) {
	a.target = a.target.along(direction(a.target, a.at), distance)
	a.guest.advance(distance*catScale/guestScale, false)
}

func (a *arena) escort(g *game) {
	distance := 0.
	if a.following {
		d := a.target.distance(a.at)
		if d > 78 {
			a.following = false
			a.tell("小猫跟丢了 · 靠近按 E")
		}
		if d > 18 && a.following {
			distance = min(1.47, d-18)
		}
	}
	a.follow(distance)
	for i := range 3 {
		p, t := a.ripple(i)
		if t == 114 {
			g.emit(waveCue, p, 0)
			if a.at.distance(p) < 34 && g.jump.height < .58 {
				a.hurt(g, 24)
			}
			if a.following && a.target.distance(p) < 34 {
				a.life--
				a.following = false
				a.tell("小猫受惊 · 重新呼唤")
			}
		}
	}
	if a.life <= 0 {
		g.finishArena(false)
		return
	}
	if a.following && a.target.distance(a.origin) < 28 && !a.finished {
		a.count++
		g.emit(saveCue, a.origin, .65)
		if a.count == len(errands) {
			g.finishArena(true)
			return
		}
		g.strandKitten()
		a.tell(fmt.Sprintf("已救回 %d 只 · 去找%s", a.count, errands[g.rescueCat()].name))
	}
}
