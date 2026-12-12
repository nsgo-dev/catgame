package main

import (
	_ "embed"
	"log"
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/nsgo-dev/game/pkg/sound"
	"github.com/nsgo-dev/nsgo/audio"
	"github.com/nsgo-dev/nsgo/core"
)

const rate = 24000
const musicLevel = .23

//go:generate go run ./tools/score.go

//go:embed music/day.wav
var daySong []byte

//go:embed music/night.wav
var nightSong []byte

//go:embed music/yard.wav
var yardSong []byte

//go:embed music/surf.wav
var surfSong []byte

//go:embed music/king.wav
var kingSong []byte

//go:embed music/onsen.wav
var onsenSong []byte

var soundtrack = map[string][]byte{"onsen": onsenSong, "day": daySong, "night": nightSong, "yard": yardSong, "surf": surfSong, "king": kingSong}

func (g *game) theme() string {
	if g.motion.mode == diving {
		return "surf"
	}
	if a := g.play; a != nil {
		switch a.mode {
		case springs:
			return "onsen"
		case yard:
			if a.cafe {
				return "onsen"
			}
			return "yard"
		case crab:
			return "king"
		case excursion:
			if a.page <= grotto {
				return "king"
			}
			if a.page == fireworks || a.page == market {
				return "night"
			}
			if a.page == blossom || a.page == snowball {
				return "day"
			}
			return "surf"
		default:
			return "surf"
		}
	}
	if g.Clock >= 4500 && g.Clock < 13500 {
		return "night"
	}
	return "day"
}

func (s *sounds) syncMusic(g *game) {
	if s.music == nil || g.board {
		return
	}
	wet := g.islandWeather().rain > .2
	if wet != s.raining {
		s.raining = wet
		if wet {
			s.rain.Play(audio.Source{Data: rainBed()}, 2*time.Second)
		} else {
			fade := 2 * time.Second
			if g.play != nil || g.previewing() {
				fade = 400 * time.Millisecond
			}
			s.rain.Stop(fade)
		}
	}
	next := g.theme()
	if s.track == next {
		return
	}
	s.track = next
	s.music.Play(audio.Source{Data: soundtrack[next]}, 850*time.Millisecond)
}

type sounds struct {
	mixer             *sound.Mixer
	music             *sound.Music
	rain              *sound.Music
	raining           bool
	track             string
	pickup, meow, win *sound.Effect
	actions           [cueCount]*sound.Effect
}

func loadSounds(cx *core.Scope) *sounds {
	s := &sounds{mixer: sound.NewMixer(cx, "catgame.audio")}
	if cx.Env().CanPlayAudio() {
		s.mixer.SetDefaultVolume("music", musicLevel)
		s.mixer.SetBusDucking(sound.BusDuckRule{Bus: "music", By: "island", Amount: .32, Attack: 40 * time.Millisecond, Release: 380 * time.Millisecond})
		s.music = s.mixer.Music("music")
		s.music.Loop = true
		s.mixer.SetDefaultVolume("weather", .155)
		s.rain = s.mixer.Music("weather")
		s.rain.Loop = true
		s.rain.OnError = func(err error) { log.Printf("rain: %v", err) }
		s.music.OnError = func(err error) { log.Printf("music %s: %v", s.track, err) }
	}
	load := func(samples []float64, out **sound.Effect) {
		data, err := sound.EncodeWAV(samples, rate, 1)
		if err != nil {
			return
		}
		audio.LoadSound(cx, audio.Source{Data: data}, func(snd *audio.Sound, err error) {
			if err == nil {
				*out = s.mixer.Effect(snd, "island", 3)
			}
		})
	}
	load(chime(784, 1175), &s.pickup)
	load(chime(523, 659, 784, 1047, 1319), &s.win)
	voice := make([]float64, rate*2/5)
	phase := 0.0
	for i := range voice {
		t := float64(i) / float64(len(voice))
		pitch := 570 + 210*math.Sin(math.Pi*t*1.4) - 120*t
		phase += 2 * math.Pi * pitch / rate
		voice[i] = math.Sin(math.Pi*t) * (.4*math.Sin(phase) + .2*math.Sin(2*phase) + .08*math.Sin(3*phase))
	}
	load(voice, &s.meow)
	for id, clip := range actionSounds() {
		load(clip, &s.actions[id])
	}
	return s
}

// A low, diffuse bed with individual drops, kept independent of the melody and its mute switch.
var rainBed = sync.OnceValue(func() []byte {
	rng := rand.New(rand.NewPCG(345, 98))
	pcm := make([]float64, rate*8)
	low, air := 0., 0.
	for i := range pcm {
		noise := rng.Float64()*2 - 1
		low += .046 * (noise - low)
		air += .5 * (noise - air)
		pcm[i] = (.36*air + .56*low) * (.76 + .10*math.Cos(float64(i)*4*math.Pi/float64(len(pcm))))
	}
	for range 670 {
		start := rng.IntN(len(pcm))
		freq := 620 + 2300*rng.Float64()
		level := .025 + .135*rng.Float64()
		for i := range rate / 22 {
			t := float64(i) / rate
			pcm[(start+i)%len(pcm)] += level * math.Exp(-124*t) * math.Sin(2*math.Pi*freq*t*(1+6*t))
		}
	}
	for i := range pcm {
		pcm[i] *= min(1, float64(min(i, len(pcm)-1-i))/120)
	}
	data, err := sound.EncodeWAV(pcm, rate, 1)
	if err != nil {
		panic(err)
	}
	return data
})

func chime(notes ...float64) []float64 {
	clip := make([]float64, rate*(len(notes)+3)/8)
	for i, freq := range notes {
		for j := range rate / 2 {
			t := float64(j) / rate
			clip[i*rate/8+j] += .5 * math.Sin(2*math.Pi*freq*t) * min(1, t*300) * math.Exp(-12*t)
		}
	}
	return clip
}

type cue int

const (
	jumpCue cue = iota
	landCue
	dashCue
	healCue
	checkpointCue
	splashCue
	stalkCue
	pounceCue
	catchCue
	warnCue
	chargeCue
	stunCue
	waveCue
	blockCue
	strikeCue
	comboCue
	hurtCue
	callCue
	saveCue
	placeCue
	startCue
	failCue
	cueCount
)

// Layer short pitch sweeps and filtered noise. Each voice has a soft attack and a zero crossing at both ends.
func actionSounds() [cueCount][]float64 {
	var clips [cueCount][]float64
	seed := uint32(17)
	layer := func(id cue, delay, ms int, from, to, volume, noise float64) {
		start, n := delay*rate/1000, ms*rate/1000
		buf := clips[id]
		if extra := start + n - len(buf); extra > 0 {
			buf = append(buf, make([]float64, extra)...)
		}
		phase, air := 0., 0.
		for i := range n {
			u := float64(i) / float64(n-1)
			pitch := to + (from-to)*(1-u)*(1-u)
			phase += 2 * math.Pi * pitch / rate
			seed = seed*1664525 + 1013904223
			air += min(.85, 2*math.Pi*pitch/rate) * (float64(seed)/2147483648 - 1 - air)
			body := .78*math.Sin(phase) + .22*math.Sin(phase*2)
			envelope := min(1, float64(i)/72) * (1 - u) * (1 - u)
			buf[start+i] += volume * envelope * ((1-noise)*body + noise*air*1.6)
		}
		clips[id] = buf
	}
	layer(jumpCue, 0, 195, 310, 850, .31, .09)
	layer(landCue, 0, 120, 215, 76, .34, .28)
	layer(landCue, 28, 85, 1400, 420, .18, 1)
	layer(dashCue, 0, 240, 3100, 250, .5, 1)
	layer(dashCue, 43, 176, 950, 130, .51, .85)
	for i, f := range [...]float64{659, 988, 1319} {
		layer(healCue, 75*i, 392, f, f, .29, 0)
	}
	layer(checkpointCue, 0, 171, 520, 524, .36, 0)
	layer(checkpointCue, 58, 224, 784, 788, .31, 0)
	layer(splashCue, 0, 540, 3600, 350, .465, 1)
	for i := range 7 {
		layer(splashCue, 38*i+20, 117, 280+float64(i%3)*143, 1000, .22, 0)
	}
	layer(stalkCue, 0, 123, 510, 248, .23, .1)
	layer(pounceCue, 0, 197, 1760, 515, .65, .88)
	layer(catchCue, 0, 118, 970, 1680, .34, .02)
	layer(catchCue, 83, 152, 1320, 672, .32, .03)
	for i := range 3 {
		layer(warnCue, i*173, 149, 302+float64(i)*80, 555, .44, .02)
	}
	layer(chargeCue, 0, 391, 158, 54, .53, .12)
	layer(chargeCue, 0, 460, 2160, 250, .41, 1)
	layer(stunCue, 0, 265, 270, 68, .57, .08)
	layer(stunCue, 39, 525, 1340, 1280, .22, 0)
	layer(waveCue, 0, 540, 1370, 425, .49, 1)
	layer(waveCue, 0, 330, 212, 47, .24, .21)
	layer(blockCue, 0, 181, 898, 874, .37, .04)
	layer(blockCue, 0, 234, 2170, 2150, .21, 0)
	layer(blockCue, 20, 115, 448, 356, .21, .08)
	layer(strikeCue, 0, 158, 298, 75, .58, .06)
	layer(strikeCue, 0, 92, 3890, 870, .36, 1)
	layer(comboCue, 0, 310, 188, 49, .63, .04)
	layer(comboCue, 0, 190, 2830, 410, .39, 1)
	layer(comboCue, 41, 287, 1175, 1175, .23, 0)
	layer(hurtCue, 0, 288, 368, 83, .48, .17)
	layer(hurtCue, 59, 192, 303, 65, .27, .09)
	layer(callCue, 0, 223, 603, 974, .34, .02)
	layer(callCue, 136, 269, 920, 541, .31, .04)
	for i, f := range [...]float64{784, 988, 1175} {
		layer(saveCue, i*74, 249, f, f, .32, 0)
	}
	layer(placeCue, 0, 165, 383, 117, .49, .07)
	layer(placeCue, 56, 230, 987, 989, .25, 0)
	for i, f := range [...]float64{392, 587, 784} {
		layer(startCue, i*67, 213, f, f, .27, 0)
	}
	for i, f := range [...]float64{392, 330, 262} {
		layer(failCue, i*142, 430, f, f*.96, .39, 0)
	}
	return clips
}

func playEffect(fx *sound.Effect) {
	if fx != nil {
		fx.Play(audio.Voice{Volume: .4})
	}
}
