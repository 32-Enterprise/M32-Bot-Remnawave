package bedolaga

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/32-Enterprise/worker/migrate/pgdump"
)

var errJSON = errors.New("database.json: не JSON бэкапа Bedolaga")

// readJSON читает database.json (orm-1.0) или старый одиночный JSON: {"metadata": ..., "data": {"<таблица>":
// [{колонка: значение}]}, ...}. Читает потоком: нужные таблицы по строке, остальное пропускает. maxRows это
// предел строк одной таблицы.
func readJSON(r io.Reader, maxRows int, bl *builder) error {
	br := bufio.NewReader(r)
	if bom, _ := br.Peek(3); bytes.Equal(bom, []byte("\xef\xbb\xbf")) {
		_, _ = br.Discard(3)
	}
	dec := json.NewDecoder(br)
	dec.UseNumber()
	if err := expect(dec, '{'); err != nil {
		return err
	}
	seen := false
	rows := map[string]int{} // строк таблицы: таблица и сам раздел data могут встретиться дважды
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return jsonErr(dec, err)
		}
		if key == "data" {
			seen = true
			err = readTables(dec, maxRows, rows, bl)
		} else {
			err = skip(dec)
		}
		if err != nil {
			return err
		}
	}
	if err := expect(dec, '}'); err != nil {
		return err
	}
	if !seen {
		return fmt.Errorf("%w: нет раздела data", errJSON)
	}
	return nil
}

func readTables(dec *json.Decoder, maxRows int, rows map[string]int, bl *builder) error {
	if err := expect(dec, '{'); err != nil {
		return err
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return jsonErr(dec, err)
		}
		table, _ := tok.(string)
		if !slices.Contains(tables, table) {
			if err := skip(dec); err != nil {
				return err
			}
			continue
		}
		if err := expect(dec, '['); err != nil {
			return err
		}
		for dec.More() {
			rows[table]++
			n := rows[table]
			if n > maxRows {
				return fmt.Errorf("%w: таблица %s, предел %d", pgdump.ErrTooManyRows, table, maxRows)
			}
			var vals map[string]any
			if err := dec.Decode(&vals); err != nil {
				if errors.Is(err, ErrTooBig) || errors.Is(err, ErrBroken) {
					return err
				}
				return fmt.Errorf("%w: строка %d таблицы %s не объект", errJSON, n, table)
			}
			bl.add(table, vals)
		}
		if err := expect(dec, ']'); err != nil {
			return err
		}
	}
	return expect(dec, '}')
}

// skip пропускает одно значение любой вложенности, не собирая его в память целиком.
func skip(dec *json.Decoder) error {
	depth := 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return jsonErr(dec, err)
		}
		if d, ok := tok.(json.Delim); ok {
			if d == '{' || d == '[' {
				depth++
			} else {
				depth--
			}
		}
		if depth == 0 {
			return nil
		}
	}
}

func expect(dec *json.Decoder, want json.Delim) error {
	tok, err := dec.Token()
	if err != nil {
		return jsonErr(dec, err)
	}
	if d, ok := tok.(json.Delim); !ok || d != want {
		return fmt.Errorf("%w: на байте %d ждали %q", errJSON, dec.InputOffset(), string(want))
	}
	return nil
}

// jsonErr не берёт текст ошибки encoding/json: в нём бывает кусок значения из бэкапа. Предел размера и битый
// архив передаются как есть.
func jsonErr(dec *json.Decoder, err error) error {
	if errors.Is(err, ErrTooBig) || errors.Is(err, ErrBroken) {
		return err
	}
	return fmt.Errorf("%w: ошибка разбора около байта %d", errJSON, dec.InputOffset())
}
