package tg

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Rich-сообщение уходит JSON-ом ровно по Bot API: тип каждого блока и куска текста, обязательные align и valign
// у ячеек, цвет кнопки. Ошибка в имени поля Telegram не простит, а заметили бы её только в живом боте.
func TestRichRequests(t *testing.T) {
	ctx := context.Background()
	kb := &InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{{{Text: "Купить", CallbackData: "buy", Style: "success"}}}}
	msg := InputRichMessage{Blocks: []RichBlock{
		NewPhoto("AgAD"),
		NewHeading("Подписка", 2),
		Paragraph([]RichText{"Тариф ", Bold("VLESS"), " ", NewLink("сайт", "https://k"), NewCustomEmoji("5368", "🔥")}),
		NewTable([][]TableCell{{Cell("До"), Cell(NewDateTime("10.01", 1767999600, "d"))}}),
		NewDetails("Как подключить", Paragraph(Code("vless://"))),
		NewQuote(Paragraph(Italic("цитата"))),
		NewDivider(),
		Footer(Strike(Underline(Spoiler("мелко")))),
	}}
	const blocks = `{"blocks":[` +
		`{"type":"photo","photo":{"type":"photo","media":"AgAD"}},` +
		`{"type":"heading","text":"Подписка","size":2},` +
		`{"type":"paragraph","text":["Тариф ",{"type":"bold","text":"VLESS"}," ",{"type":"url","text":"сайт","url":"https://k"},{"type":"custom_emoji","custom_emoji_id":"5368","alternative_text":"🔥"}]},` +
		`{"type":"table","cells":[[{"text":"До","align":"left","valign":"middle"},{"text":{"type":"date_time","text":"10.01","unix_time":1767999600,"date_time_format":"d"},"align":"left","valign":"middle"}]]},` +
		`{"type":"details","summary":"Как подключить","blocks":[{"type":"paragraph","text":{"type":"code","text":"vless://"}}]},` +
		`{"type":"blockquote","blocks":[{"type":"paragraph","text":{"type":"italic","text":"цитата"}}]},` +
		`{"type":"divider"},` +
		`{"type":"footer","text":{"type":"strikethrough","text":{"type":"underline","text":{"type":"spoiler","text":"мелко"}}}}]}`
	const markup = `{"inline_keyboard":[[{"text":"Купить","callback_data":"buy","style":"success"}]]}`
	cases := []struct {
		name, method, response, wantBody string
		call                             func(c *Client) error
	}{
		{"sendRichMessage", "sendRichMessage", `{"ok":true,"result":{"message_id":7,"chat":{"id":1}}}`,
			`{"chat_id":1,"rich_message":` + blocks + `,"reply_markup":` + markup + `}`,
			func(c *Client) error {
				m, err := c.SendRichMessage(ctx, RichParams{ChatID: 1, Rich: msg, Markup: kb})
				if err == nil && m.MessageID != 7 {
					t.Fatalf("id %d", m.MessageID)
				}
				return err
			}},
		{"editMessageText rich", "editMessageText", `{"ok":true,"result":true}`,
			`{"chat_id":1,"message_id":2,"rich_message":` + blocks + `,"reply_markup":` + markup + `}`,
			func(c *Client) error {
				return c.EditMessageText(ctx, EditParams{ChatID: 1, MessageID: 2, Rich: &msg, Markup: kb, ParseMode: "HTML", Text: "не уходит"})
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var path, body string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				path, body = r.URL.Path, string(b)
				_, _ = w.Write([]byte(tc.response))
			}))
			defer srv.Close()
			if err := tc.call(newTestClient(srv)); err != nil {
				t.Fatal(err)
			}
			if want := "/" + tc.method; len(path) < len(want) || path[len(path)-len(want):] != want {
				t.Fatalf("путь %s", path)
			}
			if !sameJSON(t, body, tc.wantBody) {
				t.Fatalf("тело\n got %s\nwant %s", body, tc.wantBody)
			}
		})
	}
}
