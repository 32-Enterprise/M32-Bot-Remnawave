package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// maxBody это предел тела запроса в байтах. Телу кабинета и админки хватает пары строк.
const maxBody = 16 << 10

// Decode разбирает тело запроса в dst. Тело это один JSON-объект не больше maxBody без неизвестных полей.
// Больше предела: core.ErrTooLong, читать дальше предела не будет. Остальное: core.ErrInvalid.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	return DecodeMax(w, r, dst, maxBody)
}

// DecodeMax это Decode с другим пределом тела, для запросов с файлом.
func DecodeMax(w http.ResponseWriter, r *http.Request, dst any, limit int64) error {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		return bodyError(err)
	}
	// Повтор ключа в объекте: разные разборщики берут разное значение, а мы не берём никакое.
	if hasDuplicateKey(raw) {
		return core.ErrInvalid
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return bodyError(err)
	}
	// После объекта допустимы только пробелы: второе значение или мусор это ошибка.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return core.ErrInvalid
		}
		return bodyError(err)
	}
	return nil
}

// hasDuplicateKey говорит, что в каком-то объекте JSON ключ повторяется. Неразборчивый JSON тут не ошибка:
// его отклонит основной разбор.
func hasDuplicateKey(raw []byte) bool {
	type level struct {
		keys    map[string]bool // nil у массива
		wantKey bool
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	var stack []level
	valueDone := func() { // готовое значение: объект выше снова ждёт ключ
		if n := len(stack); n > 0 && stack[n-1].keys != nil {
			stack[n-1].wantKey = true
		}
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return false
		}
		if d, ok := tok.(json.Delim); ok {
			switch d {
			case '{':
				stack = append(stack, level{keys: map[string]bool{}, wantKey: true})
			case '[':
				stack = append(stack, level{})
			default:
				stack = stack[:len(stack)-1]
				valueDone()
			}
			continue
		}
		if n := len(stack); n > 0 && stack[n-1].keys != nil && stack[n-1].wantKey {
			k, _ := tok.(string)
			if stack[n-1].keys[k] {
				return true
			}
			stack[n-1].keys[k], stack[n-1].wantKey = true, false
			continue
		}
		valueDone()
	}
}

func bodyError(err error) error {
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		return core.ErrTooLong
	}
	return core.ErrInvalid
}
