<p align="center">
  <a href="https://catgame.nsgo.games/"><img src="assets/icon.png" width="88" alt="Play Little Orange Island"></a>
</p>

<h1 align="center">Little Orange Island</h1>

<p align="center">A 3D cat adventure built in Go with NSGo and Kiln.</p>

<p align="center">
  <strong><a href="https://catgame.nsgo.games/">Play in your browser</a></strong> ·
  <a href="https://catgame.nsgo.games/trailer.mp4">Watch trailer</a> ·
  <a href="#run-locally">Run locally</a> ·
  <a href="#contributing">Contribute</a> ·
  <a href="LICENSE">Apache 2.0</a>
</p>

<p align="center">
  <a href="https://catgame.nsgo.games/trailer.mp4"><img src=".github/trailer.webp" width="864" alt="Watch the 30-second Little Orange Island gameplay trailer with music and sound effects"></a>
</p>

Pick one of 60 cat looks, follow the trail to the windmill, and meet the island’s residents. Help a neighbor find a lost item, dive off the coast, or spend a rainy afternoon decorating your courtyard. The island changes with the weather and the time of day.

<p align="center">
  <img src="https://files.sugi.moe/q2mere78.png" width="32%" alt="An orange cat outside a cottage on the path to the windmill">
  <img src="https://files.sugi.moe/24qsmajd.png" width="32%" alt="The cat exploring a sunny clearing">
  <img src="https://files.sugi.moe/8jacayxl.png" width="32%" alt="A glowing lighthouse at dusk">
</p>

The game is in **Simplified Chinese**. On a phone, turn to landscape, move with the left stick, and drag on the right to look around. Progress stays on your device. After the first online session finishes caching, you can reopen the game offline while the browser keeps those files.

## Controls

| Action | Keyboard and mouse |
| --- | --- |
| Move · dash · jump | WASD or arrow keys · Shift · Space |
| Look around · zoom | Drag · scroll |
| Meow · heal | E · Q |
| Character · bag · quests · map | C · B · J · M |
| Activities · courtyard | F · H |
| Toggle music · toggle all sound | U · V |

## Run locally

Use Go 1.27.5 and a graphical desktop. The repository includes the models, sprites and music. You only need the asset tools when changing them.

```sh
git clone https://github.com/nsgo-dev/catgame.git
cd catgame
go run .
```

### Build for the web

Run these commands from the repository root with Python 3.11 or later. The build script uses the NSGo version in [go.mod](go.mod) and assembles the game, loading screen and offline cache worker in `dist/pages`. Move any previous `dist/pages` build aside before rebuilding.

```sh
python3 tools/build_web.py
python3 -m http.server 8000 --bind 127.0.0.1 --protocol HTTP/1.1 --directory dist/pages
```

Open `http://127.0.0.1:8000/`. The source lives on `main`. GitHub Pages publishes the contents of `gh-pages` at [catgame.nsgo.games](https://catgame.nsgo.games/).

## Project map

| Path | What lives here |
| --- | --- |
| [main.go](main.go) · [nsgo.yaml](nsgo.yaml) | Native window, application identity and build settings |
| [internal/island](internal/island) | [Game loop and saves](internal/island/app.go), [world state](internal/island/world.go), [renderer](internal/island/renderer.go), [touch input](internal/island/touch.go) and tests |
| [assets](assets) | Embedded GLB models, 2D fallback sprites, shaders and music |
| [tools](tools) | Kiln scene generators, score synthesis and Web packaging |
| [web](web) | Launch screen, PWA manifest, sharing metadata and service worker |

## Contributing

For a bug report, [open an issue](https://github.com/nsgo-dev/catgame/issues/new) with your platform, steps to reproduce and what happened. For a gameplay change, add a regression test next to the affected code. Include before and after captures for visual changes.

Run the same checks as [CI](.github/workflows/ci.yml) before opening a pull request against `main`.

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test -count=1 ./...
go build ./...
python3 tools/build_web.py
```

<details>
<summary>Regenerating game assets</summary>

Run these commands from the repository root. They overwrite the corresponding tracked assets. Review the diff before committing.

| Task | Command |
| --- | --- |
| Synthesize the six music tracks | `go generate .` |
| Export island geometry with Kiln | `python3 tools/bake.py models` |
| Export selectable cats with Kiln | `python3 tools/breeds.py` |
| Render the cat portraits and walk cycles on a GPU | `go test -tags catart -count=1 -run '^TestBakeCatArt$' ./internal/island` |

Set `KILN` to the executable path if `kiln` is unavailable on your PATH. The canvas artwork tools also use ImageMagick.

</details>

## License

The project’s original code and assets are licensed under the [Apache License 2.0](LICENSE). Third-party components retain their own licenses. The Web build includes third-party notices.
