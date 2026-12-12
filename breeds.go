package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/png"

	"github.com/nsgo-dev/nsgo/core"
)

//go:embed models/cats.json
var catManifest []byte

//go:embed models/walk/*.png
var catSteps embed.FS

var catGroups = [...]string{"人气", "长毛", "短毛", "特色", "花色"}

type catLook struct {
	ID, Name string
	Fur      float32
}

var cats = func() []catLook {
	var records []catLook
	if err := json.Unmarshal(catManifest, &records); err != nil {
		panic(err)
	}
	return records
}()

func (g *game) catIndex() int {
	for i, c := range cats {
		if c.ID == g.Breed {
			return i
		}
	}
	return 0
}

func (g *game) chooseCat(i int) {
	i = (i + len(cats)) % len(cats)
	g.Breed = cats[i].ID
	g.catPage = i / 12
}

func catMesh(index int) *mesh {
	if index == 0 {
		return library()["kitten0"]
	}
	c := cats[index]
	return loadMesh("cats/"+c.ID, c.Fur)
}

// Keep only the active walk cycle decoded on machines without a GPU.
func (s *scene) walkCycle(index int) core.ImageSource {
	if s.walkIndex == index && s.walk.Pixels != nil {
		return s.walk
	}
	src, err := catSteps.Open("models/walk/" + cats[index].ID + ".png")
	if err != nil {
		panic(err)
	}
	defer src.Close()
	frame, err := png.Decode(src)
	if err != nil {
		panic(err)
	}
	pix := image.NewRGBA(frame.Bounds())
	draw.Draw(pix, pix.Bounds(), frame, image.Point{}, draw.Src)
	s.walkIndex = index
	s.walk = core.ImageSource{Pixels: pix}
	return s.walk
}

func (s *scene) face(d *core.Drawing, i int, x, y, w float32) {
	d.DrawImageFrom(s.assets["catfaces"], float32(i%10*224), float32(i/10*224), 224, 224, x-w/2, y-w/2, w, w)
}

func (g *game) catClick(x, y float32) string {
	if y >= 635 && y <= 695 && x >= 472 && x <= 824 {
		if x < 527 {
			return "left"
		}
		if x > 769 {
			return "right"
		}
		return "enter"
	}
	if !g.browsing || x < 36 || x >= 396 {
		return ""
	}
	if y >= 193 && y <= 236 {
		g.catPage = int(x-36) / 72
		return "select"
	}
	if y >= 243 && y < 651 {
		g.chooseCat(g.catPage*12 + int(y-243)/102*3 + int(x-36)/120)
		return "select"
	}
	return ""
}

func (s *scene) gallery(d *core.Drawing, g *game) {
	enamel(d, 30, 130, 372, 526, 20)
	leftText(d, cats[g.catIndex()].Name, 47, 165, 20, ivory)
	label(d, fmt.Sprintf("%d / %d", g.catPage+1, len(catGroups)), 357, 165, 16, gold)
	for i, name := range catGroups {
		x := float32(72 + i*72)
		if i == g.catPage {
			bevel(d, x-33, 194, 66, 39, 14, ivory, gold)
			label(d, name, x, 213, 16, cocoa)
		} else {
			label(d, name, x, 213, 16, ivory)
		}
	}
	for j := range 12 {
		i := g.catPage*12 + j
		x, y := float32(96+j%3*120), float32(294+j/3*102)
		selected := i == g.catIndex()
		a, b, ink := core.RGB(0x406275), core.RGB(0x233146), ivory
		if selected {
			a, b, ink = ivory, gold, cocoa
		}
		bevel(d, x-57, y-48, 114, 96, 15, a, b)
		d.Save().BeginPath().Ellipse(x, y-10, 34, 34).Clip()
		disk(d, x, y-10, 34, core.RGB(0xe8cfac))
		s.face(d, i, x, y-10, 79)
		d.Restore()
		if selected {
			checkmark(d, x+40, y-33)
		}
		label(d, cats[i].Name, x, y+34, 14, ink)
	}
}

func (g *game) catPicker(d *core.Drawing) {
	enamel(d, 474, 637, 348, 56, 24)
	for _, side := range []float32{-1, 1} {
		x := 648 + side*145
		disk(d, x, 665, 18, core.RGB(0x406275))
		d.SetStrokeColor(ivory).SetLineWidth(3).BeginPath().MoveTo(x-side*3, 658).LineTo(x+side*4, 665).LineTo(x-side*3, 672).Stroke()
	}
	action := "换猫"
	if g.browsing {
		action = "完成"
	}
	label(d, cats[g.catIndex()].Name, 607, 665, 18, paper)
	bevel(d, 690, 648, 71, 34, 15, ivory, gold)
	label(d, action, 725, 665, 16, cocoa)
}
