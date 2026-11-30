package bedolaga

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// dumpJSON пишет database.json orm-1.0: даты isoformat, JSON-колонки строкой с JSON внутри.
func dumpJSON(tables []table, version string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `{"metadata": {"version": %q, "tables_count": %d}, "data": {"server_squads": [{"x": [1, {"y": "]"}]}],`,
		version, len(tables))
	for ti, t := range tables {
		if ti > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "\n  %q: [", t.name)
		for ri, row := range t.rows {
			if ri > 0 {
				b.WriteString(",")
			}
			b.WriteString("{")
			for i, v := range row {
				if i > 0 {
					b.WriteString(", ")
				}
				var raw []byte
				switch x := v.(type) {
				case lit:
					raw = []byte(x)
				case date:
					raw, _ = json.Marshal(dt(x).Format("2006-01-02T15:04:05+00:00"))
				case squad:
					inner, _ := json.Marshal([]string(x))
					raw, _ = json.Marshal(string(inner))
				default:
					raw, _ = json.Marshal(x)
				}
				fmt.Fprintf(&b, "%q: %s", t.cols[i], raw)
			}
			b.WriteString("}")
		}
		b.WriteString("]")
	}
	b.WriteString("},\n\"associations\": {\"tariff_promo_groups\": []}}\n")
	return b.String()
}

// dumpSQLite пишет базу, как её держит SQLAlchemy: булевы 0 и 1, даты текстом без зоны, JSON текстом.
func dumpSQLite(t testing.TB, tables []table) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "bot #1?.sqlite")
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(path))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, tb := range tables {
		defs := make([]string, len(tb.cols))
		for i, c := range tb.cols {
			defs[i] = c + " " + tb.types[i]
		}
		if _, err := db.Exec("CREATE TABLE " + tb.name + " (" + strings.Join(defs, ", ") + ")"); err != nil {
			t.Fatal(err)
		}
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(tb.cols)), ", ")
		for _, row := range tb.rows {
			args := make([]any, len(row))
			for i, v := range row {
				switch x := v.(type) {
				case date:
					args[i] = dt(x).Format("2006-01-02 15:04:05.000000")
				case lit:
					args[i] = string(x)
				case squad:
					raw, _ := json.Marshal([]string(x))
					args[i] = string(raw)
				default:
					args[i] = x
				}
			}
			if _, err := db.Exec("INSERT INTO "+tb.name+" VALUES ("+marks+")", args...); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := db.Exec("CREATE VIEW v AS SELECT 1"); err != nil {
		t.Fatal(err)
	}
	return path
}
