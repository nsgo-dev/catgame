package island

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestWeatherCycle(t *testing.T) {
	g := newGame()
	last := g.weather()
	// Walk a complete forecast through the actual midnight, tide and island-day boundaries.
	for slot, k := range forecast {
		if got := g.weather(); got != skies[k] {
			t.Fatalf("slot %d: %+v", slot, got)
		}
		for range frontTicks {
			g.step(0, 0)
			w := g.weather()
			for _, d := range []float32{w.cloud - last.cloud, w.rain - last.rain, w.fog - last.fog, w.snow - last.snow} {
				if math.Abs(float64(d)) > .005 {
					t.Fatalf("weather jumped at %d: %+v -> %+v", g.Clock, last, w)
				}
			}
			if w.rain*w.snow != 0 {
				t.Fatal("mixed precipitation")
			}
			last = w
		}
	}
	if g.weather() != skies[sunny] {
		t.Fatal("forecast did not wrap")
	}
	g.Clock = frontTicks*2 - 170
	g.Tide = 1
	w := g.weather()
	saved := g.progress
	g.key("b")
	g.step(0, 0)
	if g.weather() != w || g.progress != saved {
		t.Fatal("paused forecast advanced")
	}
	g.key("b")
	g.startArena(crab)
	if g.weather() != skies[sunny] || g.camera(1.6).Weather.Y != 0 {
		t.Fatal("precipitation in arena")
	}
	g.leaveArena()
	restored := newGame()
	restored.progress = saved
	if restored.weather() != w || g.weather() != w {
		t.Fatal("weather changed on reload")
	}
}

func TestRainAudio(t *testing.T) {
	g := newGame()
	g.Tide = 1
	g.Clock = frontTicks
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810), nsgotest.Environment(core.Environment{Audio: true}), func(a *nsgotest.App) {
		a.AudioDurations = map[string]time.Duration{string(rainBed()): time.Second * 8}
		registerScore(a.AudioDurations)
	})
	app.WaitFor("island", 10*time.Second)
	if g.fx.rain == nil || !g.fx.rain.Loop {
		t.Fatal("missing rain channel")
	}
	app.Post(func() { g.fx.rain.OnError = func(err error) { t.Errorf("rain playback: %v", err) } })
	app.Advance(150 * time.Millisecond)
	app.Key("u")
	app.Advance(200 * time.Millisecond)
	if !g.fx.raining {
		t.Fatal("music toggle stopped the rain")
	}
	if nsgotest.Target() == "" {
		active := 0
		for _, p := range app.Players {
			if p.Playing && !p.Closed {
				active++
				if !bytes.Equal(p.Source.Data, rainBed()) || p.Volume <= 0 {
					t.Fatal("unexpected ambience")
				}
			}
		}
		if active != 1 {
			t.Fatalf("%d rain players", active)
		}
	}
	app.Key("h")
	app.Advance(600 * time.Millisecond)
	if g.fx.raining {
		t.Fatal("rain leaked into the yard")
	}
	if nsgotest.Target() == "" {
		for _, p := range app.Players {
			if bytes.Equal(p.Source.Data, rainBed()) && !p.Closed {
				t.Fatal("rain track not released")
			}
		}
	}
}

func TestWeatherViews(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.WaitFor("island", 10*time.Second)
	for _, shot := range []struct {
		name  string
		tide  uint64
		clock int
	}{
		{"sunny", 0, 0}, {"cloudy", 0, frontTicks}, {"mist", 1, 0}, {"shower", 1, frontTicks}, {"snow", 2, frontTicks}, {"rain-night", 1, 9000 + frontTicks},
	} {
		app.Post(func() {
			g.Clock = shot.clock
			g.Tide = shot.tide
		})
		app.Advance(time.Millisecond)
		app.Advance(200 * time.Millisecond)
		app.Screenshot(shot.name)
	}
}
