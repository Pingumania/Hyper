//go:build !spa

package web

import (
	"embed"
	"io/fs"
)

//go:embed placeholder
var placeholder embed.FS

// FS is a one-page stand-in for the SPA, so the binary builds without Node; build with -tags spa to embed the real one.
var FS, _ = fs.Sub(placeholder, "placeholder")
