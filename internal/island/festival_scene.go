package island

import (
	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"math"
	"strconv"
)

func arenaPos(p point, y float64) vec { return v(float32(p.X/unit), float32(y), float32(p.Y/unit)) }
func heading(p point) float32         { return float32(math.Atan2(p.X, p.Y)) }
func (g *game) arenaCamera(aspect float32) uniform {
	a := g.play
	o := g.orbit
	center := arenaPos(a.at, .75)
	switch a.mode {
	case race:
		center.Y += float32(a.course[a.count].top)
		center.Z -= 1.22
	case springs:
		center = arenaPos(a.at, 1.06)
	case yard:
		if a.editing {
			o = orbit{pitch: 1.09, distance: 18.8}
			center = v(4.4, .34, -.26)
		}
	default:
		center = arenaPos(point{a.at.X * .25, a.at.Y * .25}, .09)
		o.pitch = max(.86, o.pitch)
		center.Z += 1.19
		if a.mode == excursion && a.page == fireworks {
			center = v(0, 2.16, -.27)
			o.pitch = .37
		}
	}
	if a.bath > 0 {
		o = orbit{pitch: .46, distance: 7.7}
		center = arenaPos(a.at, .75)
	}
	if a.cafe {
		center = arenaPos(point{16, 29}, 1.77)
	}
	x, z := o.relative(0, math.Cos(o.pitch))
	eye := center.Add(v(float32(x), float32(math.Sin(o.pitch)), float32(z)).Scale(float32(o.distance)))
	vp := m.Perspective(.96, aspect, .07, 175).Mul(m.LookAt(eye, center, v(0, 1, 0)))
	light := m.Ortho(-16, 16, -16, 16, .1, 90).Mul(m.LookAt(center.Add(v(-19, 36, 18)), center, v(0, 1, 0)))
	pose := g.pose()
	if a.swing > 0 && (a.mode == crab || a.mode == chase) {
		t := math.Sin(math.Pi * float64(a.swing) / 16)
		if a.mode == crab {
			// Reach on contact, pivot at the shoulders and return to stance.
			t = math.Sin(math.Pi * .5 * float64(a.swing) / 15)
			if a.stage != 3 {
				t *= math.Cos(math.Pi * (1 - float64(a.swing)/11))
			}
			pose.Spine.Y += float32(.16 * t * float64(1-2*(a.combo%2)))
			pose.Bend.X -= float32(t * .16)
			pose.Bend.Z += float32(t * .12)
		}
		if a.mode == chase {
			pose.Spine.X += float32(.39 * t)
			pose.Bend.X = float32(.23 * math.Sin(float64(a.swing)*.44))
		}
		for _, i := range []int{1, 3} {
			if a.mode == crab && a.combo != 3 && i != 1+2*(a.combo%2) {
				continue
			}
			pose.Paws[i].X += float32(t * .76)
			pose.Paws[i].Y += float32(t * .83)
			pose.Paws[i].Z += float32(t * .43)
			pose.Paws[i].W += float32(t * .46)
		}
	}
	if a.mode == rescue && a.swing > 0 {
		pose.Bend.Z -= .31 * float32(math.Sin(math.Pi*float64(a.swing)/19))
	}
	if a.impact > 0 {
		recoil := float32(math.Sin(math.Pi * float64(a.impact) / 15))
		pose.Bend.X -= .19 * recoil
		pose.Spine.X += .2 * recoil
		pose.Bend.Z += .21 * recoil
	}
	if a.quiet {
		pose.Spine.X -= .14
		pose.Bend.X = -.09
	}
	var guest catPose
	if a.mode == rescue || a.mode == yard || a.mode == excursion {
		kitten := game{play: a, gait: a.guest}
		guest = kitten.pose()
	}
	night := float32(0)
	var weather m.Vec4
	if a.mode == excursion {
		switch a.page {
		case hollow, mine, grotto:
			night = .84
		case fireworks, market:
			night = .92
		case snowball:
			weather.W = 1
		case sail:
			weather.X = .72
			weather.Y = .35
		}
	}
	if a.mode == springs {
		night = .49
	}
	if a.cafe {
		night = .12
	}
	return uniform{Weather: weather, GuestSpine: guest.Spine, GuestPaws: guest.Paws, VP: vp, Light: light, Eye: four(eye, night), Hero: four(arenaPos(a.at, 0), float32(g.tick)/60), Time: m.Vec4{Y: float32(math.Abs(g.jump.height)), Z: float32(o.distance)}, catPose: pose}
}

func arenaRing(rgb uint32) *mesh {
	b := &mesh{}
	b.grid(80, 1, func(i, j int) vertex {
		t := float64(i) * math.Pi / 40
		rad := 1 - .068*float64(j)
		return vertex{v(float32(rad*math.Sin(t)), 0, float32(rad*math.Cos(t))), v(0, 1, 0), tint(rgb), 0}
	})
	return b
}

func (r *renderer) arenaScene(g *game) {
	a := g.play
	t := float64(g.tick) / 60
	place := func(name string, p point, y, scale float64, angle float32) {
		kind := float32(0)
		if (a.mode == springs || a.cafe) && (name == "lifeLights" || name == "townLight" || name == "catLamp") {
			kind = 11
		}
		if a.mode == excursion {
			switch name {
			case "sandbar":
				kind = 20 + float32(a.page)
			case "lifeLights", "catLamp", "catGem0", "catGem1", "catGem2", "fxFoam", "fxGold", "fxMint", "fxRed":
				kind = 11
			}
		}
		r.place(name, arenaPos(p, y), float32(scale), angle, kind, 0)
	}
	glow := func(name string, p point, y, radius float64) {
		r.place(name, arenaPos(p, y), float32(radius/unit), 0, 11, 0)
	}
	if a.mode == springs || a.cafe {
		r.districtScene(g, place, glow)
		return
	}
	if a.mode == excursion && (a.page == snowball || a.page == sail) {
		r.place("precipitation", vec{}, 1, 0, 0, 0)
	}
	if a.mode == excursion && a.page <= grotto || a.mode == yard && a.indoor {
		r.place("sea", v(0, -.88, 0), 1, 0, 23, 0)
	} else {
		r.place("sea", v(0, -.88, 0), 1, 0, 2, 0)
		for i := range 16 {
			angle := float64(i) * math.Pi / 8
			dist := 490 + 65*math.Cos(angle*5)
			p := point{dist * math.Sin(angle), dist * math.Cos(angle)}
			if a.mode == race && math.Abs(p.X) < 230 {
				continue
			}
			scale := .62 + .19*math.Sin(angle*3)
			place("gardenDeck", p, -.43, scale, 0)
			for j := range 3 {
				q := p.offset(float64(j-1)*32, math.Sin(angle*8+float64(j))*32)
				place([]string{"tree0", "tree1", "tree3", "tree5"}[(i+j)%4], q, -.44, .64+.21*float64(j), float32(angle))
			}
			if i%3 == 0 {
				place("cottage", p.offset(-32, 41), -.4, .59, float32(angle))
			}
		}
		for i := range 6 {
			p := point{float64(i%2*2-1) * (198 + 26*math.Sin(t*.5+float64(i))), float64(i/2-1) * 210}
			place("boat", p, -.98+.065*math.Sin(t*2+float64(i)), .82, float32(i)+.4)
		}
	}
	if a.mode == excursion {
		h := g.tripScene(place, glow)
		r.outfit(g, arenaPos(a.at, h+g.jump.height), heading(g.dir), catScale)
		if id := g.friendID(); id >= 0 && a.page != sail {
			p := a.at.along(g.dir, -23).offset(14, 0).inside(138)
			r.place([]string{"kitten1", "kitten2", "kitten3"}[id], arenaPos(p, .03), .35, heading(g.dir), 5, -1)
		}
		return
	}
	if a.mode != race && a.mode != yard {
		place("sandbar", point{}, 0, 1, 0)
	}
	hero := arenaPos(a.at, g.jump.height+.025)
	switch a.mode {
	case race:
		for i, p := range a.course {
			name := "catFloat"
			if i%2 == 1 {
				name = "catSunset"
			}
			place(name, p.point, p.top, 1, 0)
			if i == a.count+1 {
				glow("mintRing", p.point, p.top+.075, 26+1.3*math.Sin(t*6))
			}
			if i == len(a.course)-1 {
				place("catFinish", p.point, p.top, 1, 0)
			}
			if i%2 != 0 {
				place("catBuoy", p.offset(float64(1-i%4)*90+43, -22), -.88, .8, 0)
			}
		}
	case chase:
		p := a.target
		place("catClockmouse", p, .04+.12*math.Abs(math.Sin(t*11)), 1.12, heading(a.aim))
		if a.at.distance(p) <= 44 {
			glow("mintRing", p, .044, 21)
		} else {
			glow("sunRing", p, .044, 20)
		}
		if a.swing > 0 {
			glow("mintRing", a.at, .072, 36-float64(a.swing))
		}
	case crab:
		y := .056 + .06*math.Sin(t*6)
		if a.stage == 3 {
			y = -.13
		}
		size := 1.22
		angle := heading(a.aim)
		if a.hit > 0 {
			angle += .095 * float32(math.Sin(t*49))
			y += .12
		}
		body := a.target
		if a.hit > 0 {
			body = body.along(direction(a.at, a.target), 7*math.Sin(math.Pi*float64(a.hit)/13))
		} else if a.stage == 1 {
			body = body.along(a.aim, -5*math.Sin(math.Pi*float64(a.charge)/56))
		} else if a.stage == 2 {
			y += .11 * math.Abs(math.Sin(t*23))
		}
		place("king", body, y, size, angle)
		lift := .16 * math.Sin(t*6)
		if a.stage == 1 {
			lift = .52 + .08*math.Sin(t*24)
		}
		place("claws", body, y+lift, size, angle)
		if a.stage == 3 && a.at.distance(a.target) <= 48 {
			glow("mintRing", a.target, .055, 45)
		}
		if a.stage == 1 || a.stage == 2 {
			for i := 0; i < 12; i++ {
				p := a.target.along(a.aim, float64(i)*16)
				if p.distance(point{}) < 145 {
					glow("coralRing", p, .045, 13)
				}
			}
		}
		if a.stage == 3 {
			for i := range 3 {
				phi := float64(i)*2.094 + t*4
				place("crown", a.target.offset(12*math.Sin(phi), 12*math.Cos(phi)), 2.52, .26, float32(phi))
			}
		}
		if a.stage == 4 {
			glow("coralRing", a.target, .16, a.waveRadius())
		}
		if a.swing > 0 {
			glow("sunRing", a.at, .108, 52-float64(a.swing)*2)
		}
	case rescue:
		place("catBuoy", a.origin, .04, 1.38, 0)
		glow("mintRing", a.origin, .043, 31)
		for i := range 3 {
			p, tick := a.ripple(i)
			glow("coralRing", p, .05, 34)
			glow("coralRing", p, .055, 34*min(1, float64(tick)/114))
			if tick >= 114 {
				for j := range 9 {
					angle := float64(j) * 2 * math.Pi / 9
					place("catSpring", p.offset(24*math.Sin(angle), 24*math.Cos(angle)), .03, .72*math.Sin(math.Pi*float64(tick-113)/19), 0)
				}
			}
		}
	case yard:
		g.homeScene(place)
		if g.Family > 0 {
			r.kitten(g, arenaPos(point{27, 39}, .12))
		}
		if !a.indoor {
			place("gardenDeck", point{}, 0, 1, 0)
			place("cottage", point{0, -119}, 0, .9, 0)
			for i := range 10 {
				side := float64(2*(i%2) - 1)
				p := point{side * 113, float64(i/2-2) * 48}
				if i < 4 {
					place("tree1", p, 0, .93, 0)
				} else {
					place("catDaisies", p, 0, .85, 0)
				}
				place("fence", p.offset(-side*9, 0), 0, .62, math.Pi/2)
			}
		}
		for i := range spots {
			item := g.itemPlacement(i)
			p := item.At
			id := g.decorSlots()[i]
			if a.editing {
				if i/slotsPerPage == a.slot/slotsPerPage {
					glow("sunRing", p, .084, 18)
				}
				if i == a.slot {
					glow("mintRing", p, .056, 25+math.Sin(t*5))
					id = a.choice
				}
			}
			if id > 0 && id < len(furnishings) {
				rise := 0.
				for _, b := range g.bursts {
					if b.kind == placeCue && b.at == p && g.tick-b.start < 17 {
						u := float64(g.tick-b.start) / 17
						rise = .64 * (1 - u*u)
					}
				}
				kind := float32(0)
				if item.Dye != 0 {
					kind = float32(16 + item.Dye)
				}
				r.place(furnishings[id].model, arenaPos(p, .03+rise), 1.14, .15+float32(item.Turn)*math.Pi/4, kind, 0)
			}
		}
	}
	if a.mode == rescue || a.mode == yard && g.visitorID() >= 0 {
		id := g.rescueCat()
		if a.mode == yard {
			id = g.visitorID()
		}
		r.place([]string{"kitten1", "kitten2", "kitten3"}[id], arenaPos(a.target, .024), guestScale, heading(direction(a.target, a.at)), 5, -1)
	}
	r.outfit(g, hero, heading(g.dir), catScale)
}

func (s *scene) arenaCanvas(d *core.Drawing, g *game) {
	a := g.play
	d.SetFillColor(core.RGB(0x51c2d0)).FillRect(0, 0, 1296, 810)
	scale := float32(1.84)
	center := point{}
	if a.mode == race {
		center = point{a.at.X, a.at.Y - 65}
		scale = 2.25
	}
	xy := func(p point) (float32, float32) {
		x := float32(648)
		if a.editing {
			x = 458
		}
		return x + scale*float32(p.X-center.X), 407 + scale*float32(p.Y-center.Y)
	}
	if a.mode == springs || a.cafe {
		s.townCanvas(d, g)
		return
	}
	x, y := xy(point{})
	diskAt := func(q point, r float64, c core.Color) { x, y := xy(q); ring(d, x, y, float32(r)*scale, 4, c) }
	sprite := func(name string, p point, w float32) { x, y := xy(p); s.sprite(d, name, x, y, w) }
	if a.mode != race && !(a.mode == excursion && a.page == sail) {
		disk(d, x, y, scale*152, core.RGB(0xffdb98))
	}
	switch a.mode {
	case excursion:
		g.tripScene(func(name string, p point, h, size float64, _ float32) {
			switch name {
			case "lifePetal":
				return
			case "lifeSnow":
				name = "catSnow"
			case "lifePool":
				name = "catBuoy"
			case "gardenDeck":
				diskAt(p, 33, jade)
				return
			case "fxGold", "fxMint", "fxRed", "fxFoam":
				x, y := xy(p)
				sparkle(d, x, y, 7, gold)
				return
			}
			if _, ok := s.assets[name]; ok {
				sprite(name, p, float32(size*62))
			}
		}, func(name string, p point, h, r float64) {
			c := gold
			if name == "coralRing" {
				c = orange
			} else if name == "mintRing" {
				c = jade
			}
			diskAt(p, r, c)
		})
	case race:
		for i, p := range a.course {
			x, y := xy(p.point)
			disk(d, x, y, 28*scale, jade)
			if i == a.count+1 {
				ring(d, x, y, 28*scale, 5, gold)
			}
			label(d, strconv.Itoa(i), x, y, 22, ivory)
		}
	case yard:
		bg := core.RGB(0xc3dd81)
		if a.indoor {
			bg = core.RGB(0xf2b585)
		}
		panel(d, x-207, y-207, 414, 414, 27, bg)
		if g.FishReady > 0 {
			sprite("fish", point{60, -88}, 63)
		}
		if g.MintReady > 0 {
			sprite("catPot", point{-60, -88}, 67)
		}
		if id := g.visitorID(); id >= 0 {
			x, y := xy(a.target)
			d.DrawImageFrom(s.assets["friends"], float32(id*224), 0, 224, 224, x-34, y-49, 68, 68)
		}
		if a.fishPlay > 0 {
			sprite("catYarn", point{-67, 2}, 40)
		}
		for i := range spots {
			item := g.itemPlacement(i)
			p := item.At
			id := g.decorSlots()[i]
			if a.editing && i == a.slot {
				id = a.choice
				diskAt(p, 24, jade)
			}
			if id > 0 && id < len(furnishings) {
				x, y := xy(p)
				d.Save().Translate(x, y).Rotate(float32(item.Turn) * math.Pi / 4)
				s.sprite(d, furnishings[id].model, 0, 0, 86)
				d.Restore()
			}
		}
	case chase:
		sprite("catClockmouse", a.target, 73)
		diskAt(a.target, 22, jade)
	case crab:
		sprite("catCrab", a.target, 120)
		if a.stage == 1 {
			for i := range 12 {
				diskAt(a.target.along(a.aim, float64(i)*16), 10, orange)
			}
		}
		if a.stage == 4 {
			diskAt(a.target, a.waveRadius(), orange)
		}
	case rescue:
		sprite("catBuoy", a.origin, 100)
		for i := range 3 {
			p, t := a.ripple(i)
			diskAt(p, 34, orange)
			diskAt(p, 34*float64(t)/114, orange)
		}
		x, y = xy(a.target)
		d.DrawImageFrom(s.assets["friends"], float32(g.rescueCat()*224), 0, 224, 224, x-34, y-49, 68, 68)
	}
	x, y = xy(a.at)
	d.Save().Translate(x, y-50*float32(g.jump.height))
	disk(d, 0, 0, 31, ivory)
	s.face(d, g.catIndex(), 0, 0, 71)
	d.Restore()
}
