package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// keyRate это предел запросов по одному ключу чтения за минуту. Свой сервис владельца опрашивает сводку и списки,
// ему хватает с запасом; ключ, который утёк в чужой скрипт, дальше предела не разгонится.
const keyRate = 120

// AdminReadKey это ключ чтения своего сервиса владельца в списке. Самого ключа здесь нет: он показывается один раз.
type AdminReadKey struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	IP        string     `json:"ip"`
	CreatedAt time.Time  `json:"created_at"`
	SeenAt    *time.Time `json:"seen_at"`
	Disabled  bool       `json:"disabled"`
}

// AdminReadKeyList это ключи чтения, отключённые тоже.
type AdminReadKeyList struct {
	Items []AdminReadKey `json:"items"`
}

// AdminReadKeyNew это новый ключ чтения: заявка «Да» и сам ключ. Ключ отдаётся только здесь, один раз,
// и работает после «Да» владельца в боте.
type AdminReadKeyNew struct {
	AdminSettingResult
	Token string `json:"token"`
}

func (a *adminAPI) keysList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.ReadKeys(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminReadKeyList{Items: make([]AdminReadKey, 0, len(list))}
	for _, k := range list {
		out.Items = append(out.Items, AdminReadKey{ID: k.ID, Name: k.Name, IP: k.IP, CreatedAt: k.CreatedAt,
			SeenAt: optTime(k.SeenAt), Disabled: !k.DisabledAt.IsZero()})
	}
	return out, nil
}

func (a *adminAPI) keyCreate(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Name string `json:"name"`
		IP   string `json:"ip"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	token, p, err := a.d.Core.RequestReadKey(r.Context(), ad.Actor, in.Name, in.IP)
	if err != nil {
		return nil, err
	}
	return AdminReadKeyNew{AdminSettingResult: AdminSettingResult{Pending: true, ConfirmID: p.ID, ExpiresAt: optTime(p.ExpiresAt)},
		Token: token}, nil
}

func (a *adminAPI) keyOff(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	return nil, a.d.Core.DisableReadKey(r.Context(), ad.Actor, id)
}

// readKeyToken отдаёт ключ чтения из заголовка Authorization: Bearer wk_... Другой заголовок Authorization
// (Basic от прокси перед админкой, чужой Bearer) ключом не считается: такой запрос идёт как раньше, по cookie.
func readKeyToken(r *http.Request) (string, bool) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token, ok && strings.HasPrefix(token, core.ReadKeyPrefix)
}

// keyAuth это вход по ключу чтения: адрес, право и «Да» проверяет ядро (ReadKeyActor), предел частоты свой
// у каждого ключа.
func (a *adminAPI) keyAuth(w http.ResponseWriter, r *http.Request, token string, info core.LoginInfo, h adminHandler) (any, error) {
	actor, key, err := a.d.Core.ReadKeyActor(r.Context(), token, info.IP)
	if err != nil {
		return nil, err
	}
	if !a.keys.Allow(strconv.FormatInt(key.ID, 10)) {
		return nil, core.ErrTooManyTries
	}
	r = r.WithContext(core.WithIP(r.Context(), info.IP))
	return h(w, r, adminCtx{Actor: actor, ReadKey: true})
}
