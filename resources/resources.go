// Package resources embeds the server-rendered views in the binary.
package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

// Views is the embedded views directory.
var Views, _ = fs.Sub(files, "views")
