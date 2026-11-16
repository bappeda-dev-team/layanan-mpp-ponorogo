package migrations

import "embed"

//go:embed *.sql seeds/*.sql
var Files embed.FS
