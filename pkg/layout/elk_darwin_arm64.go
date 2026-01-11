//go:build darwin && arm64

package layout

import (
	_ "embed"
)

//go:embed binaries/elk-layout-darwin-arm64
var embeddedBinary []byte
