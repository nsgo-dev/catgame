package island

import (
	"image"
	"image/draw"
	"image/png"
	"path"
	"strings"
	"sync"

	"github.com/nsgo-dev/catgame/assets"

	"github.com/nsgo-dev/nsgo/core"
)

var models = sync.OnceValue(func() map[string]core.ImageSource {
	return loadModels(browserPNG)
})

// The web image cache keeps immutable PNGs. Only the padded atlas needs pixel access.
func loadModels(encoded func([]byte) core.ImageSource) map[string]core.ImageSource {
	textures := make(map[string]core.ImageSource)
	files, err := assets.Files.ReadDir("art")
	if err != nil {
		panic(err)
	}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".png")
		file := path.Join("art", f.Name())
		if encoded != nil && name != "relics" {
			data, err := assets.Files.ReadFile(file)
			if err != nil {
				panic(err)
			}
			textures[name] = encoded(data)
			continue
		}
		src, err := assets.Files.Open(file)
		if err != nil {
			panic(err)
		}
		img, err := png.Decode(src)
		src.Close()
		if err != nil {
			panic(err)
		}
		var pix *image.RGBA
		if f.Name() == "relics.png" {
			// Leave two transparent texels between the illustration and each sampling boundary.
			b := img.Bounds()
			pix = image.NewRGBA(image.Rect(0, 0, b.Dx()+4*4, b.Dy()+3*4))
			side := b.Dx() / 4
			for i := range 12 {
				src := image.Pt(i%4*side, i/4*side)
				dst := image.Pt(i%4*(side+4)+2, i/4*(side+4)+2)
				draw.Draw(pix, image.Rect(0, 0, side, side).Add(dst), img, src, draw.Src)
			}
		} else {
			pix = image.NewRGBA(img.Bounds())
			draw.Draw(pix, pix.Bounds(), img, image.Point{}, draw.Src)
		}
		textures[name] = core.ImageSource{Pixels: pix}
	}
	return textures
}

type scene struct {
	*landscape
	assets       map[string]core.ImageSource
	saveFailed   bool
	live         bool
	touch        bool
	feetX, feetY float32
	walk         core.ImageSource
	walkIndex    int
}

func newScene() *scene { return &scene{landscape: makeLandscape(), assets: models()} }

const (
	centerX = 648
	centerY = 471
)

func project(g *game, p point) (float32, float32) {
	return centerX + float32((p.X-g.Pos.X)*3), centerY + float32((p.Y-g.Pos.Y)*3)
}

func (s *scene) sprite(d *core.Drawing, name string, x, y, size float32) {
	d.DrawImageIn(s.assets[name], x-size/2, y-size/2, size, size)
}

func halo(d *core.Drawing, x, y, w, h float32, c core.Color) {
	d.Save().Translate(x, y).Scale(w, h)
	d.SetFillGradient(core.CanvasRadial(0, 0, 0, 0, 0, 1, core.GradientStop{Offset: 0, Color: c}, core.GradientStop{Offset: 1, Color: c & 0xffffff00})).FillRect(-1, -1, 2, 2).Restore()
}
func shadow(d *core.Drawing, x, y, r float32) {
	halo(d, x+r*.28, y+2, r*1.37, r*.55, core.RGBA(0x2d3928, .36))
	halo(d, x, y, r*.72, r*.23, core.RGBA(0x453023, .47))
}

func (s *scene) paint(d *core.Drawing, g *game) {
	if g.motion.mode != 0 {
		s.travelCanvas(d, g)
		return
	}
	if g.play != nil {
		s.arenaCanvas(d, g)
		return
	}
	d.SetImageSmoothing(true)
	d.SetFillColor(core.RGB(sea)).FillRect(0, 0, 1296, 810)
	x, y := project(g, point{})
	// Restrict the source to the camera, including a one-texel gutter for linear filtering.
	u, v := max(0, int(-x*density/3)-1), max(0, int(-y*density/3)-1)
	w, h := min(width*density-u, viewW*density+3), min(height*density-v, viewH*density+3)
	const ratio = 3.0 / density
	d.DrawImageFrom(core.ImageSource{Pixels: s.ground}, float32(u), float32(v), float32(w), float32(h),
		x+float32(u)*ratio, y+float32(v)*ratio, float32(w)*ratio, float32(h)*ratio)
	s.water(d, g)
	for i, p := range s.flowers {
		x, y := project(g, p)
		if x < -50 || x > 1346 || y < -25 || y > 866 {
			continue
		}
		size := flowerSize(i)
		s.sprite(d, []string{"garden0", "garden1", "garden2", "garden3"}[i%4], x, y-size*.16, size)
	}
	for i, a := range antics {
		if g.fallen[i] > 0 {
			continue
		}
		x, y := project(g, a.at)
		s.sprite(d, a.model, x, y-22, []float32{55, 68, 118, 70}[i])
	}
	for _, p := range g.people {
		x, y := project(g, p.at)
		s.sprite(d, "catKeeper", x, y-63, 142)
	}
	for i, c := range critters {
		if g.respawn[i] == 0 {
			x, y := project(g, g.prey[i])
			s.sprite(d, c.model, x, y-17, 46)
		}
	}
	if g.fetch > 0 {
		x, y := project(g, g.toy)
		s.sprite(d, "catYarn", x, y-16, 43)
	}
	drawn := false
	for _, obj := range g.isle.props {
		x, y := project(g, obj.point)
		if x < -240 || x > 1536 || y < -60 || y > 1250 {
			continue
		}
		if !drawn && y > centerY {
			s.hero(d, g)
			drawn = true
		}
		s.scenery(d, g, obj, x, y)
	}
	if !drawn {
		s.hero(d, g)
	}
	s.pickups(d, g)
	s.friends(d, g)
	if g.mouse.remaining > 0 {
		x, y := project(g, g.mouse.at)
		s.sprite(d, "catClockmouse", x, y, 66)
	}
	s.light(d, g)
	g.paintWeather(d)
	if g.pulse > 0 {
		dist := g.Pos.distance(g.target)
		if dist > 0 {
			r := min(62, dist) / dist
			for j := 1; j <= 6; j++ {
				k := r * float64(j+3) / 9
				x, y := project(g, g.Pos.offset(k*(g.target.X-g.Pos.X), k*(g.target.Y-g.Pos.Y)))
				sparkle(d, x, y-35, 3+float32(j), core.RGB(0xfffaac))
			}
		}
	}
}
