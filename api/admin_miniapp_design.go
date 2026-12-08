package api

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// DesignUploadPath это адрес загрузки архива своего дизайна: тело это сам zip до core.DesignMaxZip.
const DesignUploadPath = "/api/admin/miniapp/designs"

// designUploadTimeout это сколько может идти загрузка архива: 5 МБ по медленной сети не укладываются в общие
// 30 секунд сервера.
const designUploadTimeout = 5 * time.Minute

// AdminDesignArchive это загруженный архив своего дизайна.
type AdminDesignArchive struct {
	SHA       string    `json:"sha"`
	Size      int       `json:"size"`     // байт архива
	Files     int       `json:"files"`    // файлов после проверки
	Unpacked  int64     `json:"unpacked"` // байт распакованных файлов
	ByTg      int64     `json:"by_tg"`
	CreatedAt time.Time `json:"created_at"`
	// Active: архив в app.design_sha, его видят абоненты при виде «Свой» с источником archive.
	Active bool `json:"active"`
	// URL это страница архива на домене бота, /design/<sha>/index.html.
	URL string `json:"url"`
}

// AdminDesignArchives это архивы своего дизайна, новые первыми, и пределы загрузки.
type AdminDesignArchives struct {
	Items  []AdminDesignArchive `json:"items"`
	Limits AdminDesignZipLimits `json:"limits"`
}

// AdminDesignZipLimits это пределы архива: страница проверяет размер файла до загрузки.
type AdminDesignZipLimits struct {
	Zip      int64 `json:"zip"`      // байт архива
	Unpacked int64 `json:"unpacked"` // байт распакованных файлов
	Files    int   `json:"files"`
}

// AdminDesignActivate это архив, который владелец делает активным.
type AdminDesignActivate struct {
	SHA string `json:"sha"`
}

func designArchive(d core.Design) AdminDesignArchive {
	return AdminDesignArchive{SHA: d.SHA, Size: d.Size, Files: d.Files, Unpacked: d.Unpacked, ByTg: d.ByTg,
		CreatedAt: d.CreatedAt, Active: d.Active, URL: core.DesignPage(d.SHA)}
}

func (a *adminAPI) designsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.Designs(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminDesignArchives{Items: []AdminDesignArchive{},
		Limits: AdminDesignZipLimits{Zip: core.DesignMaxZip, Unpacked: core.DesignMaxUnpacked, Files: core.DesignMaxFiles}}
	for _, d := range list {
		out.Items = append(out.Items, designArchive(d))
	}
	return out, nil
}

// designUpload принимает архив телом как есть, с типом application/zip. Больше 5 МБ: отказ с пределом
// в подсказке, дальше предела тело не читается.
func (a *adminAPI) designUpload(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/zip" {
		return nil, core.WithDetail(core.ErrInvalid, "архив отправляется телом с типом application/zip")
	}
	tooBig := core.WithDetail(core.ErrDesignTooBig, "архив больше 5 МБ")
	if r.ContentLength > core.DesignMaxZip {
		return nil, tooBig
	}
	rc := http.NewResponseController(w)
	until := time.Now().Add(designUploadTimeout)
	for _, set := range []func(time.Time) error{rc.SetReadDeadline, rc.SetWriteDeadline} {
		// Без своего соединения (тестовый ответ) сроки не меняются: это не ошибка.
		if err := set(until); err != nil && !errors.Is(err, http.ErrNotSupported) {
			return nil, err
		}
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, core.DesignMaxZip))
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &big):
		return nil, tooBig
	case err != nil:
		return nil, core.ErrInvalid
	}
	d, err := a.d.Core.UploadDesign(r.Context(), ad.Actor, data)
	if err != nil {
		return nil, err
	}
	return designArchive(d), nil
}

func (a *adminAPI) designActivate(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminDesignActivate
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.d.Core.ActivateDesign(r.Context(), ad.Actor, in.SHA); err != nil {
		return nil, err
	}
	return a.designsList(w, r, ad)
}
