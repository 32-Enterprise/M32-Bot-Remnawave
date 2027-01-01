package bot

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// devicesPerPage это сколько устройств на одном экране: у каждого две кнопки, а в сообщении Telegram их не больше ста.
const devicesPerPage = 20

// showDevices показывает первый экран устройств.
func (b *Bot) showDevices(ctx context.Context, r *req) error { return b.showDevicesPage(ctx, r, 1, "") }

// showDevicesPage показывает устройства из панели: имя, платформа, приложение и когда подключалось.
// У каждого кнопки «переименовать» и «отвязать»; больше двадцати листаются. Если задан hwid, показывается
// страница, на которой это устройство.
func (b *Bot) showDevicesPage(ctx context.Context, r *req, page int, hwid string) error {
	list, err := b.core.Devices(ctx, r.user.ID)
	if err != nil {
		return err
	}
	pages := max((len(list)+devicesPerPage-1)/devicesPerPage, 1)
	if i := slices.IndexFunc(list, func(d core.PanelDevice) bool { return hwid != "" && d.HWID == hwid }); i >= 0 {
		page = i/devicesPerPage + 1
	}
	page = min(max(page, 1), pages)
	first := (page - 1) * devicesPerPage
	limit := b.t(r, "sub.unlimited", nil)
	if sub, hasSub, err := b.sub(ctx, r); err == nil && hasSub {
		var t core.Tariff
		if !sub.Trial && !sub.Imported {
			t, err = b.core.Tariff(ctx, sub.TariffID)
		}
		_, dv := core.Limits(sub, t)
		if sub.Trial {
			_, dv = b.core.TrialShown() // у пробного лимит из настроек, как на экране подписки
		}
		if err == nil {
			limit = b.count(r, dv)
		}
	}
	s := Screen{Photo: "devices"}
	var lines []string
	var dels, rens []Button
	for i := first; i < min(first+devicesPerPage, len(list)); i++ {
		dv := list[i]
		n := strconv.Itoa(i + 1)
		lines = append(lines, strings.TrimSpace(b.t(r, "devices.item", map[string]string{"n": n, "name": deviceTitle(dv), "details": b.deviceDetails(r, dv)})))
		dels = append(dels, Button{Key: "btn.dev_del", Text: b.t(r, "btn.dev_del", map[string]string{"n": n}), Data: data("devdel", i+1, len(list))})
		rens = append(rens, Button{Key: "btn.dev_rename", Text: b.t(r, "btn.dev_rename", map[string]string{"n": n}), Data: data("devren", i+1, len(list))})
	}
	s.Rows = slices.AppendSeq(s.Rows, slices.Chunk(rens, 4))
	s.Rows = slices.AppendSeq(s.Rows, slices.Chunk(dels, 4))
	text := b.t(r, "devices.empty", nil)
	if len(lines) > 0 {
		text = strings.Join(lines, "\n")
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.dev_reset", "devrst")})
	}
	s.Text = b.t(r, "devices.list", map[string]string{"count": strconv.Itoa(len(list)), "limit": limit, "list": text})
	var nav []Button
	if page > 1 {
		nav = append(nav, Button{Key: "btn.dev_prev", Text: b.t(r, "btn.dev_prev", nil), Data: data("dev", page-1)})
	}
	if page < pages {
		nav = append(nav, Button{Key: "btn.dev_next", Text: b.t(r, "btn.dev_next", nil), Data: data("dev", page+1)})
	}
	if len(nav) > 0 {
		s.Rows = append(s.Rows, nav)
	}
	s.Rows = append(s.Rows, b.up(r, "devices"))
	return b.show(ctx, r, s)
}

// deviceTitle это заголовок устройства: своё имя, иначе модель, иначе платформа.
func deviceTitle(d core.PanelDevice) string {
	for _, v := range []string{d.Name, d.Model, d.Platform} {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return d.HWID
}

// deviceDetails это строка «платформа, приложение, когда подключалось»: что известно, то и пишем.
// Платформа не повторяется, если она уже стоит в заголовке.
func (b *Bot) deviceDetails(r *req, d core.PanelDevice) string {
	var parts []string
	if d.Platform != "" && d.Platform != deviceTitle(d) {
		parts = append(parts, d.Platform)
	}
	if d.App != "" {
		parts = append(parts, d.App)
	}
	if days, ok := core.DaysAgo(b.now(), d.UpdatedAt); ok {
		switch days {
		case 0:
			parts = append(parts, b.t(r, "devices.seen_today", nil))
		case 1:
			parts = append(parts, b.t(r, "devices.seen_yesterday", nil))
		default:
			parts = append(parts, b.t(r, "devices.seen_days", map[string]string{"n": strconv.Itoa(days)}))
		}
	}
	return strings.Join(parts, ", ")
}

// deviceAt находит устройство по номеру из кнопки. Список перечитывается: если он изменился с показа,
// бот не угадывает, а показывает свежий список (ok=false).
func (b *Bot) deviceAt(ctx context.Context, r *req, d Data) (dev core.PanelDevice, ok bool, err error) {
	n, total, valid := d.pair()
	if !valid {
		return dev, false, core.ErrInvalid
	}
	list, err := b.core.Devices(ctx, r.user.ID)
	if err != nil {
		return dev, false, err
	}
	if int64(len(list)) != total || n > total {
		_ = b.answer(ctx, r, b.t(r, "devices.changed", nil))
		return dev, false, b.showDevices(ctx, r)
	}
	return list[n-1], true, nil
}

// onDeviceDelete отвязывает устройство по номеру.
func (b *Bot) onDeviceDelete(ctx context.Context, r *req, d Data) error {
	dev, ok, err := b.deviceAt(ctx, r, d)
	if !ok {
		return err
	}
	if err := b.core.DeleteDevice(ctx, r.user.ID, dev.HWID); err != nil {
		return err
	}
	n, _ := d.Int(0)
	return b.showDevicesPage(ctx, r, int(n-1)/devicesPerPage+1, "")
}

// onDeviceReset отвязывает все устройства, но сначала спрашивает: на каждом подписку придётся добавить заново.
func (b *Bot) onDeviceReset(ctx context.Context, r *req, d Data) error {
	if len(d.Args) != 1 || d.Args[0] != "ok" {
		return b.show(ctx, r, Screen{Text: b.t(r, "devices.reset_ask", nil),
			Rows: [][]Button{{b.btn(r, "btn.dev_reset", data("devrst", "ok")).as(styleDanger), b.btn(r, "btn.cancel", "dev")}}})
	}
	if err := b.core.ResetDevices(ctx, r.user.ID); err != nil {
		return err
	}
	return b.showDevices(ctx, r)
}

// onDeviceRenameAsk просит новое имя устройства и ждёт текст.
func (b *Bot) onDeviceRenameAsk(ctx context.Context, r *req, d Data) error {
	dev, ok, err := b.deviceAt(ctx, r, d)
	if !ok {
		return err
	}
	n, _ := d.Int(0)
	b.expectArg(r, waitDevName, dev.HWID)
	return b.show(ctx, r, Screen{Text: b.t(r, "devices.rename_ask", map[string]string{"name": deviceTitle(dev)}),
		Rows: [][]Button{{b.btn(r, "btn.cancel", data("dev", int(n-1)/devicesPerPage+1))}}})
}

// onDeviceNameInput принимает имя устройства. «-» снимает своё имя.
func (b *Bot) onDeviceNameInput(ctx context.Context, r *req, w wait, text string) error {
	name := strings.TrimSpace(text)
	if name == "-" {
		name = ""
	}
	if err := b.core.RenameDevice(ctx, r.user.ID, w.arg, name); err != nil {
		return err
	}
	return b.showDevicesPage(ctx, r, 1, w.arg)
}
