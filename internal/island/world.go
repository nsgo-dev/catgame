package island

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
)

const (
	width  = 1920
	height = 1440
	viewW  = 432
	viewH  = 270
)

type point struct{ X, Y float64 }

func (p point) distance(q point) float64  { return math.Hypot(p.X-q.X, p.Y-q.Y) }
func (p point) offset(x, y float64) point { return point{p.X + x, p.Y + y} }

type site struct {
	name string
	point
	building string
}

var sites = [...]site{
	{"晴风草甸", point{960, 720}, "cottage"},
	{"樱花神社", point{660, 265}, "gate"},
	{"枫糖森林", point{335, 630}, "mill"},
	{"松针营地", point{510, 1040}, "tent"},
	{"贝壳海湾", point{1050, 1270}, "boat"},
	{"风车山丘", point{1370, 385}, "mill"},
	{"白帆灯塔", point{1660, 835}, "tower"},
}

var fish = [...]point{
	{1014, 717}, {909, 824}, {1155, 685}, {625, 308}, {793, 185},
	{385, 579}, {250, 710}, {460, 1100}, {710, 970}, {973, 1280},
	{1190, 1185}, {1320, 465}, {1500, 357}, {1690, 926}, {1560, 687},
}

type errand struct {
	name, item, hint string
	cat, lost        point
}

var errands = [...]errand{
	{"团子", "风铃", "帮我找找樱花神社的风铃吧。", point{928, 679}, point{700, 245}},
	{"栗子", "松果", "我把松果落在松针营地了。", point{375, 650}, point{551, 1060}},
	{"奶油", "贝壳", "贝壳海湾有一枚粉色的贝壳。", point{1405, 407}, point{1016, 1252}},
}
var beacon = sites[6].offset(-61, -42)

type progress struct {
	adventure
	festivalSave
	lifeSave
	Pos                point
	Visited            [len(sites)]bool
	Fish               [len(fish)]bool
	Met, Found, Helped [len(errands)]bool
	Lit                bool
	Clock              int
	// Zero values keep older saves at full health with automatic guidance.
	Injury, Tracked int
	Breed           string
}

func count(set []bool) int {
	n := 0
	for _, b := range set {
		if b {
			n++
		}
	}
	return n
}

type prop struct {
	point
	kind   string
	style  int
	rx, ry float64
}
type island struct {
	props     []prop
	positions []vec
}

func (m *island) propPosition(index int) vec {
	if m.positions == nil {
		return location(m.props[index].point)
	}
	return m.positions[index]
}

func region(p point) int {
	best := 0
	for i, s := range sites {
		if s.distance(p) < sites[best].distance(p) {
			best = i
		}
	}
	return best
}

func river(y float64) float64 {
	return 1080 + 46*math.Sin((y-720)/95) + (y-720)*0.13 + 92*math.Exp(-math.Pow((y-519)/107, 2))
}

var bridges = [...]float64{385, 720, 1060}

func bridge(p point) bool {
	for _, y := range bridges {
		if math.Abs(p.Y-y) <= 14 && math.Abs(p.X-river(y)) <= 54 {
			return true
		}
	}
	return false
}

func coast(p point) float64 {
	x, y := p.X-960, p.Y-720
	return (1-math.Hypot(x/860, y/616))*616 + 16*math.Sin(x/46+y/68) + 12*math.Cos(y/40-x/80) + 6*math.Sin(x/18+y/15)
}
func waterDistance(p point) float64 { return math.Min(coast(p), math.Abs(p.X-river(p.Y))-27) }
func land(p point) bool             { return bridge(p) || waterDistance(p) > 4 }

var roads = [][2]point{
	{{960, 720}, {960, 425}}, {{960, 425}, {660, 265}}, {{660, 265}, {335, 630}},
	{{335, 630}, {669, 720}}, {{669, 720}, {960, 720}}, {{335, 630}, {510, 1040}},
	{{510, 1040}, {960, 1060}}, {{960, 1060}, {960, 720}}, {{960, 1060}, {1050, 1270}},
	{{960, 425}, {980, 385}}, {{980, 385}, {1370, 385}}, {{1370, 385}, {1360, 720}},
	{{960, 720}, {1360, 720}}, {{1360, 720}, {1660, 835}}, {{1660, 835}, {1330, 1060}},
	{{960, 1060}, {1330, 1060}}, {{1330, 1060}, {1200, 1230}},
	{{899, 678}, {899, 720}},
}

func roadDist(p point) float64 {
	d := math.Inf(1)
	for _, r := range roads {
		a, b := r[0], r[1]
		x, y := b.X-a.X, b.Y-a.Y
		t := min(1, max(0, ((p.X-a.X)*x+(p.Y-a.Y)*y)/(x*x+y*y)))
		dx, dy := p.X-a.X-x*t, p.Y-a.Y-y*t
		d = min(d, dx*dx+dy*dy)
	}
	return math.Sqrt(d)
}

func makeIsland() *island {
	m := &island{}
	for i, s := range sites {
		p := s.offset(-61, -42)
		if i == 0 {
			p = s.offset(-62, -83)
		}
		m.props = append(m.props, prop{p, s.building, i, 37, 21})
	}
	m.props = append(m.props, prop{point{1010, 502}, "mill", 0, 18, 18})
	for _, p := range []point{{828, 681}, {822, 763}, {1028, 820}, {1170, 784}, {1044, 685}, {800, 647}, {812, 825}, {1155, 652}} {
		m.props = append(m.props, prop{p, "tree", 0, 9, 6})
	}
	for _, p := range []point{{854, 674}, {1014, 624}, {1022, 765}, {1180, 737}, {813, 740}} {
		m.props = append(m.props, prop{p, "fence", 0, 15, 3})
	}
	m.props = append(m.props, prop{point{1000, 671}, "sign", 0, 5, 3}, prop{point{914, 570}, "tree", 1, 9, 6})
	r := rand.New(rand.NewPCG(92, 48))
	clear := func(p point) bool {
		if p.X > 899 && p.X < 1050 && p.Y > 463 && p.Y < 698 {
			return false
		}
		for _, s := range sites {
			if s.distance(p) < 86 {
				return false
			}
		}
		for _, f := range fish {
			if f.distance(p) < 30 {
				return false
			}
		}
		for _, q := range errands {
			if q.cat.distance(p) < 32 || q.lost.distance(p) < 30 {
				return false
			}
		}
		for _, t := range m.props {
			if t.distance(p) < 34 {
				return false
			}
		}
		return true
	}
	for range 4800 {
		p := point{float64(r.IntN(width)), float64(r.IntN(height))}
		if waterDistance(p) < 22 || roadDist(p) < 28 || !clear(p) {
			continue
		}
		kind := "tree"
		if r.IntN(5) == 0 {
			kind = "stone"
		}
		m.props = append(m.props, prop{p, kind, region(p), 9, 6})
	}
	sort.SliceStable(m.props, func(i, j int) bool { return m.props[i].Y < m.props[j].Y })
	m.positions = make([]vec, len(m.props))
	for i, prop := range m.props {
		m.positions[i] = location(prop.point)
	}
	return m
}
func (m *island) canWalk(p point) bool {
	return m.support(p) == 0
}

// Height above terrain needed to clear the obstacle at the paw position.
func (m *island) support(p point) float64 {
	if !land(p) {
		return math.Inf(1)
	}
	if p.distance(outing[0].point) < 17 || p.distance(outing[2].point) < 20 {
		return math.Inf(1)
	}
	for _, q := range errands {
		if p.distance(q.cat) < 21 {
			return math.Inf(1)
		}
	}
	var top float64
	for _, t := range m.props {
		if t.Y > p.Y+25 {
			break
		}
		if math.Abs(t.Y-p.Y) < t.ry+4 && math.Abs(t.X-p.X) < t.rx+5 {
			switch t.kind {
			case "fence":
				top = max(top, 1.08)
			case "stone":
				top = max(top, .8)
			default:
				return math.Inf(1)
			}
		}
	}
	return top
}

type game struct {
	progress
	lifeState
	play      *arena
	fx        *sounds
	bursts    [8]burst
	nextBurst int
	mouse     wildMouse
	board     bool
	activity  int
	orbit
	jump                                 jumpState
	gait                                 gait
	isle                                 *island
	tick, dash, cool, pulse, toast       int
	message                              string
	dir                                  point
	moving, atlas                        bool
	selection                            int
	target                               point
	hover                                string
	character, bag, journal, bagOnTop    bool
	catPage                              int
	browsing                             bool
	item, heal, hurt                     int
	fishing                              int
	reward, bonus, flash, uiTick, opened int
	prize                                string
	bagTab                               int
	folded                               bool
	spin                                 float32
}

// Collision and scenery share one immutable layout.
var layout = makeIsland()

func newGame() *game {
	g := &game{isle: layout, dir: point{0, -1}, orbit: orbit{pitch: meadowPitch, distance: defaultDistance}}
	g.Pos = sites[0].point
	g.Visited[0] = true
	return g
}
func (g *game) say(s string) { g.message = s; g.toast = 174 }
func (g *game) discover() {
	for i, s := range sites {
		if !g.Visited[i] && s.distance(g.Pos) < 82 {
			g.Visited[i] = true
			g.say("发现 " + s.name + " · 已解锁旅行")
		}
	}
	g.collectFish(15)
	for i, q := range errands {
		if !g.Found[i] && q.lost.distance(g.Pos) < 17 {
			g.Found[i] = true
			g.say("找到" + q.item + " · 带给" + q.name)
		}
	}
}

func (g *game) collectFish(radius float64) {
	for i, f := range fish {
		if !g.Fish[i] && f.distance(g.Pos) < radius {
			g.Fish[i] = true
			g.say(fmt.Sprintf("金鱼干  %d / %d", count(g.Fish[:]), len(fish)))
			if count(g.Fish[:]) == len(fish) {
				g.say("集齐金鱼干 · 获得星星王冠")
			}
		}
	}
}

func (g *game) interact() {
	if i := g.station(); i >= 0 {
		g.useStation(i)
		return
	}
	for i, q := range errands {
		if q.cat.distance(g.Pos) > 35 {
			continue
		}
		g.Met[i] = true
		switch {
		case g.Helped[i]:
			g.say(q.name + "  今晚一起看海吧！")
		case g.Found[i]:
			g.Helped[i] = true
			if g.Tracked == i+1 {
				g.Tracked = 0
			}
			g.say(q.name + "  谢谢你！送你一颗星火。")
			if count(g.Helped[:]) == len(errands) {
				g.say("星火集齐 · 去白帆灯塔点灯")
			}
		default:
			g.say(q.name + "  " + q.hint)
		}
		return
	}
	if beacon.distance(g.Pos) < 36 {
		if count(g.Helped[:]) == len(errands) {
			g.Lit = true
			g.orbit = orbit{yaw: math.Atan2(beacon.X-g.Pos.X, g.Pos.Y-beacon.Y), pitch: -.04, distance: max(8.8, g.distance)}
			g.say("灯塔亮了！小猫们终于能回家了。")
		} else {
			g.say("帮助三只小猫，收集星火点亮灯塔。")
		}
		return
	}
	g.pulse = 150
	if g.level() >= 2 {
		g.collectFish(48)
	}
	g.target, g.message = g.guide()
	g.toast = 150
}

func (g *game) objective(i int) (point, string) {
	q := errands[i]
	if g.Found[i] {
		return q.cat, "把" + q.item + "交给" + q.name
	}
	if g.Met[i] {
		return q.lost, "去找" + q.item
	}
	return q.cat, "去找" + q.name
}

func (g *game) guide() (point, string) {
	if g.Tracked == picnicQuest {
		return g.picnicGoal()
	}
	best := math.Inf(1)
	priority := 0
	var dest point
	var msg string
	for i := range errands {
		if g.Helped[i] {
			continue
		}
		p, s := g.objective(i)
		if g.Tracked == i+1 {
			return p, s
		}
		rank := 0
		if g.Found[i] {
			rank = 2
		} else if g.Met[i] {
			rank = 1
		}
		if d := p.distance(g.Pos); rank > priority || rank == priority && d < best {
			priority = rank
			dest, msg, best = p, s, d
		}
	}
	if msg != "" {
		return dest, msg
	}
	if !g.Lit {
		return beacon, "点亮白帆灯塔"
	}
	for i, f := range fish {
		if !g.Fish[i] && f.distance(g.Pos) < best {
			dest, msg, best = f, "寻找金鱼干", f.distance(g.Pos)
		}
	}
	if msg != "" {
		return dest, msg
	}
	for i, s := range sites {
		if !g.Visited[i] {
			return s.point, "探索" + s.name
		}
	}
	return sites[0].point, "全岛探索完成 · 回家看看吧"
}
func (g *game) travel() {
	if !g.Visited[g.selection] {
		return
	}
	g.Pos = sites[g.selection].point
	g.yaw, g.pitch = -.61, .145
	if g.selection == 0 {
		g.yaw, g.pitch = 0, meadowPitch
	}
	g.dir.X, g.dir.Y = g.relative(0, -1)
	g.closePanels()
	g.dash, g.pulse = 0, 0
	g.fishing = 0
	g.gait = gait{}
	g.jump = jumpState{}
	g.moving = false
	g.say("抵达 " + sites[g.selection].name)
}

const healCooldown = 12 * 60

func (g *game) hp() int {
	if g.inField() {
		return max(0, g.maxHP()-g.play.damage)
	}
	return max(0, g.maxHP()-g.Injury)
}
func (g *game) paused() bool {
	return g.handbook || g.book || g.wheel || g.atlas || g.journal || g.character || g.bag || g.festivalPaused()
}
func (g *game) previewing() bool { return g.character && !g.journal && !g.atlas }
func (g *game) closePanels() {
	g.character, g.bag, g.journal, g.atlas, g.browsing = false, false, false, false, false
}

func (g *game) step(dx, dy float64) {
	if g.paused() {
		return
	}
	if g.play != nil {
		g.stepArena(dx, dy)
		return
	}
	g.tick++
	g.reward = max(0, g.reward-1)
	g.Regrow = max(0, g.Regrow-1)
	g.Feast = max(0, g.Feast-1)
	if g.fishing > 0 {
		g.fishing++
		if g.fishing > 330 || dx != 0 || dy != 0 || g.dash > 0 || g.jump.buffer > 0 {
			g.fishing = 0
			g.say("已收起鱼竿")
		}
	}
	g.Clock = (g.Clock + 1) % (60 * 300)
	g.advanceTide()
	g.roamMouse()
	g.toast = max(0, g.toast-1)
	g.cool = max(0, g.cool-1)
	g.heal = max(0, g.heal-1)
	g.hurt = max(0, g.hurt-1)
	g.pulse = max(0, g.pulse-1)
	g.stepNature()
	if g.motion.mode != 0 {
		g.stepTravel(dx, dy)
		return
	}
	if g.stepLife(dx, dy) {
		return
	}
	takeoff := g.jump.launch()
	if takeoff {
		g.action(jumpCue)
		g.dash = 0
	}
	speed := 1.52 * g.pace()
	if g.stalking {
		speed *= .39
	}
	if g.talent() == 2 && g.islandWeather().snow > .4 {
		speed *= 1.23
	}
	wish := point{}
	dashing := g.dash > 0
	if dashing {
		speed = 4.5
		g.dash--
		wish = g.dir
	} else if n := math.Hypot(dx, dy); n > 0 {
		wish = point{dx / n, dy / n}
	}
	move := g.jump.steer(wish, takeoff)
	if n := math.Hypot(move.X, move.Y); n > .001 {
		g.dir = point{move.X / n, move.Y / n}
	}
	start := g.Pos
	if move == (point{}) && !g.jump.air {
		g.gait.advance(0, false)
		g.moving = false
		return
	}
	for _, p := range []point{{move.X * speed, 0}, {0, move.Y * speed}} {
		if p == (point{}) {
			continue
		}
		next := g.Pos.offset(p.X, p.Y)
		if g.isle.support(next) <= g.jump.height {
			g.Pos = next
		}
	}
	if g.jump.air || g.jump.height > 0 {
		g.jump.integrate(float64(floorHeight(g.Pos)-floorHeight(start)), g.isle.support(g.Pos))
		if g.jump.landing == landingTicks {
			g.action(landCue)
			g.lessonDone(1)
		}
	}
	distance := start.distance(g.Pos)
	if dashing && distance == 0 {
		g.dash = 0
		if g.Feast == 0 {
			g.Injury = min(g.maxHP(), g.Injury+10)
			g.hurt = 25
			g.action(hurtCue)
			g.say("撞到了！  生命 −10")
			if g.hp() == 0 {
				g.say("暂时无法冲刺 · 按 Q 治愈")
			}
		}
	}
	g.moving = distance > 0
	g.gait.advance(distance, g.jump.air || g.dash > 0)
	before := g.progress
	g.discover()
	g.noteRewards(before)
	if g.mouse.remaining > 0 && (dashing || g.jump.landing == landingTicks) && g.Pos.distance(g.mouse.at) < 22 && g.jump.height < .7 {
		g.mouse.remaining = 0
		g.Coins += 8
		g.action(catchCue)
		g.say("扑到发条鼠！  爪印币 +8")
	}
}

func (g *game) key(k string) {
	if g.seasonsKey(k) {
		return
	}
	if g.lifeKey(k) {
		return
	}
	if g.board || g.play != nil {
		g.festivalKey(k)
		return
	}
	if !g.paused() {
		switch k {
		case "f":
			g.openBoard()
			return
		case "h":
			g.startArena(yard)
			return
		}
	}
	if g.previewing() {
		switch k {
		case "left", "a", "right", "d":
			current := g.catIndex()
			left := k == "left" || k == "a"
			next := current + 1
			if left {
				next = current - 1
			}
			if g.browsing && current/12 != g.catPage {
				next = g.catPage * 12
				if left {
					next += 11
				}
			}
			g.chooseCat(next)
			return
		case "up", "down":
			g.browsing = true
			step := 1
			if k == "up" {
				step = -1
			}
			g.catPage = (g.catPage + step + len(catGroups)) % len(catGroups)
			return
		case "enter":
			g.browsing = !g.browsing
			g.catPage = g.catIndex() / 12
			return
		}
	}
	if k == "escape" {
		switch {
		case g.atlas:
			k = "m"
		case g.journal:
			k = "j"
		case g.bag && (!g.character || g.bagOnTop):
			k = "b"
		case g.browsing:
			g.browsing = false
			return
		case g.character:
			k = "c"
		default:
			k = "m"
		}
	}
	switch k {
	case "c", "b", "j", "m":
		g.hover = ""
		g.opened = g.uiTick
	}
	switch k {
	case "c", "b":
		covered := g.atlas || g.journal
		g.atlas, g.journal = false, false
		if k == "c" {
			if !g.character {
				g.spin = -.48
				g.catPage = g.catIndex() / 12
			}
			g.character = covered || !g.character
			g.browsing = false
			g.bagOnTop = false
		} else {
			g.bag = covered || !g.bag
			g.bagOnTop = g.bag
		}
		return
	case "j":
		g.atlas = false
		g.journal = !g.journal
		return
	case "m":
		g.journal = false
		g.atlas = !g.atlas
		g.selection = slices.Index(g.Visited[:], true)
		if i := region(g.Pos); g.Visited[i] {
			g.selection = i
		}
		return
	}
	if g.paused() && !g.atlas {
		return
	}
	if g.atlas {
		switch k {
		case "a", "left", "w", "up":
			g.selection = (g.selection + len(sites) - 1) % len(sites)
		case "d", "right", "s", "down":
			g.selection = (g.selection + 1) % len(sites)
		case "e", "enter":
			g.travel()
		}
		return
	}
	switch k {
	case "e":
		before := g.progress
		g.interact()
		g.noteRewards(before)
	case "space":
		g.jump.buffer = 7
	case "shift":
		if g.hp() == 0 {
			g.say("按 Q 治愈后再冲刺")
			return
		}
		if g.cool == 0 && (!g.jump.air || g.talent() == 3) {
			g.dash = 12
			g.action(dashCue)
			g.cool = g.dashDelay()
		}
	case "q":
		if g.heal > 0 {
			return
		}
		if g.Injury == 0 {
			g.say("生命已满")
			return
		}
		hp := min(g.healPower(), g.Injury)
		g.Injury -= hp
		g.heal = healCooldown
		g.action(healCue)
		g.say(fmt.Sprintf("治愈  +%d", hp))
	}
}
