package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (a *App) meRoutes() {
	a.handleOpen("GET /api/app/me", a.me)
	a.srv.Handle("GET /api/app/texts", a.texts)
	a.srv.Handle("GET /api/app/palette", a.palette)
	a.handleOpen("POST /api/app/legal/accept", a.acceptLegal)
}

const gib = 1 << 30

// me это главная: абонент, подписка, баланс, доступен ли пробный, кассы. Работает и во время техработ:
// страница по признаку Maintenance показывает текст о работах.
func (a *App) me(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	ctx := r.Context()
	out := MeResponse{Lang: au.User.Lang, Username: au.User.Username, Balance: au.User.Balance,
		Email: au.User.Email, HasTelegram: au.User.TgID != 0, EmailOn: a.Core.EmailOn(),
		NotifyMail: au.User.NotifyMail, MailOff: au.User.MailOff, TelegramName: au.User.Username,
		Gateways: []GatewayView{}, BotLink: a.botLink(), TopupPresets: append([]int64{}, a.Core.TopupPresets()...),
		Features: a.Core.Features(), Palette: paletteView(a.Core.Palette()),
		Fullscreen: a.Config.Bool("app.fullscreen"), AppName: a.Core.AppName(au.User.Lang),
		Style: a.Config.String("app.style")}
	if d, ok := a.Core.ActiveDesign(); ok {
		out.Design = &DesignView{Source: d.Source, URL: d.URL}
	}
	if until := a.Core.TgUnlinkUntil(ctx, au.User); !until.IsZero() {
		out.UnlinkUntil = &until
	}
	out.Maintenance = errors.Is(a.Core.Serving(ctx, au.User.ID), core.ErrMaintenance)
	support, err := a.Core.SupportLink(ctx)
	if err != nil {
		return nil, err
	}
	out.SupportURL = support
	out.Links = []LinkView{}
	for _, l := range a.Core.AppLinks() {
		out.Links = append(out.Links, LinkView{Text: l.Text, URL: l.URL})
	}
	for _, g := range a.Core.GatewaysFor(au.User) {
		out.Gateways = append(out.Gateways, GatewayView{Name: g.Name, Title: g.Title})
	}
	sub, err := a.Core.Sub(ctx, au.User.ID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return nil, err
	}
	hasSub := err == nil
	if out.Addons, err = a.addonsView(r, au.User.ID); err != nil {
		return nil, err
	}
	out.TrialAvailable = a.Core.TrialOpen(au.User, hasSub)
	out.PaidTrial = paidTrialView(a.Core, au.User)
	if out.Recurring, err = a.recurringView(r, au.User.ID); err != nil {
		return nil, err
	}
	if t, on := a.Core.LegalTerms(); on {
		out.Legal = &LegalView{OfferURL: t.OfferURL, PrivacyURL: t.PrivacyURL, Version: t.Version, Accepted: !a.Core.LegalNeeded(au.User)}
	}
	if hasSub {
		if out.Sub, err = a.subView(r, sub); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// acceptLegal записывает согласие с офертой и политикой текущей версии.
func (a *App) acceptLegal(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in LegalAcceptRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.Core.AcceptLegal(r.Context(), au.User.ID, in.Version); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

func (a *App) botLink() string {
	if name := a.BotName(); name != "" {
		return "https://t.me/" + name
	}
	return ""
}

// subView собирает подписку для показа: состояние, дни, лимиты и ждущая смена тарифа.
func (a *App) subView(r *http.Request, s core.Subscription) (*SubView, error) {
	now := a.now()
	v := &SubView{Trial: s.Trial, Imported: s.Imported, ExpiresAt: s.ExpiresAt, AutoRenew: s.AutoRenew,
		ExtraTrafficBytes: s.ExtraTrafficBytes, ExtraDevices: s.ExtraDevices}
	switch {
	case s.InGrace(now):
		v.State, v.GraceUntil = "grace", &s.GraceUntil
	case s.Status != core.SubActive || !s.ExpiresAt.After(now):
		v.State = "expired"
	case s.Trial:
		v.State = "trial"
	default:
		v.State = "active"
	}
	if v.State != "expired" {
		v.DaysLeft = int((s.EndsAt().Sub(now) + 24*time.Hour - 1) / (24 * time.Hour))
		v.Ending = a.Core.EndingSoon(s)
	}
	switch {
	case s.Imported:
		v.TrafficBytes, v.Devices = core.Limits(s, core.Tariff{})
	case s.Trial:
		v.TrafficBytes, v.Devices = a.Core.TrialShown()
	default:
		t, err := a.Core.Tariff(r.Context(), s.TariffID)
		if err != nil {
			return nil, err
		}
		v.TariffID, v.Tariff = t.ID, t.Name
		v.TrafficBytes, v.Devices = core.Limits(s, t)
	}
	if v.State == "grace" { // в мягком доступе трафик свой, устройства как были
		v.TrafficBytes = max(a.Config.Int("grace.traffic_gb"), 1) * gib
	}
	if s.NextTariffID != 0 {
		if t, err := a.Core.Tariff(r.Context(), s.NextTariffID); err == nil {
			v.Next = &NextPlanView{TariffID: t.ID, Tariff: t.Name, Days: s.NextDays, StartsAt: s.ExpiresAt, Gift: s.NextGift}
		}
	}
	n, err := a.Core.RenewOf(r.Context(), s)
	if err != nil {
		return nil, err
	}
	v.RenewAmount, v.RenewAutopay = n.Amount, n.Autopay
	if !n.At.IsZero() {
		v.RenewAt = &n.At
	}
	return v, nil
}

// texts отдаёт тексты кабинета и ошибок на языке абонента. Работает и без сессии: страница входа тоже
// показывает тексты. Тогда язык берётся из параметра lang, потом из Accept-Language.
func (a *App) texts(w http.ResponseWriter, r *http.Request) (any, error) {
	lang := ""
	if au, err := a.authenticate(w, r); err == nil {
		lang = au.User.Lang
	}
	if lang == "" {
		lang = a.guessLang(r)
	}
	return TextsResponse{Lang: lang, Texts: a.Texts(lang, "app.", "err.")}, nil
}

// pageLang это язык ошибки, у которой абонент ещё не известен (вход, закрытая сессия, слишком частые запросы): как
// у текстов страницы. Адресов админки не касается, она на языке по умолчанию.
func (a *App) pageLang(r *http.Request) string {
	if !strings.HasPrefix(r.URL.Path, "/api/app/") {
		return ""
	}
	return a.guessLang(r)
}

// guessLang выбирает язык для страницы без сессии: параметр lang, если это ru или en, иначе по Accept-Language.
func (a *App) guessLang(r *http.Request) string {
	if q := r.URL.Query().Get("lang"); q == "ru" || q == "en" {
		return q
	}
	h, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	return a.Core.Lang(h)
}
