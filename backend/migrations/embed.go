package migrations

import "embed"

// FS contains the Atlas-generated migration files
// and their checksum manifest.
//
//go:embed *.sql atlas.sum
var FS embed.FS
