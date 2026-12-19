package island

import (
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"testing"
	"time"
)

func TestSeasonsViews(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.WaitFor("island", 10*time.Second)
	snap := func(name string) { app.Advance(140 * time.Millisecond); app.Screenshot("seasons-" + name) }
	snap("spring")
	app.Key("i")
	snap("book")
	if !g.handbook {
		t.Fatal("handbook")
	}
	app.Key("d")
	app.Post(func() { g.Buddy = 1; g.Bond[0] = 2 })
	app.Advance(35 * time.Millisecond)
	app.Key("1")
	snap("family")
	if g.Family != 1 {
		t.Fatal("family not created")
	}
	app.Key("i")
	snap("kitten")
	app.Key("i")
	app.Key("d")
	snap("travel")
	for i, k := range []string{"1", "2", "3"} {
		app.Key(k)
		snap([]string{"kite", "train", "reef"}[i])
		if g.motion.mode != i+1 {
			t.Fatal("depart", i)
		}
		app.Key("escape")
		app.Key("i")
	}
	app.Key("d")
	snap("journal")
	app.Key("d")
	app.Key("4")
	snap("skills")
	app.Key("d")
	app.Key("5")
	app.Post(func() { g.Clock = 9000 })
	app.Advance(30 * time.Millisecond)
	snap("summer")
	app.Post(func() { g.Clock = 120 })
	app.Advance(30 * time.Millisecond)
	app.Key("i")
	app.Key("5")
	snap("autumn")
	app.Key("i")
	app.Key("5")
	snap("winter")
	var saved progress
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &saved); err != nil || saved.Family != 1 || saved.SeasonShift != 3 || !saved.Stamps[1] || saved.ReefVisits != 1 {
		t.Fatal("save", err, saved.seasonsSave)
	}
}

func TestSeasonsRoutes(t *testing.T) {
	g := newGame()
	start := g.Pos
	g.key("i")
	g.key("d")
	g.key("d")
	g.key("1")
	for range 345 {
		g.step(0, 0)
	}
	if g.motion.mode != gliding || g.FlightGates < 3 || g.Pos != start {
		t.Fatal("glide", g.motion, g.FlightGates, g.Pos)
	}
	g.key("x")
	for range 120 {
		g.step(0, 0)
	}
	if g.motion.mode != 0 || g.Pos == start || !g.isle.canWalk(g.Pos) {
		t.Fatal("landing", g.Pos)
	}
	g = newGame()
	g.depart(railway)
	g.key("e")
	if g.motion.mode != railway {
		t.Fatal("moving exit")
	}
	for i := 1; i <= 7; i++ {
		for range legTicks {
			g.step(0, 0)
		}
		if g.motion.stop == 0 || g.motion.at.distance(sites[lineStops[i%7]].point) > .01 || g.Pos != start {
			t.Fatal("station", i, g.motion)
		}
		if i != 7 {
			for range 210 {
				g.step(0, 0)
			}
		}
	}
	g.key("e")
	if g.motion.mode != 0 || !g.isle.canWalk(g.Pos) || !g.fulfilled(4) {
		t.Fatal("rail loop", g.Pos, g.Stations)
	}
	g.depart(diving)
	g.key("e")
	if g.Seen[8] {
		t.Fatal("observed from afar")
	}
	for i, p := range reef {
		g.motion.at = p.point
		g.motion.depth = 0
		g.key("e")
		if g.Seen[8+i] {
			t.Fatal("wrong depth")
		}
		for range int(p.depth) {
			g.key("space")
		}
		for range 50 {
			g.step(0, 0)
		}
		g.key("e")
		if !g.Seen[8+i] {
			t.Fatal("observe", i)
		}
	}
	g.motion.air = 1
	g.key("q")
	for range 8 {
		g.key("q")
	}
	g.step(0, 0)
	if g.motion.air != g.maxAir() {
		t.Fatal("refill")
	}
	g.key("space")
	g.motion.air = 1
	g.step(0, 0)
	if g.motion.mode != 0 || !g.fulfilled(10) {
		t.Fatal("out of air", g.motion)
	}
}
func TestSeasonsFamilyAndRewards(t *testing.T) {
	g := newGame()
	g.adopt()
	if g.Family != 0 {
		t.Fatal("no partner")
	}
	g.Bond[0] = 2
	g.makeFriend(0)
	g.Breed = "siamese"
	g.adopt()
	g.Breed = "maine"
	if g.Family != 1 || g.KitBreed != "siamese" {
		t.Fatal("inheritance")
	}
	g.feedChild()
	g.feedChild()
	if g.KitMeals != 1 {
		t.Fatal("extra milk")
	}
	g.Tide++
	g.feedChild()
	g.Pos = g.landingNear(critters[0].at)
	g.teach()
	g.key("r")
	for range 42 {
		g.step(0, 0)
	}
	if g.Lessons[0] != 1 {
		t.Fatal("tracking", g.lesson, g.chargeTicks, g.prey)
	}
	g.key("escape")
	g.teach()
	g.key("space")
	for range 80 {
		g.step(0, 0)
	}
	if g.Lessons[1] != 1 {
		t.Fatal("jump lesson")
	}
	g.teach()
	g.key("r")
	for range 40 {
		g.step(0, 0)
	}
	g.releaseHunt()
	for range 30 {
		g.step(0, 0)
	}
	if g.Lessons[2] != 1 {
		t.Fatal("hunt lesson", g.Hunts)
	}
	g.claim()
	coins, points := g.Coins, g.points()
	g.claim()
	if g.Coins != coins || g.points() != points || points < 3 {
		t.Fatal("duplicate rewards")
	}
	g.unlockSkill(2)
	g.unlockSkill(1)
	if g.growth() != 56 || g.maxAir() != 4500 || g.points() != points-2 {
		t.Fatal(g.growth(), g.maxAir(), g.points())
	}
	g.Lessons = [3]int{3, 3, 3}
	if g.growth() != 100 || !g.fulfilled(9) {
		t.Fatal("adult")
	}
}
func TestSeasonsClockAndCare(t *testing.T) {
	g := newGame()
	g.Tide = 3
	g.Clock = 17999
	g.tick = 599
	g.key("i")
	before := g.progress
	g.step(1, 1)
	if before != g.progress {
		t.Fatal("paused")
	}
	g.key("i")
	g.step(0, 0)
	if g.season() != 1 || g.Needs[0] == 0 || g.Seen[1] {
		t.Fatal("dawn", g.season(), g.Needs, g.Seen)
	}
	g.Clock = 9000
	for range 12 {
		g.step(0, 0)
	}
	if !g.Seen[1] {
		t.Fatal("fireflies")
	}
	g.Berries = 1
	g.care(0)
	if g.Needs[0] != 0 || g.Berries != 0 {
		t.Fatal("snack")
	}
	g.Needs[2] = 45
	g.care(2)
	if g.shake == 0 || g.Needs[2] != 0 {
		t.Fatal("shake")
	}
	for range 3 {
		g.nextSeason()
		for range 12 {
			g.step(0, 0)
		}
	}
	if !g.fulfilled(7) {
		t.Fatal("four seasons", g.Seen)
	}
}

func TestSeasonsRailAndWeather(t *testing.T) {
	for i := range 700 {
		u := float64(i) / 100
		for _, j := range []int{-1, 1} {
			gap := railAt(u).distance(railAt(railCar(u, j))) / unit
			if gap < 5.34 || gap > 5.37 {
				t.Fatal("carriage spacing", gap, u)
			}
		}
	}
	g := newGame()
	g.Tide = 1
	g.Clock = frontTicks
	g.SeasonShift = 3
	w := g.islandWeather()
	if w.kind != snowing || w.rain != 0 || w.snow < .4 || g.camera(1.6).Weather.W != w.snow {
		t.Fatal("winter", w)
	}
	g.SeasonShift = 1
	g.Tide = 2
	if w = g.islandWeather(); w.kind != shower || w.snow != 0 || w.rain == 0 {
		t.Fatal("summer", w)
	}
	g.key("space")
	g.step(0, 0)
	g.key("x")
	if g.motion.mode != gliding {
		t.Fatal("glide from jump")
	}
	g.key("escape")
	if g.jump.air || g.motion.mode != 0 || !g.isle.canWalk(g.Pos) {
		t.Fatal("jump after glide")
	}
}
