package main

import (
	"errors"
	"log"
	"math"
	"time"

	"github.com/nsgo-dev/game/pkg/gameloop"
	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/game/pkg/screen"
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

func main() {
	nsgo.Run(root, nsgo.WindowSize(1296, 810), nsgo.WindowMaximized(), nsgo.WindowTitleBar(core.TitleBarHidden, 24))
}

func root(cx *core.Scope) core.Node {
	return play(cx, newGame())
}

var viewport = screen.Viewport{Width: viewW * 3, Height: viewH * 3, BarColor: core.RGB(0x273444)}

func play(cx *core.Scope, g *game) core.Node {
	cx.SetTitle("小橘岛 · 星火之旅")
	store := save.NewStorageStore(cx.Storage(), "catgame", save.WithVersion(1))
	var last progress
	err := store.Load("island", &last)
	readOnly := err != nil && !errors.Is(err, save.ErrNotFound)
	if err == nil {
		g.progress = last
		g.normalizeSeasons()
		if h := g.isle.support(g.Pos); math.IsInf(h, 1) {
			// Saves made before the new campsites may be inside their geometry.
			if i := g.station(); i >= 0 && g.isle.canWalk(outing[i].offset(-24, 0)) {
				g.Pos = outing[i].offset(-24, 0)
			} else {
				g.Pos = sites[0].point
			}
		} else {
			g.jump.height = h
		}
		g.Visited[0] = true
	}
	scene := newScene()
	fx := loadSounds(cx)
	g.fx = fx
	fx.syncMusic(g)
	var audioMessage string
	var audioUntil int
	announceAudio := func(message string) { audioMessage = message; audioUntil = g.uiTick + 90 }
	cx.OnKey("v", func() {
		volume := float32(0)
		msg := "声音已关"
		if fx.mixer.Master() == 0 {
			volume = 1
			msg = "声音已开"
		}
		if err := fx.mixer.SetMaster(volume); err != nil {
			announceAudio("无法更改音量")
			return
		}
		announceAudio(msg)
		playEffect(fx.pickup)
	})
	cx.OnKey("u", func() {
		level := float32(0)
		message := "背景音乐已关"
		if fx.mixer.Volume("music") == 0 {
			level = musicLevel
			message = "背景音乐已开"
			if fx.mixer.Master() == 0 {
				message = "音乐已开 · V 解除静音"
			}
		}
		if err := fx.mixer.SetVolume("music", level); err != nil {
			announceAudio("无法更改音乐音量")
			return
		}
		announceAudio(message)
		fx.mixer.Unblock()
	})
	scene.saveFailed = readOnly
	persist := func() {
		if readOnly || last == g.progress {
			return
		}
		scene.saveFailed = store.Save("island", g.progress) != nil
		if !scene.saveFailed {
			last = g.progress
		}
	}
	cx.Cleanup(persist)
	frame := core.NewSignal(cx, uint64(0))
	refresh := func() { frame.Update(func(n uint64) uint64 { return n + 1 }) }
	press := func(k string) {
		fx.mixer.Unblock()
		before := g.progress
		paused := g.paused()
		g.key(k)
		if g.Wins != before.Wins || g.Lit != before.Lit || g.Helped != before.Helped {
			playEffect(fx.win)
		} else if k == "e" && !paused && g.play == nil {
			playEffect(fx.meow)
		} else if g.Fish != before.Fish {
			playEffect(fx.pickup)
		}
		if before != g.progress || g.paused() {
			persist()
		}
		if paused || g.paused() {
			refresh()
		}
	}
	for _, k := range []string{"a", "d", "w", "s", "left", "right", "up", "down", "e", "enter", "escape", "m", "space", "b", "c", "j", "q", "f", "h", "r", "1", "2", "3", "4", "5", "6", "l", "t", "g", "p", "7", "8", "9", "y", "k", "n", "z", "i", "x"} {
		cx.OnKey(k, func() { press(k) })
	}
	_ = core.KeysDown(cx)
	cx.OnKey("shift+space", func() { g.key("space") })
	shiftDown := false
	held := func(a, b string) float64 {
		if core.KeyHeld(cx, a) || core.KeyHeld(cx, b) {
			return 1
		}
		return 0
	}
	var jumpPressed bool
	var touch touchInput
	env := cx.Env()
	touchMode := func() bool {
		return env.OS() == core.OSAndroid || env.OS() == core.OSIOS || env.OS() == core.OSWeb && (mobileBrowser || env.Pointer() == core.PointerCoarse)
	}
	rotate := func() bool {
		size := env.Window()
		return touchMode() && size.Width < size.Height
	}
	cx.Effect(func() {
		_ = env.Window()
		_ = env.Lifecycle()
		_ = env.Pointer()
		_ = env.SafeArea()
		touch = touchInput{}
	})
	moving := core.NewSignal(cx, false)
	loop := gameloop.Loop{
		Rate: 60,
		Update: func(time.Duration) {
			if rotate() || touch.more {
				return
			}
			g.uiTick++
			fx.syncMusic(g)
			g.flash = max(0, g.flash-1)
			shift := core.KeyHeld(cx, "shift")
			if shift && !shiftDown {
				g.key("shift")
			}
			shiftDown = shift
			if g.wheel {
				if core.KeyHeld(cx, "t") {
					g.heldWheel = true
				} else if g.heldWheel {
					press("enter")
				}
			}
			if g.stalking {
				if core.KeyHeld(cx, "r") || touch.held("r") {
					g.holding = true
				} else if g.holding || g.chargeTicks > 0 {
					g.releaseHunt()
				}
			}
			if g.paused() {
				return
			}
			before := g.progress
			if a := g.play; a != nil && a.mode == crab && a.stage == 3 && a.reload == 0 && a.at.distance(a.target) <= 48 && (core.KeyHeld(cx, "e") || touch.held("e")) {
				press("e")
				if a.finished {
					return
				}
			}
			g.jump.held = jumpPressed || core.KeyHeld(cx, "space") || touch.held("space")
			g.step(g.relative(held("d", "right")-held("a", "left")+touch.dx, held("s", "down")-held("w", "up")+touch.dy))
			reward := before.Fish != g.Fish || before.Found != g.Found || before.Visited != g.Visited
			if before.Wins != g.Wins {
				playEffect(fx.win)
			} else if reward {
				playEffect(fx.pickup)
			}
			if reward || before.festivalSave != g.festivalSave || before.lifeSave != g.lifeSave || before.Injury != g.Injury || g.tick%120 == 0 && last.Pos != g.Pos {
				persist()
			}
		},
		Draw: func(float64) {
			moving.Set(g.moving && !g.paused())
			if !g.paused() || g.previewing() || g.board || g.uiTick <= audioUntil || g.uiTick-g.opened < 14 || g.play != nil && g.play.finished && g.uiTick-g.opened < 90 || g.flash > 0 {
				refresh()
			}
		},
	}
	loop.Run(cx)
	var renderer3D *renderer
	ready := core.NewSignal(cx, false)
	setup := func(dev *gpu.Device) {
		// The software adapter interprets every shader instruction on the CPU. Keep the playable canvas fallback on devices without GPU acceleration.
		if dev.Adapter().API == gpu.APISoftware {
			ready.Set(false)
			return
		}
		var err error
		renderer3D, err = newRenderer(dev)
		if err != nil {
			log.Print(err)
		}
		ready.Set(err == nil)
	}
	full := core.Style{Width: core.Pct(100), Height: core.Pct(100)}
	hud := core.Canvas{TestID: "island", Label: "小橘岛", Style: full,
		// During camera motion, draw at one sample per point on dense displays. Restore native detail at rest and on the map.
		ResolutionScaleFunc: func() float32 {
			if moving.Get() {
				return 1 / max(1, cx.Env().PixelRatio())
			}
			return 1
		},
		Draw: func(d *core.Drawing, size core.Size) {
			_ = frame.Get()
			if rotate() {
				scene.rotatePhone(d, size, g)
				return
			}
			// The 3D scene already fills the window. Only the HUD uses a fixed aspect ratio.
			hasScene := ready.Get()
			scene.live = hasScene
			hudViewport := viewport
			if hasScene {
				hudViewport.BarColor = core.Transparent
				if g.paused() && !g.previewing() {
					hudViewport.BarColor = mapShade
				}
			}
			hudViewport.Draw(d, size, func(d *core.Drawing, _ core.Size) {
				if !hasScene {
					scene.paint(d, g)
				} else if !g.paused() {
					scene.markers(d, size, g)
				}
				scene.draw(d, g, touchMode())
				if g.uiTick < audioUntil {
					width := float32(46 + 18*len([]rune(audioMessage)))
					y := float32(191)
					if g.paused() {
						y = 47
					}
					panel(d, 648-width/2, y-21, width, 42, 21, dusk)
					label(d, audioMessage, 648, y, 18, ivory)
				}
			})
			if touchMode() {
				touch.draw(d, phoneLayout(screen.SafeRectForEnv(env)), scene, g)
			}
		},
	}
	var dragging, placing bool
	var pointer core.Point
	controls := core.View{Style: full, Children: []core.Node{hud},
		OnTouch: func(e core.TouchEvent) {
			if !touchMode() || rotate() {
				return
			}
			if e.Phase == core.TouchStart {
				fx.mixer.Unblock()
			}
			touch.handle(e, env, g, scene.live, func(key string) {
				if key == "select" {
					persist()
				} else {
					press(key)
				}
			})
			refresh()
		},
		OnMouseDown: func(e core.MouseButtonEvent) {
			if touchMode() || e.Button != core.MouseButtonLeft {
				return
			}
			dragging = !g.paused()
			placing = false
			if p, ok := viewport.ViewToGame(cx.Env().Window(), e.Position); ok {
				if g.play != nil && g.play.editing && p.X > 52 && p.X < 845 && p.Y > 128 && p.Y < 622 {
					placing = true
					dragging = false
					g.editFloor(float64(p.X), float64(p.Y), !scene.live)
					refresh()
					return
				}
				if key := g.hudClick(float32(p.X), float32(p.Y)); key != "" {
					dragging = false
					jumpPressed = key == "space"
					if key == "select" {
						persist()
						refresh()
					} else {
						press(key)
					}
					return
				}
				if g.previewing() && p.X > 410 && p.X < 886 {
					dragging = true
				}
			}
			pointer = e.Position
		},
		OnMouseUp:    func(core.MouseButtonEvent) { dragging = false; placing = false; jumpPressed = false },
		OnMouseLeave: func(core.MouseEvent) { g.hover = "" },
		OnMouseMove: func(e core.MouseEvent) {
			if touchMode() {
				return
			}
			if placing && g.play != nil && g.play.editing {
				if p, ok := viewport.ViewToGame(cx.Env().Window(), e.Position); ok {
					g.editFloor(float64(p.X), float64(p.Y), !scene.live)
					refresh()
				}
				return
			}
			prev := g.hover
			g.hover = ""
			if !dragging && !g.atlas {
				if p, ok := viewport.ViewToGame(cx.Env().Window(), e.Position); ok {
					if g.wheel {
						if g.pickAction(float32(p.X), float32(p.Y)) {
							refresh()
						}
					} else if g.paused() {
						g.hover = panelAt(float32(p.X), float32(p.Y))
					} else {
						g.hover = bottomAction(float32(p.X), float32(p.Y))
					}
				}
			}
			if prev != g.hover && g.paused() {
				refresh()
			}
			// Track the button pair because macOS HoverAt drops PressedButton during drags: https://github.com/nsgo-dev/nsgo/issues/4223
			if dragging && g.previewing() {
				g.spin += float32(e.Position.X-pointer.X) * .014
				pointer = e.Position
				return
			}
			if dragging && !g.paused() && (g.play == nil || !g.play.editing && !g.play.cafe) {
				g.turn(float64(e.Position.X-pointer.X), float64(e.Position.Y-pointer.Y))
				pointer = e.Position
			}
		},
		OnWheel: func(e core.WheelEvent) {
			if !g.paused() && g.play == nil {
				g.zoom(float64(e.Delta.Y))
			}
		},
	}
	dragArea := core.View{
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			return core.Style{Position: core.Absolute, Top: core.Pt(0), Left: core.Pt(0), Width: core.Pct(100), Height: core.Pt(cx.Env().TitleBar().Top)}
		},
	}
	return gpu.View(cx, gpu.ViewProps{Style: full, Children: []core.Node{controls, dragArea}, DepthFormat: gpu.FormatDepth24Plus,
		// NSGo calls OnReady for both the initial device and every restored device.
		OnReady: setup, OnDeviceLost: func(gpu.DeviceLostEvent) { renderer3D = nil; ready.Set(false) },
		OnError: func(e gpu.Error) { log.Print(e); ready.Set(false); renderer3D = nil },
		OnFrame: func(f *gpu.Frame) {
			if renderer3D != nil {
				renderer3D.draw(f, g)
			}
		},
	})
}
