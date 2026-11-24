// Package migrations embute os arquivos .sql no binário Go.
// Assim o deploy leva as migrations junto, sem precisar copiar pasta nenhuma.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
