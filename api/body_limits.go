package api

import "github.com/32-Enterprise/worker/core"

// bigBodies это адреса, которым мало общего предела тела сервера: файл бэкапа при переезде, фото экрана
// в base64 и архив своего дизайна. Обработчик каждого сам держит свой предел, а сервер не даёт читать больше.
var bigBodies = map[string]int64{
	"POST " + DesignUploadPath:          core.DesignMaxZip,
	"POST /api/admin/migrate/preview":   core.MaxBotBackup,
	"POST /api/admin/migrate/apply":     core.MaxBotBackup,
	"POST /api/admin/design/photo":      maxPhotoBody,
	"POST /api/admin/bot-profile/photo": maxBotPhotoBody,
}

// BodyMax это предел тела запроса для метода и адреса: свой у адресов из bigBodies, у остальных def.
func BodyMax(method, path string, def int64) int64 {
	if n, ok := bigBodies[method+" "+path]; ok {
		return n
	}
	return def
}
