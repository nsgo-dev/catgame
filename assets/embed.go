// Package assets embeds the resources used by the GPU and canvas renderers and the audio mixer.
package assets

import "embed"

// Files holds scene geometry, cat walk cycles and canvas sprites under their asset-relative paths.
//
//go:embed art/*.png models/*.glb models/cats/*.glb models/walk/*.png
var Files embed.FS

// CatManifest lists the selectable looks in gallery order.
//
//go:embed models/cats.json
var CatManifest []byte

// IslandShader is the WGSL source shared by the scene and renderer tests.
//
//go:embed shaders/island.wgsl
var IslandShader string

//go:embed music/day.wav
var daySong []byte

//go:embed music/night.wav
var nightSong []byte

//go:embed music/yard.wav
var yardSong []byte

//go:embed music/surf.wav
var surfSong []byte

//go:embed music/king.wav
var kingSong []byte

//go:embed music/onsen.wav
var onsenSong []byte

// Soundtrack maps the in-game theme names to stereo WAV data.
var Soundtrack = map[string][]byte{"onsen": onsenSong, "day": daySong, "night": nightSong, "yard": yardSong, "surf": surfSong, "king": kingSong}
