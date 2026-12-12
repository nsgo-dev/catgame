package main

import (
	"github.com/nsgo-dev/catgame/internal/island"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

//go:generate go run ./tools/score.go

func main() {
	nsgo.Run(island.Root, nsgo.WindowSize(1296, 810), nsgo.WindowMaximized(), nsgo.WindowTitleBar(core.TitleBarHidden, 24))
}
