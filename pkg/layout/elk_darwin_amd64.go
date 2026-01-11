//go:build darwin && amd64

package layout

import (
	_ "embed"
)

//go:embed binaries/elk-layout-darwin-amd64
var embeddedBinary []byte
