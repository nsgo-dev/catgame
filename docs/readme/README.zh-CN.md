<p align="center">
  <a href="https://catgame.nsgo.games/"><img src="../../assets/icon.png" width="88" alt="开始玩小橘岛"></a>
</p>

<h1 align="center">小橘岛</h1>

<p align="center">
  <a href="../../README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">一款用 Go、NSGo 和 Kiln 制作的 3D 小猫冒险游戏。</p>

<p align="center">
  <strong><a href="https://catgame.nsgo.games/">在浏览器中游玩</a></strong> ·
  <a href="https://catgame.nsgo.games/trailer.mp4">观看预告片</a> ·
  <a href="#本地运行">本地运行</a> ·
  <a href="#开发">参与开发</a> ·
  <a href="../../LICENSE">Apache 2.0</a>
</p>

<p align="center">
  <a href="https://catgame.nsgo.games/trailer.mp4"><img src="../../.github/trailer.webp" width="864" alt="观看 30 秒的小橘岛实机预告片，含音乐和音效"></a>
</p>

从 60 种猫咪外观中挑一只，沿着小路走到风车，认识岛上的居民。帮邻居找回失物，在海边潜水，或在下雨的午后布置自己的庭院。小岛会随天气和昼夜变化。

<p align="center">
  <img src="https://files.sugi.moe/q2mere78.png" width="32%" alt="通往风车小路上，一只橘猫站在小屋外">
  <img src="https://files.sugi.moe/24qsmajd.png" width="32%" alt="小猫在阳光下的林间空地探索">
  <img src="https://files.sugi.moe/8jacayxl.png" width="32%" alt="黄昏时发光的灯塔">
</p>

游戏界面为**简体中文**。在手机上请横屏游玩，用左侧摇杆移动，在右侧拖动环顾四周。进度保存在你的设备上。第一次在线游玩并完成缓存后，只要浏览器保留这些文件，就可以离线重新打开游戏。

## 操作

| 动作 | 键盘和鼠标 |
| --- | --- |
| 移动 · 冲刺 · 跳跃 | WASD 或方向键 · Shift · 空格 |
| 环顾 · 缩放 | 拖动 · 滚轮 |
| 喵叫 · 疗伤 | E · Q |
| 角色 · 背包 · 任务 · 地图 | C · B · J · M |
| 活动 · 庭院 | F · H |
| 开关音乐 · 开关全部声音 | U · V |

## 本地运行

需要 Go 1.27.5 和图形桌面环境。存储库已包含模型、精灵图和音乐，只有修改它们时才需要资源工具。

```sh
git clone https://github.com/nsgo-dev/catgame.git
cd catgame
go run .
```

### 构建网页版

在存储库根目录用 Python 3.11 或更高版本运行以下命令。构建脚本使用 [go.mod](../../go.mod) 中的 NSGo 版本，把游戏、加载页和离线缓存 Worker 组装到 `dist/pages`。重新构建前先把旧的 `dist/pages` 移走。

```sh
python3 tools/build_web.py
python3 -m http.server 8000 --bind 127.0.0.1 --protocol HTTP/1.1 --directory dist/pages
```

打开 `http://127.0.0.1:8000/`。源代码在 `main` 分支，GitHub Pages 把 `gh-pages` 分支的内容发布到 [catgame.nsgo.games](https://catgame.nsgo.games/)。

## 开发

代码结构见 [ARCHITECTURE.md](../../ARCHITECTURE.md)，协作规则见 [AGENTS.md](../../AGENTS.md)。报告问题请[新建 Issue](https://github.com/nsgo-dev/catgame/issues/new)，写明平台、复现步骤和实际现象。

向 `main` 提交拉取请求前，运行与 [CI](../../.github/workflows/ci.yml) 相同的检查：

```sh
gofmt -l .
go mod tidy -diff
go vet ./...
go test -count=1 ./...
go build ./...
python3 tools/build_web.py
```

<details>
<summary>重新生成游戏资源</summary>

在存储库根目录运行以下命令。它们会覆盖对应的已跟踪资源，提交前请检查差异。

| 任务 | 命令 |
| --- | --- |
| 合成六首背景音乐 | `go generate .` |
| 用 Kiln 导出岛屿几何体 | `python3 tools/bake.py models` |
| 用 Kiln 导出可选猫咪 | `python3 tools/breeds.py` |
| 用 GPU 渲染猫咪头像和行走动画 | `go test -tags catart -count=1 -run '^TestBakeCatArt$' ./internal/island` |

如果 PATH 中没有 `kiln`，把 `KILN` 设为它的可执行文件路径。画布美术工具还需要 ImageMagick。

</details>

## 许可证

本项目的原创代码和资源采用 [Apache License 2.0](../../LICENSE) 授权。第三方组件保留各自的许可证，网页版附带第三方声明。
