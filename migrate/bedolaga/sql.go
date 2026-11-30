package bedolaga

import (
	"io"

	"github.com/32-Enterprise/worker/migrate/pgdump"
)

// readSQL читает database.sql (pg_dump plain) или такой же дамп без архива.
func readSQL(r io.Reader, lim pgdump.Limits, bl *builder) error {
	rd := pgdump.NewReader(r, lim, tables...)
	for {
		row, err := rd.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		vals := map[string]any{}
		for _, c := range row.Columns() {
			if v, ok := row.Get(c); ok {
				vals[c] = v
			}
		}
		bl.add(row.Table, vals)
	}
}
