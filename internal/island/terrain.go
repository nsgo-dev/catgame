package island

import (
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"sync"
)

func rgb(c uint32) color.RGBA {
	return color.RGBA{R: byte(c >> 16), G: byte(c >> 8), B: byte(c), A: 255}
}
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = min(1, max(0, t))
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t), A: 255}
}

var fields = [...]uint32{0xa5d75d, 0xb3d780, 0xe9b957, 0x72bd75, 0x9ed776, 0xbcdc5c, 0x84d48a}

const sea = 0x219cc9

type landscape struct {
	ground, chart *image.RGBA
	flowers       []point
}

var makeLandscape = sync.OnceValue(func() *landscape {
	result := &landscape{ground: image.NewRGBA(image.Rect(0, 0, width*density, height*density)), chart: image.NewRGBA(image.Rect(0, 0, width, height))}
	rng := rand.New(rand.NewPCG(152, 19))
	// Sample the exact coastline and road distances at world resolution. Interpolate the signed fields before shading to keep shores smooth at the camera scale.
	type sample struct {
		water, trail, sand float64
		grass              color.RGBA
	}
	row := func(y int, line []sample) {
		for x := range line {
			p := point{float64(x), float64(y)}
			shore, r := coast(p), region(p)
			sand := shore - 37
			if r == 4 {
				sand = shore - 119
			}
			line[x] = sample{min(shore, math.Abs(p.X-river(p.Y))-27), roadDist(p), sand, rgb(fields[r])}
		}
	}
	a, b := make([]sample, width+1), make([]sample, width+1)
	row(0, a)
	for y := range height {
		row(y+1, b)
		for x := range width {
			p := point{float64(x), float64(y)}
			q := a[x]
			c := q.grass
			if q.trail < 13 {
				c = rgb(0xffe4a5)
			}
			if q.sand < 0 {
				c = rgb(0xffda91)
			}
			if q.water < 1 {
				c = rgb(0x61cbd5)
			}
			if bridge(p) {
				c = rgb(0xc17c46)
			}
			// Follow the same coast and trail fields as the island, with broken ink contours and a pale watercolor wash.
			grain := math.Sin(float64(47*x+79*y)) * math.Cos(float64(53*y-x))
			ripple := math.Sin(.081*p.X+.029*p.Y) + math.Cos(.08*p.Y)
			if q.water < 1 && !bridge(p) {
				c = mix(rgb(0x358eac), rgb(0x95e1d4), 1+q.water/82)
				if math.Abs(q.water+7+ripple) < 1.4 || math.Abs(q.water+18+ripple*2) < .8 {
					c = mix(c, rgb(0xffffe2), .70)
				}
			} else if !bridge(p) {
				if q.trail >= 13 && q.trail < 16 {
					c = mix(c, rgb(0xad7032), .47)
				}
				if q.water < 7 {
					c = rgb(0xf8de98)
				}
				if q.water < 2.5 {
					c = rgb(0x865638)
				}
			}
			result.chart.SetRGBA(x, y, mix(mix(c, rgb(0xffe8bc), .12+grain*.052), rgb(0x804122), .04*ripple))
			for dy := range density {
				for dx := range density {
					l, u := a[x+dx], b[x+dx]
					field := func(v, w, h, k float64) float64 {
						if dy == 0 {
							return (v + w) * .5
						}
						return (v + w + h + k) * .25
					}
					water := field(q.water, l.water, b[x].water, u.water)
					trail := field(q.trail, l.trail, b[x].trail, u.trail)
					sand := field(q.sand, l.sand, b[x].sand, u.sand)
					u0, v0 := float64(x)+float64(dx)*.5, float64(y)+float64(dy)*.5
					light := math.Sin(u0*.056+v0*.087) + math.Sin(u0*.024-v0*.031) + .45*math.Cos(v0*.36+u0*.19)
					grain := rng.Float64() - .5
					if water <= 0 {
						c = mix(rgb(sea), rgb(0x52dfcd), 1+water/53)
						c = mix(c, rgb(0xb8f4dc), 1+water/9)
						c = mix(c, rgb(0xf6fff1), (water+2.3+light*.6)*.62)
					} else {
						c = mix(q.grass, rgb(0x5ba254), .16-light*.09)
						c = mix(c, rgb(0xe1ee86), .06+light*.095)
						d := min(trail-14+light*1.6+grain*2, sand)
						c = mix(c, rgb(0xd1b566), .87-d*.3)
						c = mix(c, rgb(0xf5ca81), .57-d*.42)
						c = mix(c, rgb(0xffdf9d), .18-d*.052)
						if water < 8 {
							c = mix(rgb(0xffcd83), c, (water-5)/3)
							c = mix(rgb(0xb47d51), c, (water+.3)/4)
						}
						if grain > 0 {
							c = mix(c, rgb(0xffffdb), grain*.13)
						} else {
							c = mix(c, rgb(0x537638), -grain*.11)
						}
					}
					result.ground.SetRGBA(x*density+dx, y*density+dy, c)
				}
			}
		}
		a, b = b, a
	}
	for range 81000 {
		p := point{float64(rng.IntN(width)), float64(rng.IntN(height))}
		if waterDistance(p) < 9 {
			continue
		}
		if roadDist(p) < 16 || coast(p) < 44 || region(p) == 4 && coast(p) < 119 {
			if rng.IntN(6) == 0 {
				daub(result.ground, p, 1.7, .77, 0xd9a460, .72)
				daub(result.ground, p.offset(0, -.5), 1.6, .63, 0xffedbe, .94)
			}
			continue
		}
		if rng.IntN(46) == 0 && roadDist(p) > 25 {
			result.flowers = append(result.flowers, p)
			continue
		}
		c := []uint32{0x498f45, 0xeffd81, 0xffffaa, 0x4ca749}[rng.IntN(4)]
		for j := -1; j < 2; j++ {
			h := 1 + rng.IntN(5)
			for k := range h {
				x, y := int(p.X)*density+j*(1+k/2), int(p.Y)*density-k
				result.ground.SetRGBA(x, y, mix(result.ground.RGBAAt(x, y), rgb(c), .48))
			}
		}
	}
	result.flowers = append(result.flowers, point{865, 692}, point{844, 693}, point{941, 690}, point{1007, 764}, point{984, 764}, point{893, 746}, point{874, 749}, point{1020, 695})
	for i, p := range result.flowers {
		size := float64(flowerSize(i)) / 3
		groundShadow(result.ground, p, size*.57, size*.2, .46)
	}
	for _, p := range layout.props {
		_, size, _ := p.model()
		r := float64(size) * .12
		groundShadow(result.ground, p.offset(.28*r, .67), 1.37*r, .55*r, .33)
		groundShadow(result.ground, p.point, .72*r, .23*r, .45)
		if p.kind != "tree" {
			continue
		}
		groundShadow(result.ground, p.offset(.76*r, -.22*r), 1.64*r, .86*r, .48)
		// daub addresses the high-density ground image in world units. The chart has one pixel per world unit.
		center := point{p.X / density, (p.Y - 5) / density}
		daub(result.chart, center.offset(1, 2), 7, 5, 0x375a43, .72)
		for j := range 3 {
			bough := center.offset(float64(j-1)*2.5, -float64(j%2)*2.5)
			daub(result.chart, bough, 4, 4.5, 0x315f55, .96)
			daub(result.chart, bough.offset(-.5, -.5), 3.5, 4, fields[p.style], 1)
			daub(result.chart, bough.offset(-1.5, -2), 1.5, 1.5, 0xfffaca, .57)
		}
	}
	return result
})

func flowerSize(i int) float32 { return float32(65 + i*23%52) }

// Static shadows belong in the terrain texture. A soft quadratic falloff also blends overlapping tree canopies.
func groundShadow(img *image.RGBA, p point, w, h, strength float64) {
	tint := rgb(0x214134)
	for y := max(0, int((p.Y-h)*density)); y <= min(img.Rect.Max.Y-1, int((p.Y+h)*density)); y++ {
		v := (float64(y)/density - p.Y) / h
		for x := max(0, int((p.X-w)*density)); x <= min(img.Rect.Max.X-1, int((p.X+w)*density)); x++ {
			u := (float64(x)/density - p.X) / w
			if a := 1 - u*u - v*v; a > 0 {
				img.SetRGBA(x, y, mix(img.RGBAAt(x, y), tint, strength*a*a))
			}
		}
	}
}

func daub(img *image.RGBA, p point, w, h float64, tint uint32, strength float64) {
	for y := int((p.Y - h) * density); y <= int((p.Y+h)*density); y++ {
		for x := int((p.X - w) * density); x <= int((p.X+w)*density); x++ {
			u, v := (float64(x)/density-p.X)/w, (float64(y)/density-p.Y)/h
			if d := 1 - u*u - v*v; d > 0 {
				img.SetRGBA(x, y, mix(img.RGBAAt(x, y), rgb(tint), strength*min(1, d*3)))
			}
		}
	}
}
