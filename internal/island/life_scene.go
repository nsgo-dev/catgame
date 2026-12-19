package island

import (
	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"math"
)

func (g *game) expression(p *catPose) (face m.Vec4) {
	t := float64(g.tick) / 60
	wave := float32(math.Sin(t * 5))
	if g.jump.air || g.soaring > 0 || g.dash > 0 {
		return
	}
	switch g.mood() {
	case playful:
		face.X = -.11 + .053*wave
		p.Bend.Z -= .12
		p.Detail.Z += wave * .39
	case startled:
		face.X = .36
		p.Spine.X -= .13
		p.Bend.W += .79
		p.Detail.Z += .13 * wave
	case cross:
		face.X = .32
		p.Detail.Z += .61 * wave
	case sleepy:
		face.X = .21
		face.Y = .81 + .11*wave
		p.Bend.Z += .16
		p.Bend.W += .67
	case curious:
		face.X = -.13
		p.Bend.Z += .092 * wave
		p.Detail.Z -= .18 * wave
	}
	return
}

func (g *game) lifePose(p *catPose) (anim m.Vec4) {
	if g.hidden {
		anim.Y = -1.39
		return
	}
	if g.stalking {
		p.Spine.X = -.31
		p.Bend.X = .12
		p.Bend.Z = -.21
		p.Spine.Y = .18 * float32(math.Sin(float64(g.tick)*.45))
		return
	}
	if g.soaring > 0 || g.leapTicks > 0 {
		progress := float64(g.soaring) / float64(max(1, g.duration))
		if g.leapTicks > 0 {
			progress = float64(g.leapTicks) / float64(g.leapLength)
		}
		t := float32(math.Sin(progress * math.Pi))
		p.Spine.W = t
		p.Bend.X = .31 * float32(math.Cos(progress*math.Pi))
		for i := range p.Paws {
			sign := float32(i%2*2 - 1)
			p.Paws[i].X += sign * .58 * t
			p.Paws[i].Y += .53 * t
			p.Paws[i].Z += sign * .36 * t
		}
		return
	}
	if g.performing == 0 {
		return
	}
	t := float64(148-g.performing) / 148
	weight := float32(min(1, 5*t, 5*(1-t)))
	wave := weight * float32(math.Sin(t*math.Pi*6))
	switch g.gesture {
	case 0:
		p.Bend.Z = -.37 * weight
		p.Spine.Y = .19 * wave
		p.Paws[1].Y += .43*weight + .18*wave
	case 1:
		anim.X = .28 * wave
		p.Bend.Z = .23 * weight
		p.Spine.Y = .29 * wave
	case 2, 9:
		p.Spine.X -= .51 * weight
		p.Bend.Z = .22 * weight
		for _, i := range []int{1, 3} {
			p.Paws[i].X += .56 * weight
		}
		if g.gesture == 9 {
			anim.X = .98 * weight
			anim.Y = -.22 * weight
		}
	case 3:
		anim.X = math.Pi*weight + .14*wave
		anim.Y = -.31 * weight
	case 4:
		for _, i := range []int{1, 3} {
			p.Paws[i].Y += .24*weight + float32(i-2)*.22*wave
		}
		p.Spine.Y = .13 * wave
		p.Bend.X = .16 * weight
	case 5:
		anim.Z = .16 * weight
		p.Bend.Y = .37 * weight
		p.Spine.X += .21 * weight
	case 6:
		p.Paws[1].Y += 1.07 * weight
		p.Paws[1].X += .62 * weight
		p.Bend.Z = .52*weight + .14*wave
	case 7:
		p.Bend.X = .44 * weight
		p.Bend.Z = -.38 * weight
		p.Paws[1].X += .67 * weight
		p.Paws[3].X += .67 * weight
	case 8:
		p.Bend.Z = -.47 * weight
		p.Spine.X += .12 * weight
		anim.W = weight
	case 10:
		p.Spine.Y = .28 * weight
		p.Bend.X = .18 * weight
	}
	return
}
func (g *game) heroAt() vec {
	if m := g.motion; m.mode != 0 {
		if m.mode == diving {
			return arenaPos(m.at, m.alt)
		}
		p := location(m.at)
		p.Y = float32(m.alt)
		return p
	}
	p, h := g.heightPath()
	pos := location(p)
	pos.Y += float32(h)
	return pos
}
func (g *game) lookAngle() float32 {
	angle := heading(g.dir)
	if g.performing > 0 && g.gesture == 10 {
		angle += float32(148-g.performing) * 4 * math.Pi / 148
	}
	return angle
}
func (r *renderer) lifeScene(g *game) {
	t := float64(g.tick) / 60
	w := g.islandWeather()
	for i, p := range g.people {
		if p.at.distance(g.Pos) > 488 {
			continue
		}
		yaw := heading(p.dir)
		step, bob := 0., 0.
		if p.walking {
			step = .21 * math.Sin(t*10+float64(i))
			bob = .08 * math.Abs(step/.21)
		}
		if p.pet > 0 {
			bob = -.31
		}
		base := location(p.at)
		local := func(x, y, z float64) vec {
			return base.Add(v(float32(x*p.dir.Y+z*p.dir.X), float32(y), float32(-x*p.dir.X+z*p.dir.Y)))
		}
		r.place("catKeeper", local(0, .38+bob, 0), 1, yaw, float32(13+i), 0)
		for _, s := range []float64{-1, 1} {
			r.place("lifeBoot", local(.19*s, max(0, s*step*.52), s*step), 1, yaw, 0, 0)
			arm := local(.38*s, 1.19+bob, -s*step)
			if p.pet > 0 {
				arm = local(.24*s, 1.21+.12*math.Sin(9*t), .29)
			}
			r.place("lifeHand", arm, 1, yaw, 0, 0)
		}
		if p.alarm > 72 {
			r.place("fxRed", local(0, 3.11, 0), .24, 0, 11, 0)
		}
		if w.rain > .18 {
			r.place("lifeUmbrella", local(.34, 1.14+bob, .28), 1.08, yaw, 0, 0)
		}
	}
	for i, a := range antics {
		if g.Pos.distance(a.at) > 435 || i == 3 && g.fallen[i] > 0 {
			continue
		}
		at := location(a.at)
		k := float32(0)
		phase := float32(0)
		if g.fallen[i] > 0 {
			k = 12
			phase = min(1, float32(620-g.fallen[i])/20)
			at.Y += .33 * phase
		}
		r.place(a.model, at, []float32{.89, .63, .89, .72}[i], .27, k, phase)
	}
	if g.Pos.distance(route[3].at) < 490 {
		r.place("lifeWall", location(route[3].at), .98, 0, 0, 0)
		for _, i := range []int{1, 5} {
			p := route[i]
			pos := location(p.at)
			pos.Y += float32(p.height)
			r.place("lifeStilt", pos.Add(v(0, -4.47, 0)), 1, 0, 0, 0)
			r.place("lifeWall", pos.Add(v(0, -.98, 0)), .98, 0, 0, 0)
			if i == 5 && !g.SecretRoof {
				r.place("crown", pos.Add(v(0, .5, 0)), .28, 0, 7, 1)
			}
		}
	}
	for i, c := range critters {
		p := g.prey[i]
		if g.respawn[i] != 0 || p.distance(g.Pos) > 428 {
			continue
		}
		at := location(p)
		if i == 0 {
			at.Y += .63 + .21*float32(math.Sin(5*t))
		}
		r.place(c.model, at, .94, float32(t*1.5), 0, 0)
		if g.stalking && p.distance(g.Pos) < 21+float64(g.chargeTicks)*.91 {
			r.place("mintRing", location(p).Add(v(0, .13, 0)), .84, 0, 11, 0)
		}
	}
	if id := g.friendID(); id >= 0 && g.pal != (point{}) {
		dest := g.Pos
		if g.fetch > 0 {
			dest = g.toy
			r.place("catYarn", location(g.toy), 1.14, 0, 0, 0)
		}
		pos := location(g.pal)
		if g.reply > 0 {
			pos.Y += .34 * float32(math.Abs(math.Sin(float64(g.reply)*.1)))
		}
		r.place([]string{"kitten1", "kitten2", "kitten3"}[id], pos, .37, heading(direction(g.pal, dest)), 5, -1)
	}
	if w.rain > .14 {
		for _, p := range pools {
			if p.distance(g.Pos) < 380 {
				r.place("lifePool", location(p).Add(v(0, .02, 0)), 1.23, 0, 0, 0)
			}
		}
	}
	if w.snow > .14 {
		for i, m := range g.marks {
			if m.time != 0 && g.tick-m.time < 198 {
				r.place("lifePrint", location(m.at).Add(v(float32(i%2)*.25-.125, .05, 0)), 1.12, 0, 11, 0)
			}
		}
	}
	if w.cloud > .2 {
		for j := range 28 {
			i := float64(j)
			p := g.Pos.offset(math.Mod(t*29+137*i, 471)-235, 169*math.Sin(43*i))
			y := math.Mod(i*1.7+450-t*.73, 5)
			r.place("lifeLeaf", location(p).Add(v(0, float32(y), 0)), .73, float32(4*t+i), 0, 0)
		}
	}
	slot := (int(g.Tide%uint64(len(forecast)))*2 + g.Clock%tideTicks/frontTicks) % len(forecast)
	if forecast[(slot+len(forecast)-1)%len(forecast)] == shower && g.Clock%frontTicks < 995 {
		p := g.Pos.offset(0, -570)
		r.place("lifeRainbow", location(p).Add(v(0, -1, 0)), 1.91, 0, 11, 0)
	}
}
