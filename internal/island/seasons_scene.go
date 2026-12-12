package island

import "math"

func (g *game) kitIndex() int {
	for i, c := range cats {
		if c.ID == g.KitBreed {
			return i
		}
	}
	return 0
}
func (r *renderer) kitten(g *game, p vec) {
	size := .22 + .0018*float32(g.growth())
	phase, dir := float32(-2), direction(g.child, g.Pos)
	if g.play != nil {
		phase = 0
		dir = direction(point{27, 39}, g.play.at)
	}
	r.place("child", p, size, heading(dir), 5, phase)
	b := r.batches["child"]
	b.instances[len(b.instances)-1].animation.W = 3 + float32(g.Family)
}
func (r *renderer) nature(g *game, hero vec) {
	if g.Family != 0 && !g.StayingHome && g.motion.mode == 0 && g.child != (point{}) {
		r.kitten(g, location(g.child))
	}
	t := float64(g.tick) / 60
	if g.shake > 0 {
		for i := range 17 {
			a := float64(i) * 2.4
			q := float32(math.Mod(t*2+a, 1))
			r.place("seaBubble", hero.Add(v(float32(math.Cos(a))*q, .6+2.4*q-2.5*q*q, float32(math.Sin(a))*q)), .37, 0, 0, 0)
		}
	}
	for i, p := range seasonalSpots {
		if p.distance(g.travelPoint()) > 620 {
			continue
		}
		pos := location(p)
		switch g.season() {
		case 0:
			r.place("catCherry", pos, .62, float32(i), 0, 0)
		case 1:
			if g.darkOutside() {
				for j := range 14 {
					a := float64(i+j*11) + t*.63
					r.place("fxGold", pos.Add(v(float32(1.8*math.Sin(a)), float32(.8+.45*math.Cos(a*3)), float32(1.6*math.Cos(a)))), .06+.04*float32(math.Sin(a*2)), 0, 11, 0)
				}
			}
		case 2:
			for j := -1; j <= 1; j++ {
				r.place("catPumpkin", location(p.offset(float64(j)*12, math.Abs(float64(j))*6)), .7-.21*abs32(float32(j)), float32(i+j), 0, 0)
			}
		case 3:
			r.place("catSnow", pos, .8, 0, 0, 0)
		}
	}
	switch g.motion.mode {
	case gliding:
		if !g.motion.folding {
			r.place("catKite", hero, .92, heading(g.dir), 0, 0)
		}
		for i, p := range thermals {
			at := location(p)
			at.Y = float32(gateHeight(i))
			r.place("windGate", at, 1, heading(direction(p, thermals[(i+1)%len(thermals)])), 0, 0)
		}
	case railway:
		r.express(g)
	}
}
func railPos(p point) vec { pos := location(p); pos.Y = 10.5; return pos }
func (r *renderer) express(g *game) {
	for leg := range lineStops {
		t := float64(leg)
		const segments = 14
		for j := range segments {
			a := railAt(t + float64(j)/segments)
			b := railAt(t + float64(j+1)/segments)
			delta := direction(a, b)
			length := a.distance(b)
			mid := railPos(a.along(delta, length/2))
			r.place("railTrack", mid, float32(length/(unit*4)), heading(delta), 0, 0)
			if j%3 == 0 {
				r.place("railPost", railPos(a), 1, heading(delta), 0, 0)
			}
		}
	}
	t := g.motion.railTime()
	for j := -1; j <= 1; j++ {
		car := railCar(t, j)
		pos := railPos(railAt(car))
		yaw := heading(direction(railAt(car-.01), railAt(car+.01)))
		if j == 1 {
			r.place("catExpress", pos, 1, yaw, 0, 0)
			for n := range 6 {
				q := float32(math.Mod(float64(n)/6+float64(g.tick)/72, 1))
				r.place("fxPearl", pos.Add(v(0, 3+q*2, 0)), .11+q*.12, 0, 0, 0)
			}
		} else {
			r.place("railCart", pos, 1, yaw, 0, 0)
			if j < 0 {
				r.place("kitten1", pos.Add(v(0, .88, 0)), .38, yaw, 5, 0)
			}
		}
	}
}
func (r *renderer) undersea(g *game, hero vec) {
	t := float64(g.tick) / 60
	r.place("sandbar", vec{}, 2.95, 0, 0, 0)
	r.place("seaWreck", v(1.65, .05, -7.4), .91, .45, 0, 0)
	for i := range 66 {
		a := float64(i) * 2.4
		rad := float32(3 + i%10)
		p := v(rad*float32(math.Cos(a)), .09, rad*float32(math.Sin(a)))
		if i%3 == 0 {
			r.place("lifeCoral", p, 1, float32(a), 0, 0)
		} else {
			r.place("seaWeed", p, .67+.19*float32(i%4), float32(a+.13*math.Sin(t+a)), 0, 0)
		}
		if i%2 == 0 {
			p.Y += float32(math.Mod(t*.74+a, 10))
			r.place("seaBubble", p, .55, 0, 0, 0)
		}
	}
	for i, p := range reef {
		pos := arenaPos(p.point, 8-p.depth)
		switch i {
		case 0:
			r.place("catJelly", pos.Add(v(0, .29*float32(math.Sin(t*2)), 0)), 1, 0, 0, 0)
		case 1:
			r.place("catStarfish", pos.Add(v(0, -.8, 0)), 1.45, .5, 0, 0)
		case 2:
			r.place("catWhale", pos.Add(v(float32(math.Sin(t)), 0, 0)), .92, 1.1+.32*float32(math.Sin(t)), 0, 0)
		case 3:
			r.place("lifeCoral", arenaPos(p.point, .1), 2.2, 0, 0, 0)
		}
		if !g.Seen[8+i] {
			r.place("fxGold", pos.Add(v(0, 1.4, 0)), .19, 0, 7, 0)
		}
	}
	for i := range 18 {
		a := t*.51 + float64(i)*.33
		r.place("fish", v(float32(6*math.Cos(a)), float32(3+i%4)+.24*float32(math.Sin(a)), float32(6*math.Sin(a))), .46, float32(-a), 0, 0)
	}
	r.outfit(g, hero, heading(g.dir), catScale)
	r.place("catMask", hero.Add(v(float32(g.dir.X)*.67, .83, float32(g.dir.Y)*.67)), .91, heading(g.dir), 0, 0)
}
