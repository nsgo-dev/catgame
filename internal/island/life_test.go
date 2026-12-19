package island

import (
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"testing"
	"time"
)

func TestLifeViews(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.WaitFor("island", 10*time.Second)
	snap := func(name string) { app.Advance(120 * time.Millisecond); app.Screenshot(name) }
	snap("island-life")
	app.Key("l")
	snap("life-book")
	if !g.book {
		t.Fatal("journal")
	}
	app.Key("d")
	app.Key("d")
	app.Key("enter")
	snap("life-friends")
	app.Key("1")
	app.Key("t")
	snap("life-wheel")
	app.Key("4")
	app.Advance(510 * time.Millisecond)
	snap("life-roll")
	app.Key("l")
	app.Key("a")
	app.Key("a")
	app.Key("enter")
	app.Key("g")
	app.Advance(820 * time.Millisecond)
	snap("life-tree")
	if g.perch != 1 {
		t.Fatal("tree", g.perch, g.Pos)
	}
	for range 3 {
		app.Key("g")
		app.Advance(840 * time.Millisecond)
	}
	snap("life-roof")
	app.Key("space")
	app.Advance(810 * time.Millisecond)
	app.Key("h")
	app.Key("1")
	app.Key("2")
	snap("life-yard")
	app.Key("g")
	snap("life-room")
	app.Key("h")
	for i, name := range []string{"hollow", "mine", "grotto", "sail", "fire", "petals", "market", "snowman"} {
		app.Post(func() { g.startTrip(i + hollow) })
		app.Advance(time.Millisecond)
		if name == "fire" {
			app.Advance(610 * time.Millisecond)
			app.Key("e")
			app.Advance(423 * time.Millisecond)
			if g.play.count == 0 {
				t.Fatal("missed launch window", g.play.elapsed)
			}
		}
		snap("life-" + name)
	}
}

func TestLifeAllTrips(t *testing.T) {
	for page := hollow; page <= snowball; page++ {
		t.Run(pages[page].title, func(t *testing.T) {
			g := newGame()
			g.page = page
			g.key("l")
			g.key("enter")
			a := g.play
			g.key("escape")
			g.step(1, 0)
			if a.elapsed != 0 {
				t.Fatal("pause")
			}
			g.key("escape")
			approach := 0
			for range a.limit {
				if a.finished {
					break
				}
				var p point
				switch page {
				case hollow, mine, grotto:
					if a.stage == 0 {
						if page == mine {
							p = mineEnd
						} else {
							p = shrines[a.count]
						}
					} else if a.stage == 1 {
						p = point{a.at.Y, -a.at.X}
						if a.phase > 65 && a.phase < 78 {
							g.key("shift")
						}
					} else {
						p = a.target
						g.key("e")
					}
				case sail:
					if a.count < 3 {
						p = ports[a.count]
					} else {
						p = a.whale()
						g.key("e")
					}
				case fireworks:
					if a.inBeat() {
						g.key("e")
					}
				case blossom:
					m := 10000.
					for i := range 5 {
						q, y := a.petal(i)
						if a.petals[i] || y > 1.61 {
							continue
						}
						if d := q.distance(a.at); d < m {
							p, m = q, d
						}
					}
				case market:
					if a.cargo < 0 {
						p = stalls[a.order()]
					} else {
						p = counter
					}
					if a.at.distance(p) < 32 {
						g.key("e")
					}
				case snowball:
					p = snowBase
					if a.count > 0 && a.power == 0 {
						switch approach {
						case 0:
							p = point{58, 89}
							if a.at.Y >= 86 {
								approach++
							}
						case 1:
							p = point{0, 89}
							if a.at.distance(p) < 2 {
								approach++
							}
						}
					} else {
						approach = 0
					}
				}
				v := direction(a.at, p)
				g.step(v.X, v.Y)
			}
			if !a.won || g.Trips[page-hollow] != 1 || g.Coins == 0 {
				t.Fatalf("failed at %v, target %v, stage %d count %d hp %d power %d time %d", a.at, a.target, a.stage, a.count, g.hp(), a.power, a.elapsed)
			}
			before := g.progress
			g.endTrip(true)
			g.key("escape")
			if before != g.progress || g.Pos != sites[0].point || g.play != nil {
				t.Fatal("award or position changed on exit")
			}
		})
	}
}

func TestLifeIslandActivities(t *testing.T) {
	g := newGame()
	advance := func(n int) {
		for range n {
			g.step(0, 0)
		}
	}
	advance(2)
	g.key("g")
	if g.fallen[0] == 0 {
		t.Fatal("cup")
	}
	g.Pos = antics[2].at
	g.key("g")
	advance(25)
	if !g.hidden {
		t.Fatal("box")
	}
	for _, p := range g.people {
		if p.alarm > 0 {
			t.Fatal("chase continued")
		}
	}
	g.key("g")
	g.page = 0
	g.key("l")
	g.key("enter")
	for i := 1; i <= 6; i++ {
		g.key("g")
		advance(42)
		if i < 6 && g.perch != i {
			t.Fatal("perch", g.perch, i)
		}
		if !g.isle.canWalk(g.Pos) {
			t.Fatal("unsafe saved position")
		}
	}
	if !g.SecretRoof || g.Coins != 35 {
		t.Fatal("roof")
	}
	for i, c := range critters {
		g.Pos = g.landingNear(c.at.offset(0, 27))
		g.key("r")
		advance(63)
		g.releaseHunt()
		advance(19)
		if g.Hunts[i] == 0 {
			t.Fatal("hunt", i, g.Pos, g.prey)
		}
	}
	g.Breed = "ragdoll"
	g.makeFriend(0)
	g.key("t")
	g.key("1")
	if g.Bond[0] != 2 {
		t.Fatal("greeting")
	}
	g.makeFriend(0)
	g.key("p")
	advance(140)
	if g.Buddy != 1 || g.Bond[0] < 4 {
		t.Fatal("fetch", g.Bond, g.pal, g.toy)
	}
	g.key("h")
	g.key("1")
	g.key("2")
	advance(33 * 60)
	g.key("1")
	g.key("2")
	g.key("3")
	if g.Dishes != 1 || g.Herbs != 1 || g.Trout != 1 {
		t.Fatal("kitchen")
	}
	g.key("g")
	g.key("4")
	if !g.play.hosting || g.Dishes != 0 || g.Bond[0] < 6 {
		t.Fatal("host")
	}
	g.key("e")
	g.key("e")
	if g.RoomDecor[0] != 1 || g.Decor[0] != 0 {
		t.Fatal("room layout")
	}
}

func TestLifeSaveAndHeldInput(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st := save.NewStorageStore(cx.Storage(), "catgame", save.WithVersion(1))
		old := struct {
			Coins int
			Decor [6]int
			Owned [7]bool
			Pos   point
			Breed string
		}{Coins: 57, Decor: [6]int{1, 2}, Owned: [7]bool{2: true}, Pos: sites[0].point, Breed: "siamese"}
		if err := st.Save("island", old); err != nil {
			t.Fatal(err)
		}
		return play(cx, g)
	}, nsgotest.Size(1296, 810))
	app.WaitFor("island", 10*time.Second)
	app.Advance(120 * time.Millisecond)
	if g.Coins != 57 || !g.Owned[2] || g.Decor[1] != 2 || g.Decor[6] != 0 || g.Breed != "siamese" || g.lifeSave != (lifeSave{}) {
		t.Fatal("legacy save")
	}
	app.KeyDown("t")
	app.Advance(120 * time.Millisecond)
	if !g.wheel || !g.heldWheel {
		t.Fatal("wheel hold")
	}
	app.KeyUp("t")
	app.Advance(120 * time.Millisecond)
	if g.wheel || g.performing == 0 || g.Bond[0] != 1 {
		t.Fatal("wheel release")
	}
	app.Key("l")
	app.Key("d")
	app.Key("enter")
	app.KeyDown("r")
	app.Advance(1100 * time.Millisecond)
	if !g.stalking || g.chargeTicks < 59 {
		t.Fatal("charge", g.chargeTicks)
	}
	app.Screenshot("life-stalk")
	app.KeyUp("r")
	app.Advance(460 * time.Millisecond)
	if g.stalking || g.Hunts[0] != 1 {
		t.Fatal("release", g.Hunts, g.Pos, g.prey)
	}
	app.Key("h")
	app.Key("g")
	app.Key("e")
	app.Key("e")
	app.Advance(100 * time.Millisecond)
	var saved progress
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &saved); err != nil || saved.Coins != 62 || saved.Hunts != g.Hunts || saved.RoomDecor[0] != 1 || saved.Decor[1] != 2 || saved.Bond[0] != 1 {
		t.Fatal("round trip", err, saved.lifeSave)
	}
}
func TestLifeTraitsAndWeather(t *testing.T) {
	g := newGame()
	for index, id := range []string{"orange", "siamese", "maine", "bengal", "ragdoll"} {
		g.Breed = id
		if g.talent() != index {
			t.Fatal(id)
		}
	}
	g.Breed = "orange"
	g.Injury = 51
	g.snack()
	if g.Injury != 6 {
		t.Fatal("orange")
	}
	g.Breed = "siamese"
	g.Pos = errands[0].cat.offset(0, 95)
	g.emote(0)
	if g.Bond[0] != 1 {
		t.Fatal("siamese")
	}
	g.Breed = "bengal"
	g.Pos = sites[0].point
	g.key("space")
	g.step(1, 0)
	g.key("shift")
	if g.dash == 0 || !g.jump.air {
		t.Fatal("bengal")
	}
	g = newGame()
	g.Breed = "maine"
	g.page = 0
	g.visitPage()
	g.key("g")
	if g.duration != 28 {
		t.Fatal("maine")
	}
	g = newGame()
	g.Pos = pools[0]
	g.Tide = 1
	g.Clock = frontTicks
	g.tick = 30
	for range 3 {
		g.step(0, 1)
	}
	if g.splashed == 0 {
		t.Fatal("rain splash")
	}
	g.Tide = 2
	g.Clock = frontTicks
	for range 9 {
		g.step(0, 1)
	}
	if g.marks[6].time != 36 {
		t.Fatal("snow prints")
	}
	g = newGame()
	for range 540 {
		g.step(0, 0)
	}
	for i, p := range g.people {
		if p.at.distance(paths[i][1]) > 2 {
			t.Fatalf("resident %d stuck at %v", i, p.at)
		}
	}
	g.Clock = 6000
	for range 540 {
		g.step(0, 0)
	}
	for i, p := range g.people {
		if p.at.distance(paths[i][0]) > 2 {
			t.Fatalf("resident %d could not return at %v", i, p.at)
		}
	}
}
func TestLifeExitAndFailure(t *testing.T) {
	for page := hollow; page <= snowball; page++ {
		g := newGame()
		g.startTrip(page)
		g.play.elapsed = g.play.limit - 1
		g.step(0, 0)
		if !g.play.finished || g.play.won || g.Coins != 0 {
			t.Fatal("timeout", page)
		}
		g.key("enter")
		if g.play.finished || g.play.page != page {
			t.Fatal("retry")
		}
		g.key("l")
		if !g.book || g.play != nil || g.page != page {
			t.Fatal("journal return")
		}
	}
}
