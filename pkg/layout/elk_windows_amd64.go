//go:build windows && amd64

package layout

import (
	_ "embed"
)

//go:embed binaries/elk-layout-windows-amd64.exe
var embeddedBinary []byte
