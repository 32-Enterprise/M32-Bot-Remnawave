package api

import (
	"encoding/base64"
	"errors"
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// maxIconBody это предел тела запроса с иконкой: 64 КБ картинки в base64 и немного на обёртку.
const maxIconBody = 96 << 10

// AdminAppIcon это иконка кабинета: своя или по умолчанию.
type AdminAppIcon struct {
	Custom    bool       `json:"custom"`
	UpdatedAt *time.Time `json:"updated_at"`
	// URL это адрес иконки с версией: после загрузки и сброса новый, админка показывает новую без перезагрузки.
	URL string `json:"url"`
}

// AdminAppIconSet это новая иконка: PNG в base64.
type AdminAppIconSet struct {
	PNG string `json:"png_base64"`
}

func (a *adminAPI) appIconGet(_ http.ResponseWriter, r *http.Request, _ adminCtx) (any, error) {
	_, at, err := a.d.Core.AppIcon(r.Context())
	if errors.Is(err, core.ErrNotFound) {
		return AdminAppIcon{URL: a.d.Core.AppIconURL(r.Context())}, nil
	}
	if err != nil {
		return nil, err
	}
	return AdminAppIcon{Custom: true, UpdatedAt: optTime(at), URL: a.d.Core.AppIconURL(r.Context())}, nil
}

func (a *adminAPI) appIconSet(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminAppIconSet
	if err := DecodeMax(w, r, &in, maxIconBody); err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(in.PNG)
	if err != nil {
		return nil, core.ErrInvalid
	}
	if err := a.d.Core.SetAppIcon(r.Context(), ad.Actor, data); err != nil {
		return nil, err
	}
	return a.appIconGet(w, r, ad)
}

func (a *adminAPI) appIconReset(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in EmptyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.d.Core.ResetAppIcon(r.Context(), ad.Actor); err != nil {
		return nil, err
	}
	return a.appIconGet(w, r, ad)
}
