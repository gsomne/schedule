// Package migrations хранит SQL-миграции внутри исполняемого файла.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
