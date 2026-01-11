//go:build linux && arm64

package layout

import (
	_ "embed"
)

//go:embed binaries/elk-layout-linux-arm64
var embeddedBinary []byte
