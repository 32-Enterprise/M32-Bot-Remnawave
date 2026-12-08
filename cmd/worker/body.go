package main

import (
	"net/http"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/core"
)

// maxBody это предел тела запроса для всего сервера.
const maxBody = 1 << 20

// bodyLimit ограничивает тело запроса: 1 МБ, загрузке архива своего дизайна его предел 5 МБ. Свой предел
// обработчик проверяет и сам, этот не даёт читать больше ни одному адресу.
func bodyLimit(next http.Handler) http.Handler {
	small := http.MaxBytesHandler(next, maxBody)
	design := http.MaxBytesHandler(next, core.DesignMaxZip)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == api.DesignUploadPath {
			design.ServeHTTP(w, r)
			return
		}
		small.ServeHTTP(w, r)
	})
}
