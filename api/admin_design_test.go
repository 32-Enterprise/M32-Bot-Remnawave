package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// fakeDesigner это бот для превью: собирает экран из черновика и записывает «Прислать мне».
type fakeDesigner struct {
	sent  []string
	draft map[string]string
}

func (f *fakeDesigner) DesignInfo() DesignInfo {
	return DesignInfo{Previews: []string{"menu", "sub"}, Looks: `{"btn.buy":{"icon":"5"}}`, Menu: `[["sub","buy"]]`, Legacy: true,
		Buttons:     []AdminDesignButton{{Key: "btn.buy", Text: "🛒 Купить"}, {Key: "btn.back", Text: "← Назад", NoHide: true}},
		Items:       []AdminDesignItem{{ID: "buy", Text: "🛒 Купить"}, {ID: "sub", Text: "📱 Моя подписка"}},
		Limits:      AdminDesignLimits{MenuRows: 12, MenuInRow: 3, Custom: 10, CustomText: 40, PageTitle: 64, PageBody: 3000, CustomURL: 512},
		DefaultMenu: [][]string{{"sub"}, {"buy"}}}
}

func (f *fakeDesigner) Preview(_ context.Context, adminTg int64, screen string, draft map[string]string) (AdminDesignPreview, error) {
	if screen == "nope" {
		return AdminDesignPreview{}, core.ErrInvalid
	}
	f.draft = draft
	return AdminDesignPreview{Blocks: []any{map[string]string{"type": "heading", "text": screen}},
		Rows: [][]AdminPreviewButton{{{Text: "Купить", Style: draft["style"], Action: "buy"}}}}, nil
}

func (f *fakeDesigner) SendPreview(_ context.Context, adminTg int64, screen string, _ map[string]string) error {
	f.sent = append(f.sent, screen)
	return nil
}

// fakeUploader отдаёт file_id без Telegram.
type fakeUploader struct{}

func (fakeUploader) UploadPhoto(context.Context, []byte, string) (string, error) {
	return "file-1", nil
}

func designJPEG(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 640, 320)), nil); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestAdminDesign(t *testing.T) {
	d := &fakeDesigner{}
	e := newAdminEnvWith(t, d, fakeUploader{})
	var got AdminDesign
	first := e.get(e.owner, "/api/admin/design")
	golden(t, "admin_design", first.Body.Bytes())
	decode(t, first, &got)
	if len(got.Screens) == 0 || got.Screens[0].Key != "default" || got.Screens[0].Photo != nil || got.Looks == "" ||
		len(got.Features) == 0 || got.Features[0].Key == "" || len(got.Buttons) != 2 || !got.Legacy || got.Menu == "" ||
		got.Limits.MenuRows != 12 || got.Limits.PageBody != 3000 || len(got.Items) != 2 {
		t.Fatalf("раздел: %+v", got)
	}
	pic := designJPEG(t)
	rec := e.post(e.owner, "/api/admin/design/photo", `{"screen":"sub","data_base64":"`+pic+`"}`)
	if rec.Code != 200 {
		t.Fatalf("загрузка: %d %s", rec.Code, rec.Body)
	}
	decode(t, rec, &got)
	var sub *AdminScreenPhoto
	for _, s := range got.Screens {
		if s.Key == "sub" {
			sub = s.Photo
		}
	}
	if sub == nil || sub.Mime != "image/jpeg" || sub.Size == 0 {
		t.Fatalf("фото подписки: %+v", got.Screens)
	}
	var file AdminScreenPhotoFile
	decode(t, e.get(e.owner, "/api/admin/design/photo/sub"), &file)
	if file.Mime != "image/jpeg" || file.Data != pic {
		t.Fatalf("файл фото: %s %d", file.Mime, len(file.Data))
	}
	for name, c := range map[string]struct {
		body string
		code int
	}{
		"ZIP под видом картинки": {`{"screen":"sub","data_base64":"` + base64.StdEncoding.EncodeToString([]byte("PK\x03\x04zip")) + `"}`, 400},
		"битый base64":           {`{"screen":"sub","data_base64":"@@@"}`, 400},
		"нет такого экрана":      {`{"screen":"nope","data_base64":"` + pic + `"}`, 400},
		"огромное тело":          {`{"screen":"sub","data_base64":"` + strings.Repeat("A", 8<<20) + `"}`, 413},
	} {
		if rec := e.post(e.owner, "/api/admin/design/photo", c.body); rec.Code != c.code {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if rec := e.post(e.owner, "/api/admin/design/photo/reset", `{"screen":"sub"}`); rec.Code != 200 {
		t.Fatalf("удаление: %d %s", rec.Code, rec.Body)
	}
	if rec := e.get(e.owner, "/api/admin/design/photo/sub"); rec.Code != 404 {
		t.Fatalf("удалённое фото: %d", rec.Code)
	}
}

func TestAdminDesignPreview(t *testing.T) {
	d := &fakeDesigner{}
	e := newAdminEnvWith(t, d, fakeUploader{})
	var p AdminDesignPreview
	rec := e.post(e.owner, "/api/admin/design/preview", `{"screen":"menu","draft":{"buttons":"{}","features":{"promo":false}}}`)
	golden(t, "admin_design_preview", rec.Body.Bytes())
	decode(t, rec, &p)
	if len(p.Rows) != 1 || d.draft["feature.promo"] != "false" || p.Problems == nil || len(p.Problems) != 0 {
		t.Fatalf("превью: %+v %v", p, d.draft)
	}
	// Проблемы черновика проверяет сервер теми же проверками, что и при сохранении: раздел Mini App не выключить,
	// пока бот в режиме Mini App. Экран всё равно собирается.
	if err := e.cfg.Set("bot.mode", "app"); err != nil {
		t.Fatal(err)
	}
	rec = e.post(e.owner, "/api/admin/design/preview", `{"screen":"menu","draft":{"features":{"app":false,"promo":false}}}`)
	golden(t, "admin_design_preview_problems", rec.Body.Bytes())
	decode(t, rec, &p)
	if len(p.Rows) != 1 || len(p.Problems) != 1 || p.Problems[0].Key != "feature.app" || p.Problems[0].Code != core.ErrAppModeOn.Code ||
		p.Problems[0].Text == "" {
		t.Fatalf("проблемы черновика: %+v", p.Problems)
	}
	if e.cfg.Bool("feature.promo") != true {
		t.Fatal("превью записало настройку")
	}
	// Черновик принимает только оформление и разделы: прочие настройки через превью не подсунуть.
	if rec := e.post(e.owner, "/api/admin/design/preview", `{"screen":"menu","draft":{"features":{"token":true}}}`); rec.Code != 400 {
		t.Fatalf("чужой ключ в черновике: %d %s", rec.Code, rec.Body)
	}
	if rec := e.post(e.owner, "/api/admin/design/preview", `{"screen":"nope","draft":{}}`); rec.Code != 400 {
		t.Fatalf("чужой экран: %d", rec.Code)
	}
	// «Прислать мне» не чаще раза в 5 секунд на админа.
	if rec := e.post(e.owner, "/api/admin/design/send", `{"screen":"menu","draft":{}}`); rec.Code != 200 {
		t.Fatalf("прислать: %d %s", rec.Code, rec.Body)
	}
	if rec := e.post(e.owner, "/api/admin/design/send", `{"screen":"menu","draft":{}}`); rec.Code != 429 || len(d.sent) != 1 {
		t.Fatalf("второй раз сразу: %d, отправок %d", rec.Code, len(d.sent))
	}
	e.clock.Add(6e9)
	if rec := e.post(e.owner, "/api/admin/design/send", `{"screen":"menu","draft":{}}`); rec.Code != 200 || len(d.sent) != 2 {
		t.Fatalf("через 6 секунд: %d, отправок %d", rec.Code, len(d.sent))
	}
}
