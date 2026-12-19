package island

import (
	"math"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

type orbit struct{ yaw, pitch, distance float64 }

const (
	defaultDistance = 8.6
	maxDistance     = 13.5
	meadowPitch     = .205
)

func (o *orbit) turn(dx, dy float64) {
	o.yaw = math.Remainder(o.yaw+dx*.006, math.Pi*2)
	o.pitch = max(-.06, min(1.18, o.pitch+dy*.005))
}
func (o *orbit) zoom(delta float64) { o.distance = min(maxDistance, max(3.3, o.distance+delta*.019)) }
func (o orbit) relative(x, z float64) (float64, float64) {
	s, c := math.Sincos(o.yaw)
	return x*c - z*s, x*s + z*c
}

type uniform struct {
	VP              m.Mat4
	Light           m.Mat4
	Eye, Hero, Time m.Vec4
	Lamp            m.Vec4
	catPose
	Tail         [tailSegments]m.Vec4
	GuestSpine   m.Vec4
	GuestPaws    [4]m.Vec4
	Weather      m.Vec4
	Emote        m.Vec4
	Feeling      m.Vec4
	Coat, Season m.Vec4
	ChildSpine   m.Vec4
	ChildPaws    [4]m.Vec4
}

func four(a vec, w float32) m.Vec4 { return m.Vec4{X: a.X, Y: a.Y, Z: a.Z, W: w} }
func (g *game) camera(aspect float32) uniform {
	if g.play != nil {
		return g.arenaCamera(aspect)
	}
	if g.previewing() {
		// The wardrobe has its own lighting and clock while the island is paused.
		// Leave room for the whiskers through a full turn between the two side panels.
		focus := v(0, .86, 0)
		eye := v(0, 1.8, 5.45)
		vp := m.Perspective(.84, aspect, .045, 160).Mul(m.LookAt(eye, focus, v(0, 1, 0)))
		light := m.Ortho(-3, 3, -3, 3, .1, 40).Mul(m.LookAt(v(-5.4, 8.8, 3.7), vec{}, v(0, 1, 0)))
		rest := game{progress: progress{Pos: sites[0].point}}
		return uniform{VP: vp, Light: light, Eye: four(eye, 0), Hero: four(vec{}, float32(g.uiTick)/60), Time: m.Vec4{W: 1}, catPose: rest.pose()}
	}
	o := g.orbit
	hero := g.heroAt()
	// Fade out vertical tracking near the ground so takeoff and landing don't kick the camera.
	h := float32(g.jump.height)
	target := hero.Add(v(0, 1.08+.28*h*h/(h+.7), 0))
	x, z := o.relative(0, math.Cos(o.pitch))
	ray := v(float32(x), float32(math.Sin(o.pitch)), float32(z))
	distance := float32(o.distance)
	// Shorten the boom when a wall would otherwise come between the player and the camera.
	for _, obj := range g.isle.props {
		if g.motion.mode != 0 || g.perch != 0 || g.soaring > 0 || hidesForCamera(obj.kind) {
			continue
		}
		dx, dz := float32(obj.X-g.Pos.X)/unit, float32(obj.Y-g.Pos.Y)/unit
		rx, rz := float32(obj.rx)/unit, float32(obj.ry)/unit
		if dx*dx+dz*dz > (distance+rx+rz+1)*(distance+rx+rz+1) {
			continue
		}
		for t := float32(.3); t < distance; t += .15 {
			if abs32(dx-ray.X*t) < rx+.18 && abs32(dz-ray.Z*t) < rz+.18 && t*ray.Y < 3.8 {
				distance = max(1.25, t-.25)
				break
			}
		}
	}
	eye := target.Add(ray.Scale(distance))
	p := point{float64(eye.X)*unit + 960, float64(eye.Z)*unit + 720}
	if g.motion.mode == diving {
		eye.Y = max(.4, eye.Y)
	} else {
		eye.Y = max(eye.Y, float32(ground(p))+.4)
	}
	view := m.LookAt(eye, target, v(0, 1, 0))
	vp := m.Perspective(.91, aspect, .045, 160).Mul(view)
	t := float64(g.Clock) * math.Pi / 9000
	night := float32(max(0, -math.Cos(t)))
	sun := v(-.54+.27*float32(math.Sin(t)), .88, .37).Norm()
	light := m.Ortho(-17, 17, -17, 17, .1, 80).Mul(m.LookAt(hero.Add(sun.Scale(40)), hero, v(0, 1, 0)))
	lamp := four(location(beacon).Add(v(0, 3.52, 0)), 0)
	if g.Lit {
		lamp.W = 1
	}
	w := g.islandWeather()
	pose := g.pose()
	emote := g.lifePose(&pose)
	guest := game{play: &arena{}, gait: g.palGait}
	buddy := guest.pose()
	feeling := g.expression(&pose)
	coat := m.Vec4{X: float32(g.wet), Y: float32(g.bend), Z: float32(g.Needs[2]) * .01}
	season := m.Vec4{X: float32(g.season()), Z: 1}
	if g.shake > 0 {
		emote.X += .25 * float32(math.Sin(float64(g.shake)*.87)) * min(1, float32(g.shake)/10)
	}
	if g.motion.mode == gliding {
		pose.Bend.X = .16
		pose.Spine.Y = .1 * float32(math.Sin(float64(g.tick)*.09))
	}
	if g.motion.mode == diving {
		season.W = 1
		night = 0
		lamp.W = 0
		w.rain, w.snow, w.fog, w.cloud = 0, 0, 0, 0
		pose.Bend.X = .11 + .09*float32(math.Cos(float64(g.tick)*.12))
	}
	var child catPose
	if g.Family > 0 && !g.StayingHome {
		guest.gait = g.childGait
		child = guest.pose()
	}
	return uniform{ChildSpine: child.Spine, ChildPaws: child.Paws, Coat: coat, Season: season, Feeling: feeling, Emote: emote, GuestSpine: buddy.Spine, GuestPaws: buddy.Paws, Weather: m.Vec4{X: w.cloud, Y: w.rain, Z: w.fog, W: w.snow}, VP: vp, Light: light, Eye: four(eye, night), Hero: four(hero, float32(g.tick)/60), Time: m.Vec4{X: float32(math.Sin(t)), Y: float32(g.jump.height), Z: distance}, Lamp: lamp, catPose: pose}
}

// Small props and foliage are culled along the sight line instead of shortening the camera boom.
func hidesForCamera(name string) bool {
	return name == "tree" || name == "sign" || name == "fence" || name == "stone"
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

type instance struct{ location, animation m.Vec4 }

func (r *renderer) place(name string, p vec, size, angle, kind, phase float32) {
	b := r.batches[name]
	b.instances = append(b.instances, instance{four(p, size), m.Vec4{X: angle, Y: kind, Z: phase}})
}
func (r *renderer) outfit(g *game, at vec, angle, size float32) {
	style := float32(0)
	if g.catIndex() != 0 {
		style = 1
	}
	if g.Breed == "munchkin" {
		style = 2
	}
	place := func(name string) {
		r.place(name, at, size, angle, 5, 1)
		b := r.batches[name]
		b.instances[len(b.instances)-1].animation.W = style
	}
	place("kitten0")
	for _, id := range g.loadout() {
		if id > 0 {
			place(wardrobe[id].model)
		}
	}
}

func (r *renderer) collect(g *game, u uniform) {
	for _, b := range r.batches {
		b.instances = b.instances[:0]
	}
	hero := g.heroAt()
	eye := v(u.Eye.X, u.Eye.Y, u.Eye.Z)
	boom := v(u.Eye.X-hero.X, 0, u.Eye.Z-hero.Z)
	r.place("sky", v(u.Eye.X, u.Eye.Y, u.Eye.Z), 140, 0, 9, 0)
	if g.play != nil {
		r.actionFX(g)
		r.arenaScene(g)
		return
	}
	if g.previewing() {
		r.place("plinth", vec{}, .79, 0, 0, 0)
		r.outfit(g, v(0, .03, 0), g.spin, .55)
		return
	}
	if g.motion.mode == diving {
		r.undersea(g, hero)
		return
	}
	r.nature(g, hero)
	if u.Weather.Y+u.Weather.W > 0 {
		r.place("precipitation", vec{}, 1, 0, 0, 0)
	}
	r.actionFX(g)
	r.lifeScene(g)
	r.encounterScene(g)
	if g.mouse.remaining > 0 {
		p := location(g.mouse.at)
		p.Y += .04 + .1*float32(math.Abs(math.Sin(float64(g.tick)*.19)))
		r.place("catClockmouse", p, .87, heading(g.mouse.heading), 0, 0)
	}
	for _, s := range outing {
		if g.Pos.distance(s.point) < 700 {
			pos, scale := location(s.point), float32(1)
			switch s.model {
			case "pier":
				pos.Y -= .17
			case "bush":
				scale = .67
			}
			r.place(s.model, pos, scale, 0, 0, 0)
		}
	}
	r.place("land", vec{}, 1, 0, 1, 0)
	r.place("sea", vec{}, 1, 0, 2, 0)
	for index, obj := range g.isle.props {
		if obj.distance(g.travelPoint()) > 1050 {
			continue
		}
		name := obj.kind
		pos := g.isle.propPosition(index)
		delta := pos.Sub(hero)
		along := delta.Dot(boom) / max(.01, boom.Dot(boom))
		closest := delta.Sub(boom.Scale(min(1, max(0, along))))
		radius := float32(.84)
		k := float32(1)
		if name == "tree" {
			k = .8 + float32(int(obj.X*7+obj.Y*9)%43)/75
			radius = max(2.49, 2.7*k)
			if along > .7 {
				radius += .82
			}
		}
		if along > .04 && closest.X*closest.X+closest.Z*closest.Z < radius*radius && hidesForCamera(name) && !(g.jump.height > 0 && (name == "fence" || name == "stone")) {
			continue
		}
		angle, kind := float32(0), float32(0)
		switch name {
		case "tree":
			name = [...]string{"tree0", "tree1", "tree2", "tree3", "tree4", "tree5", "tree6"}[obj.style]
			angle = float32(obj.X)
			kind = 3
		case "fence":
			k = .55
		case "sign":
			k = .58
			angle = -.25
		case "stone":
			k = .69
		case "mill":
			k = .56
			if obj.style == 0 {
				k = .48
			}
			r.place("sails", pos.Add(v(0, 5.32, 1.23).Scale(k)), k, 0, 6, 0)
		case "tower":
			k = .65
			if g.Lit {
				kind = 8
			}
		case "cottage":
			k = .77
			angle = .16
		}
		r.place(name, pos.Sub(v(0, .065, 0)), k, angle, kind, 0)
	}
	for _, y := range bridges {
		pos := location(point{river(y), y})
		pos.Y = .08
		r.place("bridge", pos, 1, 0, 0, 0)
	}
	r.collectMeadow(hero, eye, u)
	for i, p := range fish {
		if !g.Fish[i] && location(p).Sub(eye).LenSq() > 3 {
			r.place("fish", location(p).Add(v(0, .63, 0)), .24, 0, 7, float32(i))
		}
	}
	for i, q := range errands {
		if !g.Found[i] && location(q.lost).Sub(eye).LenSq() > 3 {
			r.place([]string{"bell", "cone", "shell"}[i], location(q.lost).Add(v(0, .52, 0)), .39, 0, 7, float32(i))
		}
		a := float32(math.Atan2(g.Pos.X-q.cat.X, g.Pos.Y-q.cat.Y))
		if i == g.friendID() || location(q.cat).Sub(eye).LenSq() < 3 {
			continue
		}
		r.place([]string{"kitten1", "kitten2", "kitten3"}[i], location(q.cat), .36, a, 5, 0)
	}
	if g.pulse > 0 {
		dist := max(1, g.Pos.distance(g.target))
		for j := 1; j <= 7; j++ {
			q := float64(j) * min(.13, 10/dist)
			p := g.Pos.offset((g.target.X-g.Pos.X)*q, (g.target.Y-g.Pos.Y)*q)
			r.place("crown", location(p).Add(v(0, .34, 0)), .092, 0, 7, float32(j))
		}
	}
	angle := g.lookAngle()
	hero.Y += float32(g.jump.height)
	if g.leapTicks > 0 {
		hero.Y += float32(g.huntHeight())
	}
	if u.Time.Z > 1.55 {
		r.outfit(g, hero, angle, catScale)
	}
}
