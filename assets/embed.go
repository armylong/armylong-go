package assets

import "embed"

//go:embed all:static all:templates
var FS embed.FS
