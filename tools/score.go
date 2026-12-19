// Run from the repository root with go run ./tools/score.go.
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/sound"
)

const hz = 24000

// Each digit in the upper voice is a diatonic scale degree, one eighth per cell. A dash sustains and a dot rests.
type score struct {
	name              string
	tonic, bpm, beats int
	harmony, melody   string
}

var scores = []score{
	{"day", 62, 96, 4, "1465 1425 3645 2415 6415 2345 1465 4251",
		"3-5.6-53 2-1---.. .3568-65 2--.342. 3-5.698- 6-5-3-21 2--4.6-4 5---..12 " +
			"3-7-5.35 8-65.3-- 4-6.8-69 7---5-.. 6.4-2-12 4-3-1-.. .3565-32 2---.... " +
			".88-9-86 5-4---.6 5-3.2-31 2--.57-9 8-6.4-24 3-5---.. 6.8-98-6 5---..12 " +
			"3-5.6-53 2-1---.. .3568-65 2--.342. 6-4.3-1- 2--46-42 5-7-9-72 1----..."},
	{"night", 55, 68, 4, "6415 6425 3641 2456",
		"6---8-9- 8--.6--- 5-3---12 5-----.. .3568--- 6-5-4-3- 2---4-6- 5----... " +
			"7--.35-7 8---.965 6--.4-6- 5-----.. .24-6-98 6-4---.. 5-2-3-5- 6-----.."},
	{"onsen", 57, 76, 4, "1645 1425 6145 2411",
		"5--.632- 1---.2-- 3-568-6- 5-----.. 2-3-5--6 8--65-3- 2---3-2- 5----... " +
			"6-8-9-8- 5---.3-2 3-5-6-8- 5--.32-- 2-.356-- 8-6-3--2 1---5-32 1-----.."},
	{"yard", 60, 84, 3, "1425 1645 3641 2455 1425 6451",
		"5-3.12 4-6-5- 4.2-12 5---.. 5-3.56 8-6-3- 4.6-89 7---.. " +
			"3-5-7- 8-96.5 6---4- 3-1-.. 2-4-6- 8-65.4 5-2-32 2---.. " +
			"5-3.12 4-6-5- 4.2-12 5---.. 8-6-35 4-6-8- 7.5-92 1---.."},
	{"surf", 59, 124, 4, "1451 6455 2465 3465 1451 4251",
		"3.35-6.8 6.4-1-.. 2.25-7.9 8-53.2-3 6.68-9.8 6-4-3.12 5-27-5-2 5--.5.2. " +
			"4-66.4-2 1-46.8-6 3-58.6-3 2---.212 3-57.9-7 6-4.6-54 3.356-8- 9---7... " +
			"3.35-6.8 6.4-1-.. 2.25-7.9 8-53.2-3 4-68.6-4 2.46.4-2 5.79.752 8---..5."},
	{"king", 55, 132, 4, "6645 6635 4145 2645",
		"6.63.68. 9-86.3.. 4.41.46. 5-72.5.. 6.63.68. 9-86.3.6 7-35.7.9 7---5.7. " +
			"8-6.4.68 5.35.8-5 4-6.8.96 7-5.2... 4.26.4.2 3-68.6-3 4.46.898 7-52.57."},
}

type voice int

const (
	keys voice = iota
	harp
	flute
	bass
	pad
	bell
	kick
	shaker
	rim
)

type mix struct {
	score
	pcm  []float64
	beat float64
	rng  *rand.Rand
}

func (m *mix) note(v voice, degree int, when, length, gain, pan float64) {
	scale := [...]int{0, 2, 4, 5, 7, 9, 11}
	k := degree + 27
	pitch := m.tonic + 12*(k/7-4) + scale[k%7]
	freq := 440 * math.Exp2(float64(pitch-69)/12)
	start := int(math.Round(when * m.beat * hz))
	duration := length * m.beat
	attack, release := .007, .075
	switch v {
	case flute:
		attack, release = .063, .13
	case pad:
		attack, release = .27, .48
	case keys, bell:
		release = .48
	case harp:
		attack, release = .003, .17
	case shaker, rim, kick:
		attack, release = .002, .023
	}
	end := int((duration + release) * hz)
	phase := 2 * math.Pi * freq
	prev := 0.
	for j := range end {
		t := float64(j) / hz
		p := phase * t
		env := min(1, t/attack) * min(1, (float64(end-j-1)/hz)/release)
		var s float64
		switch v {
		case keys:
			s = (math.Sin(p+.47*math.Exp(-6*t)*math.Sin(2*p)) + .19*math.Sin(2.004*p)*math.Exp(-3*t) + .08*math.Sin(3.002*p)) * math.Exp(-2.15*t)
		case harp:
			s = (math.Sin(p) + .39*math.Sin(p*2.002)*math.Exp(-6*t) + .23*math.Sin(3*p)*math.Exp(-8*t)) * math.Exp(-5.3*t)
		case bell:
			s = (math.Sin(p) + .23*math.Sin(2.76*p)*math.Exp(-3*t) + .11*math.Sin(4.08*p)) * math.Exp(-2.55*t)
		case flute:
			q := p + .16*math.Sin(31*t)*min(1, 4*t)
			s = (math.Sin(q) + .16*math.Sin(2*q) + .041*math.Sin(3*q)) * (.83 + .17*math.Exp(-4*t))
		case bass:
			s = (math.Sin(p) + .32*math.Sin(2*p) + .14*math.Sin(3*p)) * math.Exp(-1.85*t)
		case pad:
			s = .47*math.Sin(p*.997) + .44*math.Sin(p*1.003) + .16*math.Sin(2*p)
		case kick:
			s = math.Sin(2*math.Pi*(62*t+3.4*(1-math.Exp(-43*t)))) * math.Exp(-14*t)
		case rim, shaker:
			noise := m.rng.Float64() - .5
			s = (noise - prev) * math.Exp(-36*t)
			prev = noise
			if v == rim {
				s += .51 * math.Sin(2*math.Pi*340*t) * math.Exp(-29*t)
			}
		}
		// Let decays at the end ring through the downbeat of the next loop.
		i := 2 * (start + j) % len(m.pcm)
		m.pcm[i] += s * env * gain * (1 - pan)
		m.pcm[i+1] += s * env * gain * (1 + pan)
	}
}

func (m *mix) bar(index, root int, melody string) {
	if len(melody) != 2*m.beats {
		panic(melody)
	}
	at := float64(index * m.beats)
	b := float64(m.beats)
	part := index / 8
	strong := m.name == "king"
	brisk := strong || m.name == "surf"
	soft := m.name == "night" || m.name == "onsen"
	lead := keys
	if soft || m.name == "yard" && part == 1 {
		lead = bell
	}
	if m.name == "day" && part%2 == 1 || brisk && part == 1 || m.name == "onsen" && part == 0 {
		lead = flute
	}
	if root >= 4 {
		root -= 7
	}
	for i, c := range melody {
		if c < '1' || c > '9' {
			continue
		}
		n := 1
		for i+n < len(melody) && melody[i+n] == '-' {
			n++
		}
		t := at + .5*float64(i)
		if m.name == "day" && i%2 == 1 {
			t += .066
		}
		gain := .34
		if i%2 == 1 {
			gain *= .81
		}
		if lead == flute {
			gain *= .66
		}
		m.note(lead, int(c-'0'), t, float64(n)*.46, gain, .045)
		if strong || part == 2 && i%4 == 0 {
			m.note(harp, int(c-'0')-7, t+.018, .5, .15, -.22)
		}
	}
	for i, interval := range [...]int{0, 2, 4} {
		pitch := root + interval
		if pitch > 4 {
			pitch -= 7
		}
		m.note(pad, pitch, at, b, .088, float64(i-1)*.42)
	}
	m.note(bass, root-7, at, b*.43, .265, 0)
	m.note(bass, root-3, at+b*.5, b*.34, .17, 0)
	if m.beats == 3 {
		for _, beat := range []float64{1, 2} {
			m.note(harp, root+2, at+beat, .6, .19, -.38)
			m.note(harp, root+4, at+beat+.038, .58, .135, .31)
		}
	} else {
		for i, interval := range [...]int{0, 4, 2, 4, 7, 4, 2, 4} {
			if !brisk && i%4 == 0 || soft && i%2 == 1 {
				continue
			}
			v := harp
			if soft {
				v = keys
			}
			t := at + .5*float64(i)
			if i%2 == 1 && m.name == "day" {
				t += .066
			}
			m.note(v, root+interval, t, .55, .116, math.Sin(float64(i))*.42)
		}
	}
	if soft || m.name == "yard" {
		return
	}
	for i := range m.beats {
		amp := .13
		if brisk {
			amp = .22
		}
		if i%2 == 0 {
			m.note(kick, 1, at+float64(i), .48, amp, 0)
		} else {
			m.note(rim, 1, at+float64(i), .25, amp*.59, -.19)
		}
		m.note(shaker, 1, at+float64(i)+.51, .19, amp*.51, .44)
		if strong {
			m.note(bass, root-7, at+.5+float64(i), .41, .21, 0)
			if i == 3 || i == 1 && index%2 == 1 {
				m.note(kick, 1, at+float64(i)+.5, .4, amp, -.1)
			}
		}
	}
}

func render(s score) error {
	melody := strings.Fields(s.melody)
	roots := strings.ReplaceAll(s.harmony, " ", "")
	if len(roots) != len(melody) {
		panic(s.name)
	}
	m := mix{score: s, beat: 60 / float64(s.bpm), rng: rand.New(rand.NewPCG(73, 99))}
	frames := int(math.Round(float64(len(roots)*s.beats*hz) * m.beat))
	m.pcm = make([]float64, 2*frames)
	for i, c := range roots {
		m.bar(i, int(c-'0'), melody[i])
	}
	// Circular stereo reflections preserve the room across the loop boundary.
	dry := append([]float64(nil), m.pcm...)
	for i, ms := range [...]int{23, 39, 61, 79, 107, 143, 187, 231, 287, 353, 443, 547, 673, 809} {
		offset := 2 * (frames - ms*hz/1000)
		gain := .097 * math.Exp(-float64(ms)/315)
		for k := range m.pcm {
			m.pcm[k] += gain * dry[((k+offset)%len(dry))^(i%2)]
		}
	}
	power := 0.
	for _, v := range m.pcm {
		power += v * v
	}
	level := .157 / math.Sqrt(power/float64(len(m.pcm)))
	for i, v := range m.pcm {
		m.pcm[i] = .92 * math.Tanh(v*level)
	}
	wav, err := sound.EncodeWAV(m.pcm, hz, 2)
	if err != nil {
		return err
	}
	fmt.Printf("%s %.1fs\n", s.name, float64(frames)/hz)
	return os.WriteFile("assets/music/"+s.name+".wav", wav, 0644)
}
func main() {
	for _, s := range scores {
		if err := render(s); err != nil {
			panic(err)
		}
	}
}
