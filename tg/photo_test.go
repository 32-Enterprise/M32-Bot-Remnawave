package tg

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Фото уходит файлом в multipart с типом части, ответ разбирается в размеры, удаление шлёт чат и номер.
func TestSendPhotoAndDelete(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.URL.Path)
		switch r.URL.Path {
		case "/bot" + testToken + "/sendPhoto":
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Fatal(err)
			}
			f, h, err := r.FormFile("photo")
			if err != nil {
				t.Fatal(err)
			}
			data, _ := io.ReadAll(f)
			if r.FormValue("chat_id") != "42" || string(data) != "JPEGDATA" || h.Filename != "menu.jpg" || h.Header.Get("Content-Type") != "image/jpeg" {
				t.Errorf("форма: chat=%q файл=%q имя=%q тип=%q", r.FormValue("chat_id"), data, h.Filename, h.Header.Get("Content-Type"))
			}
			_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":7,"chat":{"id":42},"photo":[{"file_id":"small","width":90,"height":45},{"file_id":"big","width":800,"height":400}]}}`))
		case "/bot" + testToken + "/deleteMessage":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"chat_id":42,"message_id":7}` {
				t.Errorf("удаление: %s", body)
			}
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
		}
	}))
	defer srv.Close()
	c := newTestClient(srv)
	m, err := c.SendPhoto(context.Background(), 42, []byte("JPEGDATA"), "menu.jpg", "image/jpeg")
	if err != nil || m.MessageID != 7 {
		t.Fatalf("m=%+v err=%v", m, err)
	}
	if ps := m.Photos(); len(ps) != 2 || ps[1].FileID != "big" || ps[1].Width != 800 {
		t.Fatalf("размеры: %+v", ps)
	}
	if err := c.DeleteMessage(context.Background(), 42, 7); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("вызовы: %v", calls)
	}
	if (Message{Photo: []byte(`"битое"`)}).Photos() != nil {
		t.Fatal("битое поле фото должно дать пусто")
	}
}
