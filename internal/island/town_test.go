package island

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestOnsenViews(t *testing.T) {
	g := newGame()
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	app.WaitFor("island", 10*time.Second)
	snap := func(name string) { app.Advance(140 * time.Millisecond); app.Screenshot("onsen-" + name) }
	snap("island")
	app.Key("l")
	snap("book")
	app.Key("y")
	snap("street")
	if g.play == nil || g.play.mode != springs {
		t.Fatal("town")
	}
	for _, i := range []int{frontDesk, koiPond, teaShop, hotBath, lanternCourt} {
		app.Post(func() {
			g.play.at = district[i].at.offset(0, 23)
			if i == koiPond {
				g.play.at = district[i].at.offset(-15, -12)
			}
		})
		app.Advance(45 * time.Millisecond)
		app.Key("e")
		switch i {
		case frontDesk:
			snap("inn")
		case koiPond:
			snap("koi")
		case teaShop:
			snap("cafe")
			app.Key("2")
			app.Key("3")
			app.Key("e")
			app.Advance(890 * time.Millisecond)
			snap("brew")
			app.Key("e")
			app.Advance(100 * time.Millisecond)
			if g.TeaOrders != 1 {
				t.Fatal("serving", g.play.brewing, g.play.ingredients)
			}
			app.Key("escape")
		case hotBath:
			snap("bath")
			app.Advance(3100 * time.Millisecond)
		case lanternCourt:
			snap("lights")
		}
	}
	if g.SpringsStory != 5 {
		t.Fatal("story", g.SpringsStory)
	}
	app.Key("escape")
	app.Key("h")
	app.Key("g")
	app.Key("e")
	app.Key("r")
	app.Key("t")
	app.Key("d")
	app.Key("e")
	snap("editor")
	app.Key("h")
	snap("room")
	var stored progress
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &stored); err != nil || stored.SpringsStory != 5 || stored.TeaOrders != 1 || stored.Arrangement[1][0].Turn != 1 {
		t.Fatal("new save", err, stored.townSave)
	}
	app.Key("h")
	app.Post(func() { g.Clock = 750; g.IslandEvent = 1; g.EventOwner = 0 })
	app.Advance(40 * time.Millisecond)
	app.Key("n")
	snap("event")
}
func TestTownWalkAndServe(t *testing.T) {
	g := newGame()
	start := g.Pos
	g.key("y")
	if g.theme() != "onsen" {
		t.Fatal("town soundtrack")
	}
	walk := func(p point) {
		for range 300 {
			if g.play.at.distance(p) < 2 {
				return
			}
			d := direction(g.play.at, p)
			g.step(d.X, d.Y)
		}
		t.Fatal("blocked", g.play.at, p)
	}
	walk(district[frontDesk].at)
	g.key("e")
	walk(district[koiPond].at)
	g.key("e")
	g.key("escape")
	g.key("y")
	walk(district[teaShop].at)
	g.key("e")
	g.key("1")
	g.key("e")
	if g.play.brewing != 0 {
		t.Fatal("bad recipe")
	}
	g.key("1")
	g.key("2")
	g.key("3")
	g.key("e")
	for range 116 {
		g.step(0, 0)
	}
	if g.TeaOrders != 0 || g.Coins != 0 {
		t.Fatal("timeout")
	}
	g.key("e")
	for range 67 {
		g.step(0, 0)
	}
	g.key("e")
	if g.TeaOrders != 1 || g.PerfectTea != 1 || g.SpringsStory != 3 {
		t.Fatal("serve")
	}
	g.key("escape")
	walk(point{0, 88})
	walk(point{0, -77})
	walk(district[hotBath].at)
	g.key("e")
	for range 181 {
		g.step(0, 0)
	}
	walk(point{0, -74})
	walk(point{0, 96})
	walk(district[lanternCourt].at)
	g.key("e")
	if g.SpringsStory != 5 {
		t.Fatal("progress", g.SpringsStory)
	}
	coins := g.Coins
	g.key("e")
	g.key("escape")
	if g.Pos != start || g.Coins != coins || g.play != nil {
		t.Fatal("duplicate reward or incorrect return")
	}
}
func TestFreeLayout(t *testing.T) {
	g := newGame()
	g.key("h")
	g.key("e")
	g.key("e")
	g.key("2")
	g.play.choice = 8
	g.play.draft = placement{At: spots[0], Set: true}
	g.Coins = 30
	g.key("e")
	if g.Owned[8] || g.Coins != 30 || g.Decor[1] != 0 {
		t.Fatal("overlap cost")
	}
	g.editFloor(470, 420, false)
	g.key("t")
	g.key("r")
	g.key("e")
	p := g.itemPlacement(1)
	if !g.Owned[8] || g.Coins != 8 || p.Dye != 1 || p.Turn != 1 || !p.Set {
		t.Fatal("placement", p)
	}
	g.key("h")
	g.key("g")
	if g.itemPlacement(1).Set || g.RoomDecor[1] != 0 {
		t.Fatal("room and yard mixed")
	}
	g.key("g")
	g.key("e")
	g.key("d")
	g.key("escape")
	if g.itemPlacement(1) != p {
		t.Fatal("cancel")
	}
	g.key("e")
	g.key("z")
	g.key("1")
	g.key("e")
	if g.Decor[6] != 8 || g.Decor[1] != 8 || g.Coins != 8 {
		t.Fatal("second page")
	}
	g.key("z")
	g.key("6")
	g.key("e")
	if g.Decor[17] != 8 {
		t.Fatal("third page")
	}
}
func TestIslandNeighbors(t *testing.T) {
	for event := 1; event <= len(incidents); event++ {
		g := newGame()
		g.step(0, 0)
		g.IslandEvent = event
		g.EventOwner = 1
		for range 3 {
			if g.IslandEvent == 0 {
				break
			}
			g.Pos = g.incidentAt()
			g.key("g")
		}
		if g.Encounters != 1 || g.Coins != 18 || g.Neighbors[1].Trust != 2 {
			t.Fatal(event, g.IslandEvent, g.EventStep)
		}
		g.Clock = 1000
		g.step(0, 0)
		if g.IslandEvent != 0 {
			t.Fatal("early retrigger")
		}
		g.Tide++
		g.step(0, 0)
		if g.IslandEvent == 0 {
			t.Fatal("missing new event")
		}
	}
	g := newGame()
	g.step(0, 0)
	g.key("g")
	if g.mood() != startled {
		t.Fatal("mischief reaction")
	}
	g.emote(5)
	if g.mood() != cross {
		t.Fatal("hiss")
	}
	g = newGame()
	g.Pos = sites[5].point
	for range 266 {
		g.step(0, 0)
	}
	if g.mood() != sleepy {
		t.Fatal("idle")
	}
}
