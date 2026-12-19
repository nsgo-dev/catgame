package island

import (
	"math"
	"math/rand/v2"
	"sync"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func addGrass(out map[string]*mesh, r *rand.Rand) {
	up := v(0, 1, 0)
	wings := &mesh{}
	for _, side := range []float32{-1, 1} {
		root := vertex{vec{}, up, tint(0x102337), 0}
		for i := 0; i < 12; i++ {
			tip := func(j int) vertex {
				a := float64(j) * math.Pi / 6
				w := .084 + .074*float32(math.Cos(a))
				z := .093 * float32(math.Sin(a))
				return vertex{v(side*(w+.38*z), 0, z), up, tint(0x24c8f5), 0}
			}
			wings.tri(root, tip(i), tip(i+1))
		}
	}
	out["butterfly"] = wings
	for i, c := range []uint32{0, 0xfff9dd, 0xff777e, 0xffb620, 0x9b85ff} {
		b := &mesh{}
		for j := 0; j < 14; j++ {
			a := float64(j) * 2.4
			dir := v(float32(math.Sin(a)), 0, float32(math.Cos(a)))
			base := dir.Scale(r.Float32() * .24).Sub(v(0, .035, 0))
			side := v(dir.Z, 0, -dir.X).Scale(.021)
			top := base.Add(dir.Scale(.086)).Add(v(0, .1+r.Float32()*.21, 0))
			b.tri(vertex{base.Sub(side), up, tint(0x67983a), 0}, vertex{base.Add(side), up, tint(0x5f9827), 0}, vertex{top, up, tint(0xcde955), 1})
		}
		if i > 0 {
			for j := 0; j < 3; j++ {
				x := float32(j-1) * .165
				h := .28 + r.Float32()*.22
				middle := v(x, h, x*x*4)
				side := v(.013, 0, 0)
				stem := vertex{middle, up, tint(0x46883d), 1}
				b.tri(vertex{v(x-.02, 0, 0), up, stem.rgb, 0}, vertex{v(x+.02, 0, 0), up, stem.rgb, 0}, stem)
				for k := 0; k < 6; k++ {
					a := float64(k) * math.Pi / 3
					dir := v(float32(math.Cos(a)), float32(math.Sin(a))*.62, float32(math.Sin(a))*.78)
					side = v(-dir.Z, dir.X*.62, dir.X*.78).Scale(.044)
					tip := middle.Add(dir.Scale(.11)).Add(v(0, .035, 0))
					petal := middle.Add(dir.Scale(.069))
					root := vertex{middle, up, tint(0xffb319), 1}
					left := vertex{petal.Add(side), up, tint(c), 1}
					right := vertex{petal.Sub(side), up, tint(c), 1}
					b.tri(root, left, right)
					b.tri(left, right, vertex{tip, up, tint(c), 1})
				}
			}
		}
		out["grass"+string(rune('0'+i))] = b
	}
}

type plant struct {
	name         string
	at           vec
	scale, angle float32
	butterfly    bool
}

type meadowPatch struct {
	bounds m.Sphere
	plants []plant
}

var meadow = sync.OnceValue(func() []meadowPatch {
	r := rand.New(rand.NewPCG(731, 22))
	const side = unit * 4
	const columns = (width + side - 1) / side
	patches := make([]meadowPatch, columns*((height+side-1)/side))
	count := 0
	for range 81000 {
		p := point{r.Float64() * width, r.Float64() * height}
		if waterDistance(p) < 11 {
			continue
		}
		d := roadDist(p)
		if d < 16 {
			continue
		}
		style := 0
		chance := .084
		if d < 28 {
			chance = .39
		}
		if r.Float64() < chance {
			style = 1 + r.IntN(4)
		}
		patch := &patches[int(p.Y)/side*columns+int(p.X)/side]
		at := location(p)
		if len(patch.plants) == 0 {
			patch.bounds.Center = at
		}
		patch.bounds.Radius = max(patch.bounds.Radius, at.Sub(patch.bounds.Center).Len())
		patch.plants = append(patch.plants, plant{"grass" + string(rune('0'+style)), at, .62 + r.Float32()*.59, r.Float32() * 6.28, count%97 == 0})
		count++
	}
	return patches
})

func (r *renderer) collectMeadow(hero, eye vec, u uniform) {
	view := m.FrustumFromMat4(u.VP)
	butterflies := u.Eye.W < .75 && u.Weather.Y+u.Weather.W < .25
	for _, patch := range meadow() {
		bounds := patch.bounds
		reach := 21 + bounds.Radius
		if len(patch.plants) == 0 || bounds.Center.Sub(hero).LenSq() > reach*reach {
			continue
		}
		// Include wind and paw displacement. Flowers and butterflies have separate shadows.
		bounds.Radius += 2
		visible := view.IntersectsSphere(bounds)
		for _, a := range patch.plants {
			if !visible && a.name == "grass0" && !a.butterfly {
				continue
			}
			if a.at.Sub(hero).LenSq() >= 440 || a.at.Sub(eye).LenSq() <= 1.2 {
				continue
			}
			if visible || a.name != "grass0" {
				r.place(a.name, a.at, a.scale, a.angle, 4, 0)
			}
			if a.butterfly && butterflies {
				r.place("butterfly", a.at, 1, a.angle, 10, a.angle)
			}
		}
	}
}
