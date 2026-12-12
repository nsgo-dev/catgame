package main

import (
	"embed"
	"math"
	"math/rand/v2"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/nsgo-dev/game/pkg/gltf"
	m "github.com/nsgo-dev/game/pkg/math3d"
)

//go:embed models/*.glb models/cats/*.glb
var geometry embed.FS

type vec = m.Vec3

func v(x, y, z float32) vec { return vec{X: x, Y: y, Z: z} }
func tint(c uint32) vec     { return v(float32(c>>16), float32(c>>8&255), float32(c&255)).Scale(1.0 / 255) }

type vertex struct {
	pos, normal, rgb vec
	part             float32
}

// Must match the head material in island.wgsl.
const (
	blazePart   = 3.125
	bicolorPart = 3.625
	eyePart     = 3.75
)

type mesh struct {
	verts   []vertex
	indices []uint32
	tail    []vec
}

func (b *mesh) tri(a, c, d vertex) {
	n := uint32(len(b.verts))
	b.verts = append(b.verts, a, c, d)
	b.indices = append(b.indices, n, n+1, n+2)
}

// Kiln stores reusable primitives with per-node transforms. Flatten them once and keep the articulation labels for vertex animation.
func importModel(name string) *mesh {
	return loadMesh(name, 0)
}

func loadMesh(name string, coat float32) *mesh {
	doc, err := gltf.LoadFS(geometry, "models/"+name+".glb")
	if err != nil {
		panic(err)
	}
	var vertices, indices int
	for _, node := range doc.Nodes {
		if node.Mesh >= 0 {
			for _, p := range doc.Meshes[node.Mesh].Primitives {
				vertices += len(p.Positions)
				indices += len(p.Indices)
			}
		}
	}
	b := &mesh{verts: make([]vertex, 0, vertices), indices: make([]uint32, 0, indices)}
	rng := rand.New(rand.NewPCG(211, 7))
	for _, node := range doc.Nodes {
		if node.Mesh < 0 {
			continue
		}
		tr := node.WorldMatrix
		inv, ok := tr.Inverse()
		if !ok {
			panic("singular transform: " + name)
		}
		normal := inv.Transpose()
		var id float32
		switch {
		case strings.HasPrefix(node.Name, "tail"):
			index, err := strconv.Atoi(strings.TrimSuffix(node.Name[4:], "fur"))
			if err != nil || index < 0 || index >= tailSegments {
				panic("invalid tail segment: " + node.Name)
			}
			for len(b.tail) <= index {
				b.tail = append(b.tail, vec{})
			}
			b.tail[index] = tr.TransformPoint(vec{})
			// Pack the segment into the fractional part of category 1 without increasing the vertex stride.
			id = 1 + float32(index)/32
		case strings.HasPrefix(node.Name, "upper"):
			id = 2
		case strings.HasPrefix(node.Name, "lower"):
			id = 5
		case strings.HasPrefix(node.Name, "paw"):
			id = 6
		case strings.HasPrefix(node.Name, "headBlaze"):
			id = blazePart
		case strings.HasPrefix(node.Name, "headBicolor"):
			id = bicolorPart
		case strings.HasPrefix(node.Name, "headEye"):
			id = eyePart
		case strings.HasPrefix(node.Name, "headWhisker"):
			id = 3.25
		case strings.HasPrefix(node.Name, "head"):
			id = 3
		case strings.HasPrefix(node.Name, "body"):
			id = 4
		}
		first := len(b.indices)
		for _, p := range doc.Meshes[node.Mesh].Primitives {
			color := doc.Materials[p.Material].BaseColorFactor
			rgb := v(float32(math.Sqrt(float64(color.X))), float32(math.Sqrt(float64(color.Y))), float32(math.Sqrt(float64(color.Z))))
			base := uint32(len(b.verts))
			for i, a := range p.Positions {
				n := normal.TransformDir(p.Normals[i]).Norm()
				if id == eyePart {
					// Preserve unit lens coordinates for the eye material, independent of head width and angle.
					n = a.Norm()
				}
				if id == 3.25 && (a.X != 0 || a.Z != 0) {
					// Kiln duplicates rim vertices across facets. Expand shared positions along the same radial direction to avoid gaps at distance.
					n = tr.TransformDir(v(a.X, 0, a.Z)).Norm()
				}
				pos := tr.TransformPoint(a)
				if (id == blazePart || id == bicolorPart) && pos.Z > 1.47 {
					// Shade the intersecting forehead and cheeks as one continuous rounded surface.
					n = v(pos.X*.82, (pos.Y-2.15)*1.23, (pos.Z-1.25)*1.4).Norm()
				}
				b.verts = append(b.verts, vertex{pos, n, rgb, id})
			}
			for _, i := range p.Indices {
				b.indices = append(b.indices, base+i)
			}
		}
		if coat > 0 && (strings.HasSuffix(node.Name, "fur") || strings.HasPrefix(node.Name, "bodyFur")) {
			b.tufts(rng, first, coat, false)
		}
	}
	return b
}

// Scatter short tapered tufts over the coat by triangle area. All three vertices keep their parent's gait and tail motion.
func (b *mesh) fur() {
	b.tufts(rand.New(rand.NewPCG(211, 7)), 0, 1, true)
}

func (b *mesh) tufts(rng *rand.Rand, first int, length float32, original bool) {
	count := len(b.indices)
	for j := first; j < count; j += 3 {
		a := b.verts[b.indices[j]]
		if a.part == 0 || a.part == 3.25 || a.part == eyePart || original && (a.rgb.Y < .18 || a.rgb.X < .55 || a.rgb.Y > a.rgb.X) || a.part >= 3 && a.part < 4 && a.pos.Z > 1.77 {
			continue
		}
		edge := b.verts[b.indices[j+1]].pos.Sub(a.pos)
		across := b.verts[b.indices[j+2]].pos.Sub(a.pos)
		area := edge.Cross(across).Len() * .5
		for range int(area*1960 + rng.Float32()) {
			x, y := rng.Float32(), rng.Float32()
			if x+y > 1 {
				x = 1 - x
				y = 1 - y
			}
			p := a.pos.Add(edge.Scale(x)).Add(across.Scale(y))
			side := edge.Norm().Scale(.008 + rng.Float32()*.009)
			end := p.Add(a.normal.Scale((.018 + rng.Float32()*.046) * length)).Add(v(0, -.036*length, .004))
			c := a.rgb.Scale(.93 + rng.Float32()*.12)
			b.tri(vertex{p.Sub(side), a.normal, c, a.part}, vertex{p.Add(side), a.normal, c, a.part}, vertex{end, a.normal.Scale(2), c.Scale(1.065), a.part})
		}
	}
}

var library = sync.OnceValue(func() map[string]*mesh {
	entries, err := geometry.ReadDir("models")
	if err != nil {
		panic(err)
	}
	out := map[string]*mesh{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		out[name] = importModel(name)
	}
	out["land"] = hills()
	out["kitten0"].fur()
	out["child"] = out["kitten0"]
	out["sky"] = dome()
	out["precipitation"] = precipitation()
	out["sea"] = ocean()
	out["fxSwipe"] = swipeMesh()
	out["fxDrop"] = dropletMesh()
	out["fxGold"] = sparkMesh(0xffb528)
	out["fxFoam"] = sparkMesh(0x61deff)
	out["fxPearl"] = sparkMesh(0xfff8e3)
	out["fxRed"] = sparkMesh(0xff5048)
	out["fxMint"] = sparkMesh(0x59ffd5)
	out["sunRing"] = arenaRing(0xffb438)
	out["coralRing"] = arenaRing(0xf03731)
	out["mintRing"] = arenaRing(0x0ec498)
	addPlants(out)
	return out
})

const unit = 16

func ground(p point) float64 {
	x, z := p.X-960, p.Y-720
	distance := waterDistance(p)
	bank := min(1, max(0, distance/42))
	h := 1.12 + .46*math.Sin(x*.019)*math.Sin(z*.022) + .56*math.Sin(x*.009-z*.015)
	h += 2.72*math.Exp(-((x-52)*(x-52)+(z+221)*(z+221))/15000) + 2.6*math.Exp(-((x-350)*(x-350)+(z+335)*(z+335))/21000)
	return .038 + bank*bank*(3-2*bank)*h + min(0, distance*.036)
}
func location(p point) vec {
	return v(float32((p.X-960)/unit), float32(ground(p)), float32((p.Y-720)/unit))
}
func (b *mesh) grid(nx, nz int, at func(x, z int) vertex) {
	b.verts = slices.Grow(b.verts, (nx+1)*(nz+1))
	b.indices = slices.Grow(b.indices, nx*nz*6)
	for z := 0; z <= nz; z++ {
		for x := 0; x <= nx; x++ {
			n := uint32(len(b.verts))
			b.verts = append(b.verts, at(x, z))
			if x < nx && z < nz {
				k := n + uint32(nx) + 1
				b.indices = append(b.indices, n, k, n+1, n+1, k, k+1)
			}
		}
	}
}
func hills() *mesh {
	b := &mesh{}
	b.grid(width/4, height/4, func(x, z int) vertex {
		p := point{float64(x * 4), float64(z * 4)}
		h := location(p)
		slope := v(float32(ground(p.offset(-2, 0))-ground(p.offset(2, 0))), .25, float32(ground(p.offset(0, -2))-ground(p.offset(0, 2)))).Norm()
		c := tint(fields[region(p)])
		d := roadDist(p) + 1.6*math.Sin(p.X*.25+p.Y*.13)
		pathMix := float32(min(1, max(0, (d-12)/7)))
		c = c.Scale(pathMix).Add(tint(0xf3c684).Scale(1 - pathMix))
		if waterDistance(p) < 9 {
			c = tint(0xf9dc9a)
		}
		return vertex{h, slope, c, 0}
	})
	return b
}
func dome() *mesh {
	b := &mesh{}
	b.grid(48, 24, func(x, z int) vertex {
		a, t := float64(x)*math.Pi/24, float64(z-12)*math.Pi/24
		pos := v(float32(math.Cos(t)*math.Sin(a)), float32(math.Sin(t)), float32(math.Cos(t)*math.Cos(a)))
		return vertex{pos, pos, vec{}, 0}
	})
	return b
}
func ocean() *mesh {
	b := &mesh{}
	b.grid(1, 1, func(x, z int) vertex {
		return vertex{v(float32(x*360-180), 0, float32(z*360-180)), v(0, 1, 0), tint(0x28bdcf), 0}
	})
	return b
}

// All leaves in a crown share bent normals so sunlight describes a single volume.
func addPlants(out map[string]*mesh) {
	r := rand.New(rand.NewPCG(173, 901))
	for style, color := range []uint32{0x86c638, 0xfb98ad, 0xef8535, 0x36955d, 0x6ab949, 0xa3ce3f, 0x429f71} {
		b := &mesh{}
		for i := 0; i < 13; i++ {
			t := float64(i) * math.Pi / 6
			side := v(float32(math.Sin(t)), 0, float32(math.Cos(t)))
			for k := 0; k < 2; k++ {
				b.verts = append(b.verts, vertex{side.Scale(.25 - .135*float32(k)).Add(v(0, float32(k)*3, 0)), side, tint(0x925436), 0})
			}
			if i < 12 {
				n := uint32(i * 2)
				b.indices = append(b.indices, n, n+1, n+2, n+1, n+2, n+3)
			}
		}
		c := tint(color)
		for k := 0; k < 8; k++ {
			angle := float64(k) * 2.4
			rad := float32(k%3) * .52
			center := v(rad*float32(math.Sin(angle)), 4.17-rad*1.36, rad*float32(math.Cos(angle)))
			leaf := c.Scale(.76 + r.Float32()*.28)
			if color == 0x36955d {
				center = v(0, 2+float32(k)*.44, 0)
			}
			for j := 0; j < 128; j++ {
				a := float64(j) * 2.4
				y := r.Float32()*2 - 1
				w := float32(math.Sqrt(float64(1 - y*y)))
				n := v(w*float32(math.Cos(a)), y, w*float32(math.Sin(a)))
				size := float32(1.08)
				if color == 0x36955d {
					size = 1.53 - float32(k)*.18
				}
				pos := center.Add(n.Scale(size * (.62 + r.Float32()*.4)))
				shade := leaf.Scale(.85 + r.Float32()*.25)
				side := v(float32(math.Sin(a)), 0, -float32(math.Cos(a))).Scale(.27)
				end := pos.Add(n.Scale(.47)).Add(v(0, -.32, 0))
				b.tri(vertex{pos.Add(side), n, shade, 0}, vertex{pos.Sub(side), n, shade, 0}, vertex{end, n, shade.Scale(1.18), 0})
				b.tri(vertex{pos.Add(side), n, shade, 0}, vertex{pos.Sub(side), n, shade, 0}, vertex{center, v(0, 1, 0), shade.Scale(.65), 0})
			}
		}
		out["tree"+string(rune('0'+style))] = b
	}
	addGrass(out, r)
}
