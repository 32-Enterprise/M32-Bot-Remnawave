package main

import (
	"net/http"

	"github.com/32-Enterprise/worker/api"
)

// maxBody это предел тела запроса для всего сервера.
const maxBody = 1 << 20

// bodyLimit ограничивает тело запроса: 1 МБ, а архиву своего дизайна, бэкапу для переезда и фото экрана их
// пределы из api.BodyMax. Свой предел обработчик проверяет и сам, этот не даёт читать больше ни одному адресу.
func bodyLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r2 := *r
		r2.Body = http.MaxBytesReader(w, r.Body, api.BodyMax(r.Method, r.URL.Path, maxBody))
		next.ServeHTTP(w, &r2)
	})
}
