# Little Orange Island architecture

Little Orange Island is a single NSGo application. One `core.Canvas` draws the HUD over a `gpu.View` that renders the 3D island, and a fixed 60 Hz game loop advances one in-memory `game` value. The same code runs as a native desktop app and as a WebAssembly build published on GitHub Pages.

## Code map

| Path | Responsibility |
| --- | --- |
| [main.go](main.go) · [nsgo.yaml](nsgo.yaml) | Window options, application identity and build settings |
| [internal/island](internal/island) | Everything in the game: simulation, input, saves, HUD, canvas fallback, GPU renderer and tests |
| [assets](assets) | Embedded GLB models, cat walk cycles, 2D sprites, the WGSL shader and synthesized music |
| [tools](tools) | Kiln scene generators (Python), music synthesis (`go generate`) and Web packaging |
| [web](web) | Launch page, PWA manifest, sharing metadata and offline service worker copied into the Pages build |

Shared engine pieces (game loop, glTF loading, math, saves, sound, letterboxing) come from the `github.com/nsgo-dev/nsgo-game` packages; keep game-specific logic here and generic helpers there.

## Boundaries

- The simulation in `internal/island` is plain Go state advanced by `game.step` and `game.key`. Rendering and input code read it; they never own gameplay state.
- The canvas renderer is a complete, playable fallback. Devices without a GPU, software adapters, lost devices and renderer errors all fall back to it, so every feature needs a 2D presentation.
- HUD layout uses a fixed 1296×810 coordinate space scaled by `screen.Viewport`; hit tests convert pointer positions into that space.
- Only permanent progress belongs in the save. Transient UI and activity state must not leak into `progress`.
- Generated assets are committed. Tools overwrite them, so the Go build never needs Kiln, ImageMagick or Python.
- `internal/island/memory_js.go` holds Web-only memory and image workarounds; keep browser specifics behind its `js` build tag.

## Core flows

**Frame.** `gameloop.Loop` runs `Update` at 60 Hz: it reads held keys and touch input, steps the simulation and persists when progress changes. `Draw` bumps a frame signal only while something animates, so an idle paused screen stops redrawing. `gpu.View` draws the 3D scene each frame and the canvas overlays the HUD or, without a renderer, the 2D map.

**Input.** Keyboard keys map to `game.key`. Mouse clicks go through HUD hit tests before camera drags. On phones and coarse-pointer browsers, a touch layout with a stick and buttons replaces them and asks the player to rotate in portrait.

**Web build.** `tools/build_web.py` builds with the NSGo CLI at the version in `go.mod`, merges the bundle with `web/` and rewrites fingerprinted asset names. `web/sw.js` caches the streamed game modules so a cached session reopens offline.

## Data and state

Progress is a single `progress` value saved through `save.NewStorageStore` on the app's `cx.Storage()` under the `catgame` key with schema version 1. A save that fails to load for any reason other than "not found" makes the session read-only instead of overwriting it. Load-time normalization upgrades older saves.

## Verification

`go test ./...` runs simulation unit tests and `nsgotest` UI tests that drive the real `play` root with keys and screenshots. The `catart` tag gates the GPU bake of cat portraits. Check visual changes, touch layout and the Web build by hand in a browser.
