// Package static embeds the stylesheet and future browser assets.
package static

import "embed"

// FS contains the static assets served at /static/.
//
//go:embed *.css *.js
var FS embed.FS
