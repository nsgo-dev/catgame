package island

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nsgo-dev/nsgo/core"
)

// heldKeys matches held letters as cx.OnKey matches presses: by what the layout types, or by the US position on a layout of another script such as Cyrillic. core.KeyHeld follows only the layout, so WASD would not move the cat there.
//
// It learns the script from the keys pressed. Chrome's layout map, which core.KeyCodeLabel reads, describes a Latin layout even while a Cyrillic one is active.
type heldKeys struct{ otherScript bool }

// watch notes the script of the letters held now. Punctuation says nothing: Hebrew types some at Q and W, as Dvorak does.
func (h *heldKeys) watch(cx *core.Scope) {
	for _, name := range core.KeysDown(cx) {
		r, size := utf8.DecodeRuneInString(name)
		if unicode.IsLetter(r) && (size == len(name) || r >= utf8.RuneSelf) {
			h.otherScript = !unicode.Is(unicode.Latin, r)
		}
	}
}

func (h *heldKeys) held(cx *core.Scope, key string) bool {
	return core.KeyHeld(cx, key) ||
		h.otherScript && len(key) == 1 && core.KeyCodeHeld(cx, "Key"+strings.ToUpper(key))
}
