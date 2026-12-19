package island

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestFestivalViews(t *testing.T) {
	g := newGame()
	g.Breed = "american"
	g.Picked, g.Caught, g.Cooked = true, true, true
	g.Coins = 85
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810))
	wait := func() { app.Advance(120 * time.Millisecond) }
	click := func(x, y core.Points) {
		p := core.Point{X: x, Y: y}
		app.MouseDownAt("island", p, core.MouseButtonLeft)
		app.MouseUpAt("island", p, core.MouseButtonLeft)
		wait()
	}
	wait()
	app.Screenshot("season")
	pos := g.Pos
	click(1096, 543)
	if !g.board {
		t.Fatal("festival shortcut")
	}
	app.Screenshot("board")
	click(236, 530)
	if g.play == nil || g.play.mode != race {
		t.Fatal("course")
	}
	app.KeyDown("w")
	app.KeyDown("space")
	app.Advance(308 * time.Millisecond)
	app.Screenshot("bound")
	app.Advance(330 * time.Millisecond)
	app.KeyUp("space")
	app.KeyUp("w")
	if g.play.count != 1 {
		t.Fatalf("first jump %+v", g.play)
	}
	app.Key("escape")
	wait()
	app.Screenshot("pause")
	app.Key("escape")
	g.play.at = g.play.course[5].offset(0, -29)
	g.play.count = 5
	g.jump = jumpState{height: -1, air: true}
	if u := g.camera(1.6); u.Time.Y < 0 {
		t.Fatal("negative shadow distance below the platforms")
	}
	app.Advance(34 * time.Millisecond)
	app.Screenshot("fall")
	app.Advance(305 * time.Millisecond)
	app.Screenshot("splash")
	app.Key("escape")
	app.Key("f")
	wait()
	app.Key("2")
	wait()
	app.Key("r")
	wait()
	if !g.play.quiet {
		t.Fatal("stalking")
	}
	app.Screenshot("mouse")
	g.play.elapsed = g.play.limit - 2
	wait()
	if !g.play.finished || g.play.won {
		t.Fatal("time out")
	}
	app.Screenshot("defeat")
	app.Key("f")
	app.Key("3")
	app.Advance(1800 * time.Millisecond)
	app.Screenshot("king")
	g.play.at = g.play.target.offset(0, 39)
	app.Key("e")
	app.Advance(time.Second / 10)
	if g.play.life != kingHP {
		t.Fatal("guard")
	}
	app.Screenshot("guard")
	g.play.stage, g.play.charge = 3, 95
	g.play.at, g.play.target = point{0, 32}, point{0, -9}
	app.KeyDown("e")
	app.Advance(720 * time.Millisecond)
	if g.play.life != kingHP-10 {
		t.Fatalf("three strikes: %d", g.play.life)
	}
	app.Screenshot("combo")
	app.KeyUp("e")
	app.Key("escape")
	app.Key("f")
	app.Key("4")
	wait()
	app.Screenshot("rescue")
	g.play.at, g.play.target = point{0, 18}, point{-29, 11}
	app.Key("e")
	app.Advance(200 * time.Millisecond)
	app.Screenshot("calling")
	app.Key("escape")
	app.Key("h")
	wait()
	app.Screenshot("yard")
	click(398, 746)
	click(950, 373)
	click(1060, 586)
	if g.Decor[0] != 4 || g.Coins != 40 {
		t.Fatal("purchase")
	}
	click(414, 744)
	click(1060, 586)
	if g.Decor[2] != 4 || g.Coins != 40 {
		t.Fatal("reuse")
	}
	click(584, 744)
	click(1175, 250)
	click(1060, 586)
	app.Screenshot("furnish")
	var stored progress
	st := save.NewStorageStore(app.Storage(), "catgame", save.WithVersion(1))
	if err := st.Load("island", &stored); err != nil || stored.Coins != 10 || stored.Decor[4] != 3 || stored.Pos != pos || stored.Breed != "american" {
		t.Fatalf("wrong snapshot %+v %v", stored, err)
	}
	app.Key("h")
	wait()
	app.Screenshot("garden")
	app.Key("h")
	wait()
	if g.play != nil || g.paused() || pos != g.Pos {
		t.Fatal("failed to return")
	}
	g.Clock = 479
	wait()
	if g.mouse.remaining == 0 {
		t.Fatal("island chase did not start")
	}
	app.Screenshot("pursuit")
	app.Key("f")
	app.Key("4")
	wait()
	a := g.play
	a.count = 2
	a.following = true
	a.at, a.target = a.origin, a.origin.offset(0, -25)
	wait()
	if !a.won || g.Wins[rescue] != 1 {
		t.Fatal("missing result")
	}
	app.Advance(418 * time.Millisecond)
	app.Screenshot("victory")
	if err := st.Load("island", &stored); err != nil || stored.Coins != g.Coins || stored.Pos != pos || stored.Wins[rescue] != 1 {
		t.Fatalf("victory not saved %v", err)
	}
	app.Key("h")
	wait()
	app.Screenshot("guest")
}

func TestFestivalRepeatable(t *testing.T) {
	for _, mode := range []int{race, chase, crab, rescue} {
		g := newGame()
		g.Injury = 17
		g.Breed = "persian"
		before := g.progress
		for lap := range 3 {
			g.Tide = uint64(lap)
			g.startArena(mode)
			a := g.play
			g.key("escape")
			g.step(1, 0)
			if a.elapsed != 0 {
				t.Fatal("pause timer")
			}
			g.key("escape")
			for frame := 0; frame < a.limit+20 && !a.finished; frame++ {
				target := a.target
				switch mode {
				case race:
					target = a.course[a.count+1].point
					if !g.jump.air && a.at.distance(a.course[a.count].point) < 10 {
						g.key("space")
					}
					g.jump.held = true
				case chase:
					if !a.quiet && a.reload == 0 && a.at.distance(target) < 78 {
						g.key("r")
					}
					if a.reload == 0 && a.at.distance(target) <= 39 {
						g.key("e")
					}
				case crab:
					if a.at.distance(target) <= 43 && a.reload == 0 {
						g.key("e")
					}
					if a.stage == 1 {
						target = a.at.offset(75*a.aim.Y, -75*a.aim.X)
					}
					if a.stage == 4 && a.charge == 82 {
						g.key("space")
					}
					if a.damage > 30 {
						g.key("q")
					}
				case rescue:
					if !a.following && a.at.distance(a.target) <= 35 {
						g.key("e")
					}
					if a.following {
						target = a.origin
					}
				}
				if a.finished {
					break
				}
				move := direction(a.at, target)
				if a.at.distance(target) < 3 {
					move = point{}
				}
				g.step(move.X, move.Y)
			}
			if !a.won || a.payment == 0 || g.Wins[mode] != lap+1 || g.Best[mode] <= 0 {
				t.Fatalf("mode %d lap %d failed, elapsed %d count %d at %+v health %d target %+v", mode, lap, a.elapsed, a.count, a.at, a.life, a.target)
			}
			t.Logf("mode %d lap %d cleared in %s", mode, lap, clockText(a.spent()))
			paid := g.Coins
			g.finishArena(true)
			if g.Coins != paid {
				t.Fatal("reward paid twice")
			}
			g.key("escape")
			got := g.progress
			got.festivalSave = before.festivalSave
			if got != before || g.play != nil {
				t.Fatal("arena leaked into island")
			}
		}
	}
}

func TestIslandChaseAndTideRewards(t *testing.T) {
	g := newGame()
	g.Clock = 479
	g.step(0, 0)
	if g.mouse.remaining == 0 {
		t.Fatal("no encounter on the village path")
	}
	for range 120 {
		if g.mouse.remaining == 0 {
			break
		}
		dir := direction(g.Pos, g.mouse.at)
		if g.Pos.distance(g.mouse.at) < 45 {
			g.key("shift")
		}
		g.step(dir.X, dir.Y)
	}
	if g.Coins != 8 || g.mouse.remaining != 0 {
		t.Fatalf("dash did not catch the mouse %+v %+v", g.Pos, g.mouse)
	}
	for i, want := range []int{80, 45, 65} {
		if i == 2 {
			g.Clock = tideTicks - 1
			g.step(0, 0)
		}
		g.startArena(rescue)
		g.finishArena(true)
		if g.play.payment != want {
			t.Fatalf("tide reward %d: %d", i, g.play.payment)
		}
		g.key("escape")
	}
	g.startArena(crab)
	g.play.at = g.play.target
	g.key("e")
	if g.play.life != kingHP {
		t.Fatal("armored crab took damage")
	}
}

func TestArenaFailureAndEconomy(t *testing.T) {
	g := newGame()
	g.startArena(race)
	for range 48 {
		g.step(0, -1)
	}
	if g.play.penalty == 0 {
		t.Fatal("missed respawn")
	}
	g.play.elapsed = g.play.limit
	g.step(0, 0)
	if !g.play.finished || g.Coins != 0 || g.play.won {
		t.Fatal("timeout")
	}
	g.key("r")
	if g.play.elapsed != 0 || g.play.finished || g.play.penalty != 0 {
		t.Fatal("retry")
	}
	g.startArena(crab)
	for range 2700 {
		g.step(0, 0)
	}
	if !g.play.finished || g.play.won || g.hp() != 0 || g.Coins != 0 {
		t.Fatal("standing still must lose")
	}
	g.startArena(yard)
	g.key("e")
	g.play.choice = 6
	g.key("enter")
	if g.Decor[0] != 0 || g.Owned[6] || g.Coins != 0 {
		t.Fatal("insufficient coins")
	}
	g.key("1")
	g.play.choice = 1
	g.key("enter")
	if g.Decor[0] != 1 {
		t.Fatal("free starter")
	}
	g.leaveArena()
	g.Clock = tideTicks - 1
	g.step(0, 0)
	if g.Tide != 1 || g.visitor() != 1 || math.IsNaN(g.Pos.X) {
		t.Fatal("rotating event")
	}
}
