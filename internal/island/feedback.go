package island

import "math"

// One event anchors both sound and motion at the simulation contact point, including contacts followed by a respawn.
type burst struct {
	kind         cue
	start, ticks int
	at           point
	base         float64
	dir          point
}

func (g *game) sound(id cue) {
	if g.fx != nil {
		playEffect(g.fx.actions[id])
	}
}
func (g *game) action(id cue) {
	p := g.Pos
	if g.play != nil {
		p = g.play.at
	}
	g.emit(id, p, g.jump.height)
}
func (g *game) emit(id cue, p point, y float64) {
	ticks := 26
	switch id {
	case landCue, jumpCue, dashCue, pounceCue:
		ticks = 17
	case blockCue, strikeCue, comboCue, hurtCue:
		ticks = 15
	case saveCue, healCue, placeCue, callCue, splashCue:
		ticks = 38
	}
	g.bursts[g.nextBurst] = burst{id, g.tick, ticks, p, y, g.dir}
	g.nextBurst = (g.nextBurst + 1) % len(g.bursts)
	g.sound(id)
}

// Taper the ends of each swipe so the leading edge reads even when viewed from overhead.
func swipeMesh() *mesh {
	b := &mesh{}
	b.grid(24, 1, func(i, j int) vertex {
		u := float64(i) / 24
		a := (u - .5) * 2.3
		r := 1 - .21*float64(j)*math.Sin(u*math.Pi)
		return vertex{v(float32(math.Sin(a)*r), float32(.32*u), float32(math.Cos(a)*r)), v(0, 1, 0), tint(0xfff9dd), 0}
	})
	return b
}

func dropletMesh() *mesh {
	b := &mesh{}
	b.grid(10, 8, func(i, j int) vertex {
		a, t := float64(i)*math.Pi/5, float64(j-4)*math.Pi/8
		y := math.Sin(t)
		radius := math.Cos(t) * (.72 - .27*y)
		p := v(float32(radius*math.Sin(a)), float32(1.16*y), float32(radius*math.Cos(a)))
		light := float32(.5 + .5*y)
		c := tint(0x19b7e7).Scale(1 - light).Add(tint(0xe8ffff).Scale(light))
		return vertex{p, p.Norm(), c, 0}
	})
	return b
}

func sparkMesh(rgb uint32) *mesh {
	b := &mesh{}
	makeVertex := func(x, y, z float32) vertex { return vertex{v(x, y, z), v(0, 1, 0), tint(rgb), 0} }
	rim := []vertex{makeVertex(.63, 0, 0), makeVertex(0, 0, .63), makeVertex(-.63, 0, 0), makeVertex(0, 0, -.63)}
	for i, p := range rim {
		next := rim[(i+1)%4]
		b.tri(p, makeVertex(0, 1.25, 0), next)
		b.tri(next, makeVertex(0, -1.25, 0), p)
	}
	return b
}

func (r *renderer) actionFX(g *game) {
	for _, b := range g.bursts {
		age := g.tick - b.start
		if age >= b.ticks || age < 0 {
			continue
		}
		center := arenaPos(b.at, b.base)
		if g.play == nil {
			center = location(b.at)
			center.Y = floorHeight(b.at) + float32(b.base)
		}
		u := float64(age) / float64(b.ticks)
		spread := 1 - (1-u)*(1-u)
		place := func(name string, dx, dy, dz, size, yaw float64) {
			r.place(name, center.Add(v(float32(dx), float32(dy), float32(dz))), float32(size), float32(yaw), 11, 0)
		}
		ring, spark := "", "fxGold"
		n, radius, height, size := 12, 1.9, 1.3, .155
		switch b.kind {
		case dashCue, pounceCue, chargeCue:
			for j := range 3 {
				side := float64(j-1) * .43
				trail := spread * 2.3
				place("fxSwipe", b.dir.X*trail+side*b.dir.Y, .19+.19*float64(j), b.dir.Y*trail-side*b.dir.X, 1-u, float64(heading(b.dir)))
			}
			spark, n, radius, height = "fxPearl", 9, .79, .52
		case jumpCue, landCue:
			spark, n, radius, height, size = "fxPearl", 8, 1.1, .46, .091
		case checkpointCue:
			ring = "mintRing"
		case splashCue, waveCue:
			spark, n, radius, height, size = "fxFoam", 22, 2.35, 2.6, .25
			if b.kind == splashCue {
				radius, height, size = 3.45, 3.55, .37
			}
		case strikeCue, comboCue:
			power := 1.
			if b.kind == comboCue {
				power = 1.39
				n = 19
			}
			radius, height, size = 2.43*power, 2.2*power, .25*power
			for j := range 3 {
				place("fxSwipe", 0, -.12+float64(j)*.35, 0, power*(.8+spread)*(1-u*.54), float64(heading(b.dir))+1.6*u-.75)
			}
		case blockCue:
			spark, n, radius, height, size = "fxFoam", 9, 2.5, 1.3, .2
			place("mintRing", 0, 1-u, 0, .9*(1-u), 0)
		case hurtCue:
			spark = "fxRed"
		case healCue, callCue, saveCue:
			ring, spark = "mintRing", "fxMint"
		case placeCue, catchCue, stunCue:
			ring = "sunRing"
		}
		if ring != "" && u < .72 {
			place(ring, 0, .10+.18*u, 0, .35+radius*spread, 0)
		}
		for i := range n {
			a := float64(i)*2.39996 + float64(b.start%37)
			dist := radius * spread * (.69 + .31*math.Cos(3*a))
			y := height*4*u*(1-u)*(.66+.34*math.Sin(7*a)) + .13
			if b.kind == healCue || b.kind == saveCue || b.kind == callCue {
				a += u * 2.7
				y = (2.9 + .63*math.Cos(a*4)) * u
				dist = 1.32 + .46*math.Sin(a)
			}
			color := spark
			if b.kind == splashCue || b.kind == waveCue {
				color = "fxDrop"
			} else if i%3 == 0 {
				color = "fxPearl"
			}
			place(color, dist*math.Cos(a), y, dist*math.Sin(a), size*(1-u*u)*(.81+.26*math.Cos(a)), a+u*4)
		}
	}
}
