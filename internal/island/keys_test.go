package island

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestHeldKeysFollowLayout(t *testing.T) {
	for _, tt := range []struct {
		name, code string
		before     string // pressed first, to show the layout's script
		layout     map[string]string
		want       bool
	}{
		{"US", "KeyW", "", nil, true},
		{"Russian", "KeyW", "", map[string]string{"KeyW": "ц"}, true},
		{"Hebrew punctuation", "KeyW", "KeyO", map[string]string{"KeyW": "'", "KeyO": "ם"}, true},
		{"AZERTY by letter", "KeyZ", "", map[string]string{"KeyW": "z", "KeyZ": "w"}, true},
		{"AZERTY by position", "KeyW", "", map[string]string{"KeyW": "z", "KeyZ": "w"}, false},
		{"Dvorak punctuation", "KeyW", "KeyS", map[string]string{"KeyW": ",", "KeyS": "o"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := newGame()
			env := core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, KeyCodeNames: tt.layout}
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node { return play(cx, g) }, nsgotest.Size(1296, 810), nsgotest.Environment(env))
			app.Advance(100 * time.Millisecond)
			if tt.before != "" {
				app.KeyCodeDown(tt.before)
				app.Advance(100 * time.Millisecond)
				app.KeyCodeUp(tt.before)
			}
			start := g.Pos
			app.KeyCodeDown(tt.code)
			app.Advance(200 * time.Millisecond)
			app.KeyCodeUp(tt.code)
			if moved := g.Pos != start; moved != tt.want {
				t.Fatalf("moved = %v, want %v", moved, tt.want)
			}
			stop := g.Pos
			app.Advance(200 * time.Millisecond)
			if g.Pos != stop {
				t.Fatal("key release did not stop movement")
			}
		})
	}
}
