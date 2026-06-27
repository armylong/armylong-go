package assets

import "embed"

//go:embed all:static all:templates
var FS embed.FS

//go:embed all:static/long-cli/_index/assets/shell
var LongCliFS embed.FS
