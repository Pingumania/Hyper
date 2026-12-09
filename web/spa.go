//go:build spa

package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS

// FS is the SPA built by npm run build.
var FS, _ = fs.Sub(build, "build")
