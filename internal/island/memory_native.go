//go:build !js

package island

import "github.com/nsgo-dev/nsgo/core"

const density = 2

var browserPNG func([]byte) core.ImageSource
