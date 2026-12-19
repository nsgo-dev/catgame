package island

import (
	"math"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

const (
	catScale     = .45
	strideLength = 3.74
	stance       = .39
	tailSegments = 30
)

// Integrate along the actual Kiln joint spacing. Each rounded segment and its fur move together, even on bobtails.
func (u *uniform) poseTail(rest []vec) {
	if len(rest) < 2 {
		return
	}
	t := float64(u.Hero.W)
	walk, air := float64(u.Spine.Z), float64(u.Spine.W)
	step := float64(u.Spine.Y) / .042
	travel := walk * (1 - air)
	phase := 1.94*t + .45*math.Sin(.82*t)
	p := rest[0]
	for i := 1; i < len(rest); i++ {
		s := float64(i) / float64(len(rest)-1)
		delay := s * (1.58 - .64*travel)
		sweep := .90*math.Sin(phase-delay) + .2*math.Sin(.73*t-.5*delay)
		curl := s * s * (.84*math.Sin(3.7*t-2.4*s) + .42*math.Cos(1.49*t))
		roll := (sweep+curl)*(1-.55*travel-.78*air) - .14*step + float64(u.Detail.Z)
		lift := .12 + 1.62*s + .66*s*s*s + .23*math.Sin(2.57*t-delay)*s
		lift -= (.22+.52*s)*travel + .27*air + float64(u.Bend.W)*(.4+.6*s)
		x, y := math.Sincos(roll)
		up, back := math.Sincos(lift)
		axis := v(float32(x*up), float32(y*up), float32(-back))
		p = p.Add(axis.Scale(rest[i].Sub(rest[i-1]).Len()))
		u.Tail[i] = four(p.Sub(rest[i]), 0)
	}
}

type gait struct {
	cycle, weight float64
}

func (a *gait) advance(distance float64, leaping bool) {
	if distance == 0 {
		a.weight = max(0, a.weight-.2)
		if a.weight < 1e-6 {
			*a = gait{}
		}
		return
	}
	if leaping {
		return
	}
	a.cycle = math.Mod(a.cycle+distance/(strideLength*unit*catScale), 1)
	a.weight = min(1, a.weight+.35)
}

// A planted paw moves back by exactly the distance the body travels. Match its velocity at both ends of the swing.
func pawPath(phase float64) (forward, lift float64) {
	forward = (stance*.5 - phase) * strideLength
	if phase > stance {
		u := (phase - stance) / (1 - stance)
		forward += u * u * (3 - 2*u) * strideLength
		lift = .31 * math.Pow(math.Sin(math.Pi*u), 2)
	}
	return
}

func floorHeight(p point) float32 {
	y := float32(ground(p))
	if bridge(p) {
		return max(.25, y)
	}
	return y
}

// The four paw records hold ankle Z/Y and knee Z/Y. Their slot is selected by the signs of local X/Z in island.wgsl.
type catPose struct {
	Spine        m.Vec4
	Paws         [4]m.Vec4
	Bend, Detail m.Vec4
}

func (g *game) pose() catPose {
	a := g.gait
	t := a.cycle * math.Pi * 2
	bob := a.weight * (.026 - .069*math.Cos(2*t))
	sway := a.weight * .042 * math.Sin(t)
	action, leap := g.jump.animation()
	bob = bob*(1-leap) + float64(action.balance.X)
	sway *= 1 - leap
	if g.dash > 0 {
		leap = .86 * math.Sin(math.Pi*float64(g.dash)/12)
		action.front.X, action.hind.X = .52, -.52
	}
	pose := catPose{Spine: m.Vec4{X: float32(bob), Y: float32(sway), Z: float32(a.weight), W: float32(leap)}}
	pose.Bend = action.bend
	pose.Detail = m.Vec4{X: action.front.Z, Y: action.hind.Z, Z: action.balance.Y, W: action.balance.Z}
	base := floorHeight(g.Pos)
	for i, offset := range [...]float64{0, .46, .5, .96} {
		side, front := -1., -1.
		if i >= 2 {
			side = 1
		}
		if i%2 == 1 {
			front = 1
		}
		z, lift := pawPath(math.Mod(a.cycle+offset+stance*.5, 1))
		target := action.hind
		if front > 0 {
			target = action.front
		}
		z = z*a.weight*(1-leap) + leap*float64(target.X)
		lift = lift*a.weight*(1-leap) + leap*float64(target.Y)
		if g.dash > 0 {
			lift = 0
		}
		// Sample the surface under each paw, including the raised bridge deck.
		x := side * .36 * unit * catScale
		f := (front*.79 + z + .069) * unit * catScale
		foot := g.Pos.offset(g.dir.X*f+g.dir.Y*x, g.dir.Y*f-g.dir.X*x)
		y := .16 + lift
		if g.play == nil {
			y += min(.3, max(-.3, float64(floorHeight(foot)-base)/catScale)) * (1 - leap)
		}
		// Fold front elbows back and hind knees forward in their sagittal planes.
		dy, dz := 1.3+bob-y, z*.68
		length := max(.001, math.Hypot(dy, dz))
		bend := front * math.Sqrt(max(.012, .62*.62-length*length*.25)) / length
		pose.Paws[i] = m.Vec4{X: float32(z), Y: float32(y), Z: float32(.66*z - dy*bend), W: float32(y + dy*.5 - dz*bend)}
	}
	return pose
}
