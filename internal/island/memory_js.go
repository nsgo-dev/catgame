package island

import (
	"runtime/debug"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/core"
)

// A 1:1 fallback map keeps its pixel count below the web canvas cache budget.
const density = 1

func init() {
	// WebAssembly memory cannot shrink after a large startup allocation.
	debug.SetGCPercent(25)
	// A connected mouse may change the primary pointer without changing the device.
	if nav := js.Global().Get("navigator"); nav.Truthy() {
		ua := nav.Get("userAgent").String()
		mobileBrowser = strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad") || strings.Contains(ua, "Android") || strings.Contains(ua, "Mobile/")
		if points := nav.Get("maxTouchPoints"); points.Type() == js.TypeNumber && points.Int() > 1 && nav.Get("platform").String() == "MacIntel" {
			mobileBrowser = true
		}
	}
}

func browserPNG(data []byte) core.ImageSource {
	// One object URL per embedded sprite, shared for the document's lifetime. The web canvas retains only eight pixel sources (https://github.com/nsgo-dev/nsgo/issues/2743).
	global := js.Global()
	bytes := global.Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(bytes, data)
	blob := global.Get("Blob").New([]any{bytes}, map[string]any{"type": "image/png"})
	return core.ImageSource{URI: global.Get("URL").Call("createObjectURL", blob).String()}
}
