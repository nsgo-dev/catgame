package island

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/catgame/assets"

	"github.com/nsgo-dev/nsgo-game/pkg/sound"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestScore(t *testing.T) {
	for name, data := range assets.Soundtrack {
		samples, hz, n, err := sound.DecodeWAV(data)
		if err != nil || hz != rate || n != 2 || len(samples) < rate*2*25 {
			t.Fatalf("%s: invalid stereo score %v", name, err)
		}
		energy, peak := 0., 0.
		for _, x := range samples {
			energy += x * x
			peak = max(peak, math.Abs(x))
		}
		rms := math.Sqrt(energy / float64(len(samples)))
		if rms < .11 || rms > .16 || peak >= .95 {
			t.Fatalf("%s: level %.3f peak %.3f", name, rms, peak)
		}
		seam := 0.
		for ch := range n {
			seam = max(seam, math.Abs(samples[ch]-samples[len(samples)-n+ch]))
		}
		t.Logf("%s %.2fs RMS %.3f peak %.3f loop delta %.4f", name, float64(len(samples))/float64(hz*n), rms, peak, seam)
		if seam > .075 {
			t.Fatalf("abrupt seam in %s", name)
		}
	}
}

func registerScore(durations map[string]time.Duration) {
	for _, wav := range assets.Soundtrack {
		durations[string(wav)] = time.Duration(len(wav)-44) * time.Second / (4 * rate)
	}
}

func TestMusicPlayback(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Environment(core.Environment{Audio: true}), func(a *nsgotest.App) {
		a.AudioDurations = map[string]time.Duration{}
		registerScore(a.AudioDurations)
	})
	app.WaitFor("island", 10*time.Second)
	if g.fx.music == nil || !g.fx.music.Loop {
		t.Fatal("missing looping player")
	}
	app.Post(func() { g.fx.music.OnError = func(err error) { t.Errorf("music playback: %v", err) } })
	advance := func(ms int) { app.Advance(time.Duration(ms) * time.Millisecond) }
	check := func(want string) {
		t.Helper()
		var got string
		var blocked bool
		app.Post(func() { got = g.fx.track; blocked = g.fx.music.Blocked() })
		advance(1)
		if got != want || blocked {
			t.Fatalf("expected %s, got %s, blocked %v", want, got, blocked)
		}
		if nsgotest.Target() != "" {
			return
		}
		playing := 0
		for _, p := range app.Players {
			if p.Closed {
				continue
			}
			playing++
			if !p.Loop || !p.Playing || !bytes.Equal(p.Source.Data, assets.Soundtrack[want]) || p.Volume <= 0 || p.Volume > musicLevel+.001 {
				t.Fatalf("wrong player for %s: %v", want, p.Commands)
			}
		}
		if playing != 1 {
			t.Fatalf("%d players for %s", playing, want)
		}
	}
	advance(1000)
	check("day")
	app.Key("b")
	advance(50)
	app.Key("b")
	if nsgotest.Target() == "" && len(app.Players) != 1 {
		t.Fatal("panel restarted theme")
	}
	app.Post(func() { g.Clock = 4499 })
	advance(350)
	if nsgotest.Target() == "" {
		if len(app.Players) != 2 || app.Players[0].Volume >= musicLevel || app.Players[1].Volume <= 0 {
			t.Fatal("missing crossfade")
		}
	}
	advance(650)
	check("night")
	var task string
	app.Post(func() { _, task = g.guide(); g.say(task) })
	advance(60)
	app.Screenshot("music-before")
	app.Key("u")
	advance(100)
	app.Screenshot("music-off")
	if g.message != task {
		t.Fatal("audio status replaced game message")
	}
	var mutedMusicOnly bool
	app.Post(func() {
		mutedMusicOnly = g.fx.mixer.Volume("music") == 0 && g.fx.mixer.Master() > 0 && g.fx.mixer.Volume("island") > 0
	})
	advance(1)
	if !mutedMusicOnly {
		t.Fatal("music mute changed SFX")
	}
	if nsgotest.Target() == "" && app.Players[1].Playing {
		t.Fatal("player did not pause")
	}
	app.Key("u")
	advance(100)
	check("night")
	app.Screenshot("music-on")
	app.Key("f")
	app.Key("1")
	advance(1000)
	check("surf")
	app.Key("escape")
	advance(80)
	check("surf")
	app.Key("f")
	app.Key("3")
	advance(160)
	app.Key("escape")
	app.Key("h")
	advance(1000)
	check("yard")
	app.Key("f")
	app.Key("3")
	advance(1000)
	check("king")
	app.Key("escape")
	app.Key("u")
	advance(120)
	app.Screenshot("music-paused")
	app.Key("u")
	advance(120)
	if nsgotest.Target() == "" {
		n := len(app.Players)
		player := app.Players[n-1]
		start := player.Position
		app.Advance(player.Duration)
		if !player.Playing || player.Position != start || len(app.Players) != n {
			t.Fatalf("music failed to loop: %s to %s", start, player.Position)
		}
	}
	app.Key("v")
	advance(100)
	if nsgotest.Target() == "" && app.Players[len(app.Players)-1].Playing {
		t.Fatal("master mute left music playing")
	}
	app.Key("v")
	advance(100)
	check("king")
}
