package core_test

import (
	"context"
	"testing"
)

// Новый абонент по почте говорит на языке страницы, с которой запросил код: на нём же пришло письмо с кодом.
// Страница без языка даёт язык по умолчанию из настроек.
func TestEmailNewAccountLang(t *testing.T) {
	cases := []struct{ page, def, want string }{
		{"en-US", "ru", "en"},
		{"ru", "en", "ru"},
		{"de", "ru", "en"},
		{"", "en", "en"},
	}
	for _, tc := range cases {
		t.Run(tc.page+" при "+tc.def, func(t *testing.T) {
			e := newEmailEnv(t)
			mailOn(t, e)
			if err := e.cfg.Set("lang.default", tc.def); err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			if err := e.c.EmailStart(ctx, "new@example.com", tc.page, web); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			msgs := e.mail.Messages()
			letter := msgs[len(msgs)-1]
			_, u, err := e.c.EmailVerify(ctx, "new@example.com", letter.Vars["code"], tc.page, web)
			if err != nil {
				t.Fatal(err)
			}
			if u.Lang != tc.want || letter.Lang != tc.want {
				t.Fatalf("язык абонента %q, письма %q, ждали %q", u.Lang, letter.Lang, tc.want)
			}
		})
	}
}
