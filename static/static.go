// Package static embeds the public assets into the binary.
package static

import "embed"

//go:embed css demo
var Files embed.FS
