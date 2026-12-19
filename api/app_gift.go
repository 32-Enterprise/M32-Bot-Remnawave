package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

func (a *App) giftRoutes() {
	a.handle("GET /api/app/gift/tariffs", a.giftTariffs)
	a.handle("POST /api/app/gift/buy", a.giftBuy)
	a.handle("GET /api/app/gifts", a.giftList)
	a.handle("POST /api/app/gift/claim", a.giftClaim)
	a.handle("POST /api/app/gift/show", a.giftShow)
	a.handle("POST /api/app/gift/cancel", a.giftCancel)
}

// giftTariffs отдаёт тарифы для подарка: только те, что продаются.
func (a *App) giftTariffs(_ http.ResponseWriter, r *http.Request, _ Auth) (any, error) {
	list, err := a.Core.Tariffs(r.Context())
	if err != nil {
		return nil, err
	}
	return tariffsView(list), nil
}

// giftBuy покупает подарок с баланса по цене, которую видел абонент (price): другая цена сейчас даёт E3016 без списания.
// Ключ повтора обязателен, как у покупки. Не хватает денег: отказ с недостачей, страница ведёт на пополнение
// на разницу. Код и ссылка показываются один раз: в базе остаётся только хэш.
func (a *App) giftBuy(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in BuyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.TariffID <= 0 || in.Days <= 0 || in.Days > 3650 {
		return nil, core.ErrInvalid
	}
	o, err := a.Core.BuyGift(r.Context(), au.User.ID, in.TariffID, in.Days, in.Price, in.Key)
	if err != nil {
		return nil, err
	}
	if o.Short != nil {
		return nil, &core.NeedMoney{Price: o.Short.Price, Balance: o.Short.Balance, Missing: o.Short.Missing}
	}
	out := GiftBuyResponse{Replayed: o.Replayed, Code: o.Code, ExpiresAt: o.Gift.ExpiresAt}
	if b := a.botLink(); b != "" && o.Code != "" {
		out.Link = b + "?start=g_" + o.Code
	}
	return out, nil
}

// giftList отдаёт подарки абонента: что, на сколько, за сколько и в каком состоянии. Кодов здесь нет.
func (a *App) giftList(_ http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	list, err := a.Core.MyGifts(r.Context(), au.User.ID)
	if err != nil {
		return nil, err
	}
	now := a.now()
	names := map[int64]string{}
	out := GiftsResponse{Gifts: []GiftView{}}
	for _, g := range list {
		name, ok := names[g.TariffID]
		if !ok {
			t, err := a.Core.Tariff(r.Context(), g.TariffID)
			if err == nil {
				name = t.Name
			}
			names[g.TariffID] = name
		}
		out.Gifts = append(out.Gifts, GiftView{ID: g.ID, Tariff: name, Days: g.Days, Price: g.Price, Status: g.Status(now),
			CreatedAt: g.CreatedAt, ExpiresAt: g.ExpiresAt})
	}
	return out, nil
}

// giftClaim получает подарок. В поле можно вставить и сам код, и ссылку из сообщения. Адрес запроса идёт в предел
// попыток: перебор кодов упирается в него.
func (a *App) giftClaim(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in GiftClaimRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if len(in.Code) > 200 {
		return nil, core.ErrGiftNotFound
	}
	ctx := core.WithIP(r.Context(), guard.Key(r.RemoteAddr)) // IPv6 свёрнут до сети /64, как в пределе запросов
	got, err := a.Core.ClaimGift(ctx, au.User.ID, core.GiftCodeFrom(in.Code))
	if err != nil {
		return nil, err
	}
	sub, err := a.subView(r, got.Sub)
	if err != nil {
		return nil, err
	}
	return GiftClaimResponse{Sub: *sub, Queued: got.Queued, Tariff: got.TariffName, Days: got.Gift.Days}, nil
}

// giftShow показывает ссылку подарка, который ещё ждёт получателя, заново.
func (a *App) giftShow(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in GiftIDRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	code, g, err := a.Core.GiftCode(r.Context(), au.User.ID, in.ID)
	if err != nil {
		return nil, err
	}
	out := GiftBuyResponse{Code: code, ExpiresAt: g.ExpiresAt}
	if b := a.botLink(); b != "" {
		out.Link = b + "?start=g_" + code
	}
	return out, nil
}

// giftCancel возвращает деньги за подарок, который ещё не забрали: ссылка перестаёт работать.
func (a *App) giftCancel(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in GiftIDRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	g, err := a.Core.CancelGift(r.Context(), au.User.ID, in.ID)
	if err != nil {
		return nil, err
	}
	return GiftCancelResponse{Refunded: g.Price}, nil
}
