package main

import (
	"context"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/bot"
)

// designer это бот для раздела «Оформление» в типах API: api не зависит от пакета бота.
type designer struct{ b *bot.Bot }

func (d designer) DesignInfo() api.DesignInfo {
	info := api.DesignInfo{Previews: bot.PreviewScreens(), Looks: d.b.DesignLooks()}
	info.Menu, info.Custom, info.Legacy = d.b.DesignSaved()
	info.DefaultMenu = d.b.DesignDefaultMenu()
	l := d.b.DesignLimits()
	info.Limits = api.AdminDesignLimits{MenuRows: l.MenuRows, MenuInRow: l.MenuInRow, Custom: l.Custom, CustomText: l.CustomText,
		PageTitle: l.PageTitle, PageBody: l.PageBody, CustomURL: l.CustomURL}
	for _, x := range d.b.DesignButtons() {
		info.Buttons = append(info.Buttons, api.AdminDesignButton{Key: x.Key, Text: x.Text, NoHide: x.NoHide, NoIcon: x.NoIcon})
	}
	for _, x := range d.b.DesignItems() {
		info.Items = append(info.Items, api.AdminDesignItem{ID: x.ID, Text: x.Text})
	}
	return info
}

func (d designer) Preview(ctx context.Context, adminTg int64, screen string, draft map[string]string) (api.AdminDesignPreview, error) {
	p, err := d.b.Preview(ctx, adminTg, screen, draft)
	if err != nil {
		return api.AdminDesignPreview{}, err
	}
	out := api.AdminDesignPreview{Photo: p.Photo, Blocks: make([]any, 0, len(p.Blocks))}
	for _, bl := range p.Blocks {
		out.Blocks = append(out.Blocks, bl)
	}
	for _, row := range p.Rows {
		var r []api.AdminPreviewButton
		for _, x := range row {
			r = append(r, api.AdminPreviewButton{Text: x.Text, Style: x.Style, Icon: x.Icon, Action: x.Action, URL: x.URL})
		}
		out.Rows = append(out.Rows, r)
	}
	return out, nil
}

func (d designer) SendPreview(ctx context.Context, adminTg int64, screen string, draft map[string]string) error {
	return d.b.SendPreview(ctx, adminTg, screen, draft)
}
