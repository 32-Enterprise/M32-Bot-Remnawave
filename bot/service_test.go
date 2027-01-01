package bot

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/tg"
)

// raw шлёт боту сообщение в личке в том виде, в каком его присылает Telegram: JSON с полями fields.
func (e *env) raw(t *testing.T, fields string) {
	t.Helper()
	var m tg.Message
	msg := `{"message_id":` + itoa(e.next()) + `,"from":{"id":1001,"first_name":"Иван","username":"ivan","language_code":"ru"},` +
		`"chat":{"id":1001,"type":"private"},` + fields + `}`
	if err := json.Unmarshal([]byte(msg), &m); err != nil {
		t.Fatal(err)
	}
	if err := e.b.handle(context.Background(), tg.Update{UpdateID: e.upd, Message: &m}); err != nil {
		t.Fatal(err)
	}
}

// stickerMsg это стикер без текста в том виде, в каком его присылает Telegram.
const stickerMsg = `"sticker":{"file_id":"s1","file_unique_id":"u3","type":"regular","width":1,"height":1,"is_animated":false,"is_video":false}`

// serviceMessages это служебные сообщения в личке: без текста и без вложения.
var serviceMessages = map[string]string{
	"закрепление":         `"pinned_message":{"message_id":3,"chat":{"id":1001,"type":"private"},"text":"ссылка"}`,
	"таймер автоудаления": `"message_auto_delete_timer_changed":{"message_auto_delete_time":86400}`,
	"обои":                `"chat_background_set":{"type":{"type":"fill","fill":{"type":"solid","color":0}}}`,
	"разрешение писать":   `"write_access_allowed":{"from_request":true}`,
}

// Служебное сообщение в личке не вопрос в поддержку: в группу ничего не уходит, абонент ответа не получает.
func TestServiceMessageNotSupport(t *testing.T) {
	for name, fields := range serviceMessages {
		t.Run(name, func(t *testing.T) {
			e, _ := supportEnv(t)
			e.raw(t, fields)
			if c := e.api.take(); len(c) != 0 {
				t.Fatalf("служебное сообщение дало вызовы: %s", render(c))
			}
		})
	}
}

// Без группы служебное сообщение тоже без ответа: ни контакта поддержки, ни «сообщение не отправлено».
func TestServiceMessageWithoutGroup(t *testing.T) {
	e := newEnv(t)
	e.set(t, "support.contact", "@help")
	e.start(t)
	e.raw(t, serviceMessages["закрепление"])
	if c := e.api.take(); len(c) != 0 {
		t.Fatalf("служебное сообщение дало ответ: %s", render(c))
	}
}

// Бот ждёт ввод: служебное сообщение его не съедает и не просит «ответ текстом», следующий текст принимается.
func TestServiceMessageKeepsWait(t *testing.T) {
	e := payEnv(t)
	e.press(t, userTg, 5, "tpown")
	e.api.take()
	e.raw(t, serviceMessages["таймер автоудаления"])
	if c := e.api.take(); len(c) != 0 {
		t.Fatalf("служебное сообщение при ожидании ввода: %s", render(c))
	}
	e.text(t, userTg, "350")
	if got := render(e.api.take()); !strings.Contains(got, "Как оплатить <b>350 ₽</b>") {
		t.Fatalf("ввод после служебного сообщения: %s", got)
	}
}

// Голосовое, видео, стикер и кружок без текста идут в поддержку.
func TestAttachmentWithoutTextToSupport(t *testing.T) {
	for name, fields := range map[string]string{
		"голосовое": `"voice":{"file_id":"v1","file_unique_id":"u1","duration":3}`,
		"видео":     `"video":{"file_id":"v2","file_unique_id":"u2","width":1,"height":1,"duration":3}`,
		"стикер":    stickerMsg,
		"кружок":    `"video_note":{"file_id":"n1","file_unique_id":"u4","length":1,"duration":3}`,
	} {
		t.Run(name, func(t *testing.T) {
			e, _ := supportEnv(t)
			e.raw(t, fields)
			if got := render(e.api.take()); !strings.Contains(got, "== copy chat=-100500") || !strings.Contains(got, "Передали в поддержку") {
				t.Fatalf("вложение не ушло в поддержку: %s", got)
			}
		})
	}
}
