//go:build linux && amd64

package layout

import (
	_ "embed"
)

//go:embed binaries/elk-layout-linux-amd64
var embeddedBinary []byte
