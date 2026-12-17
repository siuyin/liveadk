// Package assets embeds the shared browser modules used by the demo UIs.
package assets

import (
	"embed"
	"io/fs"
)

//go:embed js
var jsFiles embed.FS

// FS returns the embedded shared JS modules, with paths rooted at js/.
func FS() fs.FS {
	return jsFiles
}
