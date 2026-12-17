// Package webui embeds the shared browser modules used by the demo UIs.
package webui

import "embed"

// Assets contains the shared JS modules under assets/js.
//
//go:embed assets
var Assets embed.FS
