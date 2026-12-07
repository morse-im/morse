package static

import "embed"

// FS contains the static assets served at /static/.
//
//go:embed *.css
var FS embed.FS
