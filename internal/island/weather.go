package island

import (
	"math"
	"math/rand/v2"

	"github.com/nsgo-dev/nsgo/core"
)

type skyKind int

const (
	sunny skyKind = iota
	cloudy
	shower
	foggy
	snowing
)

type weatherState struct {
	kind                   skyKind
	cloud, rain, fog, snow float32
}

var skies = [...]weatherState{
	{sunny, 0, 0, 0, 0},
	{cloudy, .73, 0, .12, 0},
	{shower, 1, 1, .34, 0},
	{foggy, .42, 0, 1, 0},
	{snowing, .65, 0, .36, 1},
}

// Thirteen fronts and eight slots per island day keep the forecast drifting across local time. Both counters already travel with the save.
var forecast = [...]skyKind{sunny, cloudy, foggy, shower, cloudy, snowing, sunny, foggy, cloudy, shower, sunny, snowing, foggy}

const frontTicks = tideTicks / 2
const transitionTicks = 6 * 60

func (g *game) weather() weatherState {
	if g.play != nil || g.previewing() {
		return skies[sunny]
	}
	phase := g.Clock % tideTicks
	i := (int(g.Tide%uint64(len(forecast)))*2 + phase/frontTicks) % len(forecast)
	a, b := skies[forecast[i]], skies[forecast[(i+1)%len(forecast)]]
	t := float32(max(0, phase%frontTicks-frontTicks+transitionTicks)) / transitionTicks
	t = t * t * (3 - 2*t)
	if t >= .5 {
		a.kind = b.kind
	}
	a.cloud += (b.cloud - a.cloud) * t
	a.rain += (b.rain - a.rain) * t
	a.fog += (b.fog - a.fog) * t
	a.snow += (b.snow - a.snow) * t
	return a
}

// Apply seasonal precipitation consistently to the ambient sound, HUD, terrain and actors.
func (g *game) islandWeather() weatherState {
	w := g.weather()
	if g.motion.mode == diving {
		return skies[sunny]
	}
	if g.play != nil || g.previewing() {
		return w
	}
	if g.season() == 3 {
		w.kind = snowing
		w.snow = max(.4, w.snow, w.rain)
		w.rain = 0
		w.cloud = max(.42, w.cloud)
	} else if g.season() == 1 {
		if w.kind == snowing {
			w.kind = shower
		}
		w.rain = max(w.rain, w.snow)
		w.snow = 0
	}
	return w
}

// One immutable mesh supplies independent seeds and quad corners. The vertex shader wraps the particles around the camera in world space.
func precipitation() *mesh {
	b := &mesh{}
	rng := rand.New(rand.NewPCG(113, 397))
	for range 3800 {
		seed := v(rng.Float32(), rng.Float32(), rng.Float32())
		size := rng.Float32()
		b.grid(1, 1, func(i, j int) vertex {
			return vertex{pos: seed, normal: v(float32(2*i-1), float32(2*j-1), size)}
		})
	}
	return b
}

func weatherIcon(d *core.Drawing, k skyKind, x, y float32, day bool) {
	if k == sunny {
		disk(d, x, y, 7, gold)
		if day {
			for i := range 8 {
				a := float64(i) * math.Pi / 4
				disk(d, x+10*float32(math.Cos(a)), y+10*float32(math.Sin(a)), 1.1, gold)
			}
		} else {
			disk(d, x+3, y-2, 6, oceanInk)
		}
		return
	}
	if k == cloudy {
		disk(d, x+5, y-5, 5, gold)
	}
	if k == foggy {
		for j := range 3 {
			panel(d, x-10+float32(j%2)*4, y-6+float32(j)*5, 17, 2.7, 1.3, moon)
		}
		return
	}
	disk(d, x, y-4, 6, ivory)
	disk(d, x-6, y-2, 4, ivory)
	disk(d, x+6, y-2, 4, ivory)
	panel(d, x-6, y-4, 12, 6, 2, ivory)
	for i := range 3 {
		dx := x + float32(i-1)*6
		if k == snowing {
			sparkle(d, dx, y+6+float32(i%2)*2, 2.6, moon)
		}
		if k == shower {
			d.SetStrokeColor(moon).SetLineWidth(2).BeginPath().MoveTo(dx+1, y+4).LineTo(dx-1, y+9).Stroke()
		}
	}
}

// Canvas fallback for devices without a hardware adapter.
func (g *game) paintWeather(d *core.Drawing) {
	w := g.islandWeather()
	if w.cloud == 0 {
		return
	}
	d.SetFillColor(core.RGBA(0x364877, .27*w.cloud)).FillRect(0, 0, 1296, 810)
	d.SetFillColor(core.RGBA(0xd5e5eb, .35*w.fog)).FillRect(0, 0, 1296, 810)
	if w.rain+w.snow == 0 {
		return
	}
	t := float64(g.tick) / 60
	for i := range 175 {
		q := float64(i)
		scale := .65 + .35*math.Cos(q*123)
		x := float32(math.Mod(q*197.71+120*t*scale, 1320))
		if w.rain > 0 {
			y := float32(math.Mod(q*453.11+t*1040*scale, 845))
			d.SetStrokeColor(core.RGBA(0xe2f6ff, w.rain*.46)).SetLineWidth(float32(scale)*1.45).BeginPath().MoveTo(x, y).LineTo(x+3, y+float32(scale)*31).Stroke()
		} else {
			y := float32(math.Mod(q*453.11+t*138*scale, 825))
			disk(d, x+float32(math.Sin(q+t)*29), y, float32(scale)*3.2, core.RGBA(0xffffff, w.snow*.85))
		}
	}
}
