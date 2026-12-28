package migrations

import "embed"

// FS embeds SQL migration files so binaries can migrate without a local checkout.
//
//go:embed *.sql
var FS embed.FS
