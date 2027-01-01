package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// AdminSetupStep это шаг первой настройки. Key: brand, tariffs, gateway, support, check. Done по живому состоянию:
// шаг, сделанный на любом экране, отмечен сам. Screen это экран админки, где шаг делается (пусто у проверки бота:
// она на экране первой настройки), Target что открыть на нём.
type AdminSetupStep struct {
	Key    string `json:"key"`
	Done   bool   `json:"done"`
	Screen string `json:"screen"`
	Target string `json:"target"`
}

// AdminSetup это первая настройка: пять шагов по порядку, сколько не сделано и показывать ли её владельцу.
type AdminSetup struct {
	Steps []AdminSetupStep `json:"steps"`
	Left  int              `json:"left"`
	Shown bool             `json:"shown"`
}

// AdminCheckPart это часть проверки бота. Key: panel (панель отвечает), message (сообщение владельцу ушло).
// Reason это код причины, пусто, если часть прошла: down (панель не ответила), not_sent (Telegram не принял сообщение).
type AdminCheckPart struct {
	Key    string `json:"key"`
	OK     bool   `json:"ok"`
	Reason string `json:"reason"`
}

// AdminSetupCheck это итог проверки бота: прошла ли она целиком, части по порядку и первая настройка после неё.
type AdminSetupCheck struct {
	OK    bool             `json:"ok"`
	Parts []AdminCheckPart `json:"parts"`
	Setup AdminSetup       `json:"setup"`
}

func (a *adminAPI) setupGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	s, err := a.d.Core.SetupState(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	return setupOut(s), nil
}

func (a *adminAPI) setupCheck(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	res, err := a.d.Core.SetupCheck(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminSetupCheck{OK: res.OK, Parts: make([]AdminCheckPart, 0, len(res.Parts)), Setup: setupOut(res.Setup)}
	for _, p := range res.Parts {
		out.Parts = append(out.Parts, AdminCheckPart{Key: p.Key, OK: p.OK, Reason: p.Reason})
	}
	return out, nil
}

func (a *adminAPI) setupHide(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	s, err := a.d.Core.SetupHide(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	return setupOut(s), nil
}

func setupOut(s core.Setup) AdminSetup {
	out := AdminSetup{Steps: make([]AdminSetupStep, 0, len(s.Steps)), Left: s.Left, Shown: s.Shown}
	for _, st := range s.Steps {
		out.Steps = append(out.Steps, AdminSetupStep{Key: st.Key, Done: st.Done, Screen: st.Screen, Target: st.Target})
	}
	return out
}
