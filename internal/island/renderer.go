package island

import (
	"math"
	"slices"
	"strings"
	"unsafe"

	"github.com/nsgo-dev/catgame/assets"

	m "github.com/nsgo-dev/nsgo-game/pkg/math3d"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

type batch struct {
	vertices, indices *gpu.Buffer
	count             uint32
	instances         []instance
	radius            float32
	view, shadow      instanceRange
}
type instanceRange struct{ first, count int }
type renderer struct {
	cat              int
	tail             []vec
	dev              *gpu.Device
	pipeline         *gpu.Pipeline
	caster           *gpu.Pipeline
	weather          *gpu.Pipeline
	sun, depth       *gpu.Texture
	shadows          *gpu.BindGroup
	uniform, offsets *gpu.Buffer
	group            *gpu.BindGroup
	batches          map[string]*batch
	names            []string
	stream           []instance
	childBreed       int
}

func raw[T any](a []T) []byte {
	// Only contiguous float32 and uint32 records cross this boundary. NSGo copies the bytes on upload.
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(a))), len(a)*int(unsafe.Sizeof(a[0])))
}

// The hero and adopted kitten each have a mutable slot. TestCatLibrary checks every baked model against these capacities.
const catVertexBytes, catIndexBytes = 27 << 20, 4 << 20

func newRenderer(d *gpu.Device) (*renderer, error) {
	mod, e := gpu.CompileWGSL(assets.IslandShader)
	if e != nil {
		return nil, e
	}
	bindings, e := d.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Type: gpu.BindingUniform, Visibility: gpu.StageVertex | gpu.StageFragment}})
	if e != nil {
		return nil, e
	}
	r := &renderer{dev: d, batches: map[string]*batch{}, childBreed: -1}
	lightLayout, e := d.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Type: gpu.BindingTexture, Visibility: gpu.StageFragment}, {Binding: 1, Type: gpu.BindingSampler, Visibility: gpu.StageFragment}})
	if e != nil {
		return nil, e
	}
	desc := gpu.PipelineDesc{
		Vertex: gpu.ShaderStage{Module: mod, EntryPoint: "vs"}, Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs"},
		Layouts: []*gpu.BindGroupLayout{bindings, lightLayout},
		VertexBuffers: []gpu.VertexBufferLayout{
			{Stride: 40, Attributes: []gpu.VertexAttribute{{Location: 0, Format: gpu.VertexFloat32x3}, {Location: 1, Offset: 12, Format: gpu.VertexFloat32x3}, {Location: 2, Offset: 24, Format: gpu.VertexFloat32x3}, {Location: 3, Offset: 36, Format: gpu.VertexFloat32}}},
			{Stride: 32, StepMode: gpu.StepInstance, Attributes: []gpu.VertexAttribute{{Location: 4, Format: gpu.VertexFloat32x4}, {Location: 5, Offset: 16, Format: gpu.VertexFloat32x4}}},
		},
		Primitive:    gpu.PrimitiveState{Topology: gpu.TopologyTriangleList},
		Targets:      []gpu.ColorTargetState{{Format: d.SurfaceFormat()}},
		DepthStencil: &gpu.DepthStencilState{Format: gpu.FormatDepth24Plus, DepthWrite: true, DepthCompare: gpu.CompareLess},
	}
	r.pipeline, e = d.CreatePipeline(nil, desc)
	if e != nil {
		return nil, e
	}
	// Draw the transparent weather last. It tests scene depth without occluding other particles.
	particles := desc
	particles.Vertex.EntryPoint = "falling"
	particles.Fragment.EntryPoint = "precip"
	particles.Targets = []gpu.ColorTargetState{{Format: d.SurfaceFormat(), Blend: gpu.BlendAlpha()}}
	particles.DepthStencil = &gpu.DepthStencilState{Format: gpu.FormatDepth24Plus, DepthCompare: gpu.CompareLess}
	r.weather, e = d.CreatePipeline(nil, particles)
	if e != nil {
		return nil, e
	}
	desc.Vertex.EntryPoint = "shadowVertex"
	desc.Fragment.EntryPoint = "depth"
	desc.Layouts = desc.Layouts[:1]
	desc.Targets = []gpu.ColorTargetState{{Format: gpu.FormatRGBA16Float}}
	r.caster, e = d.CreatePipeline(nil, desc)
	if e != nil {
		return nil, e
	}
	r.sun, e = d.CreateTexture(nil, gpu.TextureDesc{Width: 1536, Height: 1536, Format: gpu.FormatRGBA16Float, Usage: gpu.TextureRenderAttachment | gpu.TextureSampled})
	if e != nil {
		return nil, e
	}
	r.depth, e = d.CreateTexture(nil, gpu.TextureDesc{Width: 1536, Height: 1536, Format: gpu.FormatDepth24Plus, Usage: gpu.TextureRenderAttachment})
	if e != nil {
		return nil, e
	}
	sampler, e := d.CreateSampler(nil, gpu.SamplerDesc{})
	if e != nil {
		return nil, e
	}
	r.shadows, e = d.CreateBindGroup(nil, lightLayout, []gpu.BindGroupEntry{{Texture: r.sun}, {Binding: 1, Sampler: sampler}})
	if e != nil {
		return nil, e
	}
	r.uniform, e = d.CreateBuffer(nil, gpu.BufferDesc{Size: uint64(unsafe.Sizeof(uniform{})), Usage: gpu.UsageUniform | gpu.UsageCopyDst})
	if e != nil {
		return nil, e
	}
	r.group, e = d.CreateBindGroup(nil, bindings, []gpu.BindGroupEntry{{Buffer: r.uniform, Size: r.uniform.Size()}})
	if e != nil {
		return nil, e
	}
	// Grass blades only need the camera pass. Reserve both passes for flowers and other casters.
	capacity := 2 * (len(layout.props) + 900 + 8*24)
	for _, patch := range meadow() {
		for _, a := range patch.plants {
			capacity++
			if a.name != "grass0" {
				capacity++
			}
		}
	}
	r.offsets, e = d.CreateBuffer(nil, gpu.BufferDesc{Size: uint64(capacity) * 32, Usage: gpu.UsageVertex | gpu.UsageCopyDst})
	if e != nil {
		return nil, e
	}
	for name, b := range library() {
		verts := gpu.BufferDesc{Usage: gpu.UsageVertex, Data: raw(b.verts)}
		indices := gpu.BufferDesc{Usage: gpu.UsageIndex, Data: raw(b.indices)}
		if name == "kitten0" || name == "child" {
			r.tail = b.tail
			verts.Size, indices.Size = catVertexBytes, catIndexBytes
			verts.Usage |= gpu.UsageCopyDst
			indices.Usage |= gpu.UsageCopyDst
		}
		if name == "child" {
			verts.Data, indices.Data = nil, nil
		}
		vb, err := d.CreateBuffer(nil, verts)
		if err != nil {
			return nil, err
		}
		ib, err := d.CreateBuffer(nil, indices)
		if err != nil {
			return nil, err
		}
		var radiusSq float32
		for _, vertex := range b.verts {
			radiusSq = max(radiusSq, vertex.pos.LenSq())
		}
		r.batches[name] = &batch{vertices: vb, indices: ib, count: uint32(len(b.indices)), radius: float32(math.Sqrt(float64(radiusSq)))}
		if name != "precipitation" {
			r.names = append(r.names, name)
		}
	}
	slices.Sort(r.names)
	r.names = append(r.names, "precipitation")
	return r, nil
}

func (r *renderer) draw(f *gpu.Frame, g *game) {
	w, h := f.Size()
	if w <= 0 || h <= 0 {
		return
	}
	u := g.camera(float32(w) / float32(h))
	r.collect(g, u)
	if len(r.batches["child"].instances) > 0 && r.childBreed != g.kitIndex() {
		r.childBreed = g.kitIndex()
		b := r.batches["child"]
		kit := catMesh(r.childBreed)
		r.dev.WriteBuffer(b.vertices, 0, raw(kit.verts))
		r.dev.WriteBuffer(b.indices, 0, raw(kit.indices))
		b.count = uint32(len(kit.indices))
	}
	r.render(f, u, g.catIndex())
}

func (r *renderer) render(f *gpu.Frame, u uniform, cat int) {
	if r.cat != cat {
		b := r.batches["kitten0"]
		m := catMesh(cat)
		r.tail = m.tail
		r.dev.WriteBuffer(b.vertices, 0, raw(m.verts))
		r.dev.WriteBuffer(b.indices, 0, raw(m.indices))
		b.count = uint32(len(m.indices))
		r.cat = cat
	}
	u.poseTail(r.tail)
	r.prepare(u)
	r.dev.WriteBuffer(r.uniform, 0, raw([]uniform{u}))
	r.dev.WriteBuffer(r.offsets, 0, raw(r.stream))
	shadow := f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{Texture: r.sun, LoadOp: gpu.LoadClear, ClearColor: core.RGB(0xffffff), StoreOp: gpu.StoreStore}}, DepthStencil: &gpu.DepthStencilAttachment{Texture: r.depth, DepthLoadOp: gpu.LoadClear, ClearDepth: 1, DepthStoreOp: gpu.StoreDiscard}})
	shadow.SetPipeline(r.caster)
	r.drawMeshes(shadow, true)
	pass := f.BeginRenderPass(gpu.RenderPassDesc{ColorAttachments: []gpu.ColorAttachment{{LoadOp: gpu.LoadClear, StoreOp: gpu.StoreStore}}, DepthStencil: &gpu.DepthStencilAttachment{DepthLoadOp: gpu.LoadClear, ClearDepth: 1, DepthStoreOp: gpu.StoreDiscard}})
	pass.SetPipeline(r.pipeline)
	pass.SetBindGroup(1, r.shadows)
	r.drawMeshes(pass, false)
}

// Match the displacements in posed(). Keep mutable cats and their accessories uncullable as their geometry can change after upload.
func (b *batch) visible(f *m.Frustum, i instance) bool {
	p := i.location
	radius := b.radius * abs32(p.W)
	switch i.animation.Y {
	case 3:
		radius += b.radius * .06
	case 4:
		radius += b.radius * 1.8
	case 5:
		if i.animation.Z != 0 {
			return true
		}
		radius += 5 * abs32(p.W)
	case 7:
		radius += .12
	case 10, 12:
		return true
	}
	return f.IntersectsSphere(m.Sphere{Center: v(p.X, p.Y, p.Z), Radius: radius})
}

func (r *renderer) visibleRange(b *batch, f *m.Frustum) instanceRange {
	first := len(r.stream)
	for _, i := range b.instances {
		if b.visible(f, i) {
			r.stream = append(r.stream, i)
		}
	}
	return instanceRange{first, len(r.stream) - first}
}

func (r *renderer) prepare(u uniform) {
	view, light := m.FrustumFromMat4(u.VP), m.FrustumFromMat4(u.Light)
	r.stream = r.stream[:0]
	for _, name := range r.names {
		b := r.batches[name]
		b.shadow = instanceRange{}
		switch name {
		case "sky", "land", "sea", "precipitation", "grass0":
			b.view = instanceRange{len(r.stream), len(b.instances)}
			r.stream = append(r.stream, b.instances...)
		default:
			b.view = r.visibleRange(b, &view)
			// An offscreen caster may still shade the player.
			if !strings.HasPrefix(name, "fx") {
				b.shadow = r.visibleRange(b, &light)
			}
		}
	}
}

func (r *renderer) drawMeshes(pass *gpu.RenderPass, casting bool) {
	pass.SetBindGroup(0, r.group)
	for _, name := range r.names {
		b := r.batches[name]
		span := b.view
		if casting {
			span = b.shadow
		}
		if span.count == 0 {
			continue
		}
		if name == "precipitation" {
			pass.SetPipeline(r.weather)
			pass.SetBindGroup(0, r.group)
			pass.SetBindGroup(1, r.shadows)
		}
		pass.SetVertexBuffer(0, b.vertices, 0)
		pass.SetVertexBuffer(1, r.offsets, uint64(span.first)*32)
		pass.SetIndexBuffer(b.indices, gpu.IndexUint32, 0)
		pass.DrawIndexedInstanced(b.count, uint32(span.count), 0, 0, 0)
	}
	pass.End()
}
