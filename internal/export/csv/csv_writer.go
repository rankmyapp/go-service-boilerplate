// Package csv streams CSV exports for charts and tables.
package csv

import (
	"context"
	"encoding/csv"
	"io"
	"iter"
)

const contentType = "text/csv; charset=utf-8"

// writeRows streams rows to w, checking ctx before each row and flushing
// every flushEvery rows so large files reach the client progressively.
func writeRows(ctx context.Context, w io.Writer, delimiter rune, rows iter.Seq[[]string]) error {
	const flushEvery = 500
	cw := csv.NewWriter(w)
	cw.Comma = delimiter
	n := 0
	for row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := cw.Write(row); err != nil {
			return err
		}
		if n++; n%flushEvery == 0 {
			cw.Flush()
			if err := cw.Error(); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}
