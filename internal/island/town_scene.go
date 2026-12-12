package island

import "math"

func (r *renderer) districtScene(g *game, place stageObject, glow stageGlow) {
	a := g.play
	t := float64(g.tick) / 60
	if a.cafe {
		r.place("sea", v(0, -1, 0), 1, 0, 23, 0)
		place("lifeRoom", point{}, 0, 1, 0)
		for j := range 5 {
			place("lifeWall", point{float64(j-2) * 71, -126}, 3.71, 1.54, 0)
			place("lifeWall", point{float64(j-2) * 71, -126}, 5.17, 1.54, 0)
		}
		place("catInn", point{-185, -91}, -.2, 1.2, .84)
		for _, x := range []float64{-86, 86} {
			place("catBench", point{x, -44}, .06, 1.27, 0)
			place("catTable", point{x, -14}, .08, 1.23, 0)
			place("catDaisies", point{x, -12}, 1.81, .92, 0)
			place("catPerch", point{x, -91}, .08, 1.1, 0)
		}
		for i := range 4 {
			place("lifeLights", point{float64(i*60 - 90), -111}, 2.17, 1.92, 0)
		}
		for i := range 3 {
			place("lifeWall", point{float64(i-1) * 50, 47}, .08, 1.12, 0)
		}
		for i := range 5 {
			place("catLamp", point{float64(i-2) * 41, -22}, 3.78+.09*math.Sin(float64(i)+t), .68, 0)
		}
		place("catCake", point{-63, 47}, 1.26, .82, 0)
		place("catLatte", point{-45, 47}, 1.26, .65, 0)
		place("catBerries", point{47, 47}, 1.26, 1.24, 0)
		place(drinks[g.orderID()].art, point{5, 48}, 1.27, 1.18, float32(t*.41))
		if a.brewing > 0 {
			r.steam(point{5, 48}, 2.21, t, 4)
		}
		place("catCushion", a.at, .04, 1.24, 0)
		r.outfit(g, arenaPos(a.at, .43), .16, .76)
		r.person(g.customer(), point{15, 74}, math.Pi, t)
		for j := range 2 {
			r.place([]string{"kitten1", "kitten2"}[j], arenaPos(point{float64(j*2-1) * 86, -41}, 1.29), .39, .18, 5, 0)
		}
		return
	}
	r.place("sea", v(0, -.31, 0), 1, 0, 2, 0)
	for _, s := range []float64{-1, 1} {
		place("gardenDeck", point{0, s * 327}, -.16, 1.80, 0)
		for i := range 9 {
			for j := range 4 {
				place("townPavers", point{float64(i-4) * 54, s * float64(63+j*53)}, -.08, 1.94, 0)
			}
		}
		for i := range 8 {
			x := float64(i-4) * 62
			place("tree1", point{x, s * 321}, -.09, 1.33, float32(i))
			place("tree3", point{s * 226, x}, -.15, 1.52, float32(x))
			place("stone", point{s * 200, x}, -.12, 1.58, 0)
		}
		for j := range 5 {
			p := point{s * float64(54+j*33), 36}
			place("stone", p, -.44, .69, float32(j))
			place("stone", point{p.X, -36}, -.4, .7, float32(j))
			place("lifeHerb", p.offset(3, 6), .03, 1.05, 0)
		}
		for j := range 4 {
			p := point{s * 49, float64(j*87 - 128)}
			place("townLight", p, .01, 1.26, float32(math.Pi*(s+1)*.5))
			place("catDaisies", p.offset(0, 5), .01, .71, 0)
		}
	}
	place("townBridge", point{}, -.14, 1, 0)
	place("catInn", point{0, -219}, -.04, 1.17, 0)
	place("catInn", point{181, 129}, -.04, 1.05, -math.Pi/2)
	place("catInn", point{-183, 138}, -.04, 1.12, math.Pi/2)
	place("catStall", point{138, -147}, 0, 1.53, -.29)
	place("catTable", point{115, 145}, 0, .83, .16)
	place("catLatte", point{115, 145}, 1.13, .96, 0)
	place("catBath", district[hotBath].at, 0, 1.09, 0)
	r.steam(district[hotBath].at, .33, t, 13)
	place("catCharm", district[lanternCourt].at, 0, 1.19, 0)
	for j := range 6 {
		theta := t*(.37+float64(j)*.033) + float64(j)
		p := point{110 + 48*math.Sin(theta), 17 * math.Cos(theta*1.37)}
		if a.toastTime > 0 {
			p = point{108 + 16*math.Sin(theta*2), -19 + 9*math.Cos(theta*2)}
		}
		if a.toastTime > 0 {
			glow("mintRing", p, -.22, 5+float64((a.elapsed+j*7)%35)*.21)
		}
		place("catKoi", p, -.31+.04*math.Sin(t*3+theta), .61, float32(theta))
	}
	for i, p := range []point{{-22, -160}, {94, 80}, {130, -60}} {
		r.person(i, p, heading(direction(p, a.at)), t)
	}
	if g.SpringsStory >= len(story) {
		for j := range 22 {
			phase := float64(j) * 2.4
			p := point{120 * math.Sin(phase), float64(j%3-1) * 85}
			place("catLamp", p, 3.9+.6*math.Sin(t+phase), .67, 0)
		}
	}
	if id := g.storyTarget(); id >= 0 && a.bath == 0 {
		at := district[id].at
		glow("sunRing", at, .27, 34+2*math.Sin(4*t))
		r.place("fxGold", arenaPos(at, 2.35+.19*math.Sin(3*t)), .43, 0, 11, 0)
	}
	if id := g.friendID(); id >= 0 {
		r.place([]string{"kitten1", "kitten2", "kitten3"}[id], arenaPos(a.at.offset(-16, 10), .08), .37, heading(g.dir), 5, 0)
	}
	h := .03 + g.jump.height
	if a.bath > 0 {
		h = -.34 + .055*math.Sin(4*t)
	}
	r.outfit(g, arenaPos(a.at, h), heading(g.dir), catScale)
}
func (r *renderer) person(id int, at point, yaw float32, t float64) {
	base := arenaPos(at, 0)
	r.place("catKeeper", base.Add(v(0, .38+.024*float32(math.Sin(t*3)), 0)), 1, yaw, float32(13+id), 0)
	for _, side := range []float32{-1, 1} {
		x, z := float32(math.Cos(float64(yaw)))*side, -float32(math.Sin(float64(yaw)))*side
		r.place("lifeBoot", base.Add(v(.19*x, 0, .19*z)), 1, yaw, 0, 0)
		r.place("lifeHand", base.Add(v(.38*x, 1.19, .38*z)), 1, yaw, 0, 0)
	}
}
func (r *renderer) steam(center point, y, t float64, n int) {
	for j := range n {
		k := float64(j)
		f := math.Mod(t*.51+k*.37, 1)
		p := center.offset(math.Sin(k*1.91)*float64(n)+f*7, math.Cos(4*k)*float64(n))
		if n > 4 {
			p = center.offset(32*math.Cos(k*2.4)+5*math.Sin(f*4), 25*math.Sin(k*2.4))
		}
		r.place("townSteam", arenaPos(p, y+1.55*f), float32((.095+float64(n)*.007)*math.Sin(math.Pi*f)), 0, 16, 0)
	}
}
func (r *renderer) encounterScene(g *game) {
	if g.IslandEvent == 0 {
		return
	}
	p := g.incidentAt()
	at := location(p).Add(v(0, .14, 0))
	r.place("sunRing", at, 1.12, 0, 11, 0)
	if g.EventStep != 0 && g.IslandEvent != 2 {
		p = g.Pos.offset(17, 9)
		at = location(p)
	}
	switch g.IslandEvent {
	case 1:
		r.place("kitten3", at, .28, heading(direction(p, g.Pos)), 5, 0)
	case 2:
		r.place("fxRed", at, .29, 0, 11, 0)
	case 3:
		r.place("catLamp", at, .71, 0, 7, 1)
	}
}
