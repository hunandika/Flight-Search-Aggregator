package client

import "embed"

//go:embed mockdata/*.json
var MockFS embed.FS
