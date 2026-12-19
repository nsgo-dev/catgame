package island

import (
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"testing"
	"time"
)

func TestPicnic(t *testing.T) {
	g := newGame()
	g.Tracked = picnicQuest
	for i, station := range outing {
		if p, _ := g.guide(); p != station.point {
			t.Fatalf("wrong step %d: %v", i, p)
		}
		g.Pos = station.point
		if i != 1 {
			if g.isle.canWalk(g.Pos) {
				t.Fatal("walked into a station")
			}
			g.Pos = station.offset(-24, 0)
		}
		if !g.isle.canWalk(g.Pos) {
			t.Fatalf("blocked station %s", station.title)
		}
		g.key("e")
		switch i {
		case 0:
			g.key("e")
			if g.Berries != 1 || !g.owns(leafHat) {
				t.Fatal("berry growth")
			}
		case 1:
			g.key("e")
			if g.Trout != 0 {
				t.Fatal("caught fish outside timing window")
			}
			g.key("e")
			for range 28 {
				g.step(0, 0)
			}
			g.key("e")
			if g.Trout != 1 || !g.owns(jadeDrop) {
				t.Fatal("reel")
			}
		}
	}
	xp := g.experience()
	g.key("e")
	if g.Tracked != 0 || !g.owns(windPack) || g.Berries+g.Trout != 0 || g.Meals != 1 || g.experience() != xp {
		t.Fatal("cooking duplicated rewards")
	}
	g.Injury = 30
	g.eat()
	if g.Feast == 0 || g.hp() != g.maxHP() || g.Meals != 0 {
		t.Fatal("meal")
	}
	g.equip(windPack)
	if g.pace() <= 1 {
		t.Fatal("wing bonus")
	}
	g.equip(redPack)
	if g.pace() != 1 || !g.wears(redPack) {
		t.Fatal("slot replacement")
	}
	g.equip(starCrown)
	if g.wears(starCrown) {
		t.Fatal("equipped locked item")
	}
}

func TestSkillProgression(t *testing.T) {
	g := newGame()
	g.Pos = fish[0].offset(-40, 0)
	g.key("e")
	if g.Fish[0] {
		t.Fatal("pickup before unlock")
	}
	g.Picked, g.Caught = true, true
	g.key("e")
	if !g.Fish[0] || g.level() != 2 || g.bonus != 10 {
		t.Fatal("meow pickup")
	}
	g.Helped[0], g.Fish[1] = true, true
	g.equip(sunBell)
	g.key("shift")
	if g.level() != 3 || g.cool != 36 {
		t.Fatalf("dash level %d cooldown %d", g.level(), g.cool)
	}
	g.Helped[1], g.Cooked = true, true
	g.equip(leafHat)
	g.Injury = 65
	g.key("q")
	if g.level() != 4 || g.Injury != 10 {
		t.Fatal("heal upgrade")
	}
	g.Feast = 2
	g.isle = &island{props: []prop{{point: g.Pos.offset(0, -10), kind: "cottage", rx: 6, ry: 5}}}
	g.step(0, -1)
	if g.dash != 0 || g.Injury != 10 {
		t.Fatal("meal did not protect impact")
	}
	for i := range g.Fish {
		g.Fish[i] = true
	}
	for i := range g.Visited {
		g.Visited[i] = true
	}
	g.Helped[2], g.Lit = true, true
	if g.level() != 9 || g.experience() != 480 {
		t.Fatal("max level")
	}
}

func TestAdventurePanels(t *testing.T) {
	g := newGame()
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	wait := func() { a.Advance(200 * time.Millisecond) }
	click := func(x, y core.Points) {
		p := core.Point{X: x, Y: y}
		a.MouseDownAt("island", p, core.MouseButtonLeft)
		a.MouseUpAt("island", p, core.MouseButtonLeft)
		wait()
	}
	wait()
	click(1235, 243)
	if !g.folded {
		t.Fatal("tracker collapse")
	}
	click(1235, 243)
	click(1130, 458)
	if g.Tracked != picnicQuest {
		t.Fatal("picnic tracker")
	}
	g.Pos = outing[0].offset(18, 18)
	a.Key("e")
	wait()
	a.Screenshot("berries")
	g.Pos = outing[1].point
	a.Key("e")
	a.Advance(450 * time.Millisecond)
	a.Screenshot("fishing")
	a.Key("e")
	g.Pos = outing[2].offset(18, 18)
	a.Key("e")
	wait()
	if !g.Cooked || g.Meals != 1 {
		t.Fatalf("picnic failed: %+v", g.adventure)
	}
	a.Screenshot("cooking")
	a.Key("b")
	wait()
	click(1080, 151)
	click(1080, 240)
	a.Screenshot("gear")
	click(1080, 608)
	if !g.wears(windPack) {
		t.Fatal("equip pack")
	}
	click(960, 360)
	click(1080, 608)
	click(1200, 360)
	click(1080, 608)
	if !g.wears(jadeDrop) || !g.wears(leafHat) {
		t.Fatal("accessories")
	}
	a.Key("c")
	wait()
	a.Screenshot("wardrobe")
	click(726, 665)
	click(96, 396)
	if g.Breed != "ragdoll" || !g.bag || !g.wears(windPack) {
		t.Fatal("lost equipment while switching cats")
	}
	a.Screenshot("paired-gallery")
	click(726, 665)
	before := g.spin
	p := core.Point{X: 530, Y: 390}
	a.MouseDownAt("island", p, core.MouseButtonLeft)
	a.HoverAt("island", core.Point{X: 748, Y: 400})
	a.MouseUpAt("island", core.Point{X: 748, Y: 400}, core.MouseButtonLeft)
	wait()
	if g.spin-before < 2.9 || g.yaw != 0 {
		t.Fatal("independent preview orbit")
	}
	a.Screenshot("backpack")
	click(120, 423)
	if !g.character || !g.bag || g.item != 1 {
		t.Fatal("gear slot")
	}
	click(1080, 608)
	if g.wears(windPack) {
		t.Fatal("unequip")
	}
	click(1200, 151)
	click(1200, 240)
	a.Screenshot("meal")
	click(1080, 608)
	if g.paused() || g.Meals != 0 || g.Feast == 0 {
		t.Fatal("eat click")
	}
	g.Pos = sites[0].point
	g.equip(windPack)
	a.KeyDown("space")
	a.Advance(185 * time.Millisecond)
	a.Screenshot("wing-jump")
	a.KeyUp("space")
}

func TestLegacyAdventure(t *testing.T) {
	type legacy struct {
		Pos             point
		Visited         [7]bool
		Fish            [15]bool
		Helped          [3]bool
		Injury, Tracked int
	}
	p := legacy{Pos: sites[1].point, Injury: 10, Tracked: 2}
	p.Visited[0], p.Visited[1], p.Helped[0] = true, true, true
	for i := range p.Fish {
		p.Fish[i] = true
	}
	g := newGame()
	a := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		st := save.NewStorageStore(cx.Storage(), "catgame", save.WithVersion(1))
		if err := st.Save("island", p); err != nil {
			t.Fatal(err)
		}
		return play(cx, g)
	}, nsgotest.Size(1296, 810))
	a.Advance(50 * time.Millisecond)
	if !g.wears(starCrown) || g.Pos != p.Pos || g.Fish != p.Fish || g.Injury != 10 || g.Tracked != 2 || g.level() != 4 || !g.owns(sunBell) {
		t.Fatal("legacy rewards")
	}
	g.equip(starCrown)
	g.equip(sunBell)
	g.Berries = 2
	a.Key("b")
	var restored progress
	st := save.NewStorageStore(a.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &restored); err != nil || restored != g.progress || restored.wears(starCrown) || !restored.wears(sunBell) {
		t.Fatalf("save round trip: %v %+v", err, restored)
	}
	g.equip(starCrown)
	g.equip(redPack)
	a.Key("c")
	a.Advance(300 * time.Millisecond)
	a.Screenshot("crown")
}
