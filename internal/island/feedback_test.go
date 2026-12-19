package island

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/sound"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestActionAudio(t *testing.T) {
	durations := map[string]time.Duration{}
	var tracks [cueCount]string
	for id, samples := range actionSounds() {
		var peak float64
		for _, v := range samples {
			peak = max(peak, math.Abs(v))
		}
		if math.IsNaN(peak) || peak < .04 || peak >= 1 || samples[0] != 0 || samples[len(samples)-1] != 0 {
			t.Errorf("cue %d has invalid envelope or peak %.3f", id, peak)
		}
		wav, err := sound.EncodeWAV(samples, rate, 1)
		if err != nil {
			t.Fatal(err)
		}
		tracks[id] = string(wav)
		durations[string(wav)] = time.Duration(len(samples)) * time.Second / rate
	}
	if len(durations) != int(cueCount) {
		t.Fatal("duplicate sound")
	}
	registerScore(durations)
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Environment(core.Environment{Audio: true}), func(a *nsgotest.App) { a.AudioDurations = durations })
	app.Advance(time.Second / 2)
	for id, fx := range g.fx.actions {
		if fx == nil {
			t.Fatalf("cue %d not loaded", id)
		}
	}
	app.Key("f")
	app.Key("3")
	app.Advance(1800 * time.Millisecond)
	a := g.play
	a.stage, a.charge, a.at = 3, 110, a.target.offset(0, 37)
	app.KeyDown("e")
	app.Advance(740 * time.Millisecond)
	app.KeyUp("e")
	if a.combo != 3 || g.bursts[2].kind != comboCue {
		t.Fatal("missing heavy hit")
	}
	app.Key("v")
	app.Advance(400 * time.Millisecond)
	app.Key("e")
	app.Advance(time.Second / 10)
	if g.fx.mixer.Master() != 0 || a.life != kingHP-12 {
		t.Fatal("muting should only silence audio")
	}
	if nsgotest.Target() == "" {
		plays := map[string]int{}
		for _, s := range app.Sounds {
			plays[string(s.Source.Data)] = len(s.Plays)
		}
		for id, n := range map[cue]int{startCue: 1, warnCue: 1, strikeCue: 2, comboCue: 1, hurtCue: 0} {
			if got := plays[tracks[id]]; got != n {
				t.Fatalf("cue %d played %d times, wanted %d", id, got, n)
			}
		}
	}
}

func TestActionMotion(t *testing.T) {
	g := newGame()
	g.startArena(crab)
	a := g.play
	a.at = a.target.offset(0, 36)
	g.key("e")
	if g.bursts[0].kind != blockCue || a.life != kingHP || a.reload != 0 {
		t.Fatal("blocked strike should not deal damage or delay counter")
	}
	a.stage, a.charge, a.at = 3, 110, a.target.offset(0, 36)
	pose := g.camera(1.6).catPose
	g.key("e")
	if g.camera(1.6).Paws == pose.Paws || g.bursts[1].kind != strikeCue {
		t.Fatal("no strike on contact")
	}
	g.key("e")
	if g.nextBurst != 2 {
		t.Fatal("cooldown retriggered")
	}
	g.key("escape")
	tick := g.tick
	g.step(0, 0)
	if g.tick != tick {
		t.Fatal("motion continued behind pause")
	}
	g.leaveArena()
	g.startArena(rescue)
	g.play.target = g.play.at.offset(0, -38)
	g.key("e")
	for range 7 {
		g.step(0, 1)
	}
	frame := g.camera(1.6)
	if frame.GuestPaws[1].X == frame.GuestPaws[3].X || frame.GuestPaws == frame.Paws {
		t.Fatal("follower must have an independent gait")
	}
	g.leaveArena()
	if g.bursts[0].ticks != 0 {
		t.Fatal("effect escaped arena")
	}
}
