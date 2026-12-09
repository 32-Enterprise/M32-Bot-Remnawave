package mail

import (
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	netmail "net/mail"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
)

var fixed = time.Date(2026, 3, 4, 10, 0, 0, 0, time.UTC)

// builtinTexts отдаёт тексты по умолчанию на языке lang, как texts.Texts без правок админа.
type builtinTexts struct{}

func (builtinTexts) Raw(key, lang string) string {
	for _, d := range texts.Defs() {
		if d.Key == key {
			if lang == "en" {
				return d.En
			}
			return d.Default
		}
	}
	return key
}

func newSender(s *fakeSMTP, security string) *Sender {
	return &Sender{
		Config: func() Config {
			return Config{Enabled: true, Host: s.host(), Port: s.port(), Security: security, User: s.user, Password: s.pass,
				From: "no-reply@vpn.example.com", FromName: "Мой VPN"}
		},
		Texts: builtinTexts{}, App: func(string) string { return "Мой VPN" }, Now: func() time.Time { return fixed },
		TLS: (&tlsCfg{pool: s.pool}).config(),
	}
}

// parsed это разобранное письмо: заголовки и обе версии тела.
type parsed struct {
	h    netmail.Header
	text string
	html string
}

func parse(t *testing.T, raw string) parsed {
	t.Helper()
	m, err := netmail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		t.Fatalf("письмо не разбирается: %v\n%s", err, raw)
	}
	typ, params, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil || typ != "multipart/alternative" {
		t.Fatalf("тип письма %q (%v)", typ, err)
	}
	p := parsed{h: m.Header}
	mr := multipart.NewReader(m.Body, params["boundary"])
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(part) // multipart сам разбирает quoted-printable
		if err != nil {
			t.Fatal(err)
		}
		switch ct, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type")); ct {
		case "text/plain":
			p.text = string(body)
		case "text/html":
			p.html = string(body)
		}
	}
	return p
}

func TestSendStartTLS(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	err := s.Send(context.Background(), core.MailMessage{To: "Ivan@Example.com", Lang: "ru", Key: "mail.code",
		Vars: map[string]string{"code": "123456", "minutes": "10"}})
	if err != nil {
		t.Fatal(err)
	}
	got := srv.messages()
	if len(got) != 1 || got[0].From != "no-reply@vpn.example.com" || got[0].To != "ivan@example.com" {
		t.Fatalf("письмо принято не так: %+v", got)
	}
	p := parse(t, got[0].Data)
	subj, _ := new(mime.WordDecoder).DecodeHeader(p.h.Get("Subject"))
	if subj != "Код входа в Мой VPN" {
		t.Fatalf("тема %q", subj)
	}
	if !strings.Contains(p.text, "Код для входа: 123456") || !strings.Contains(p.html, "123456") {
		t.Fatalf("кода нет в письме:\n%s\n%s", p.text, p.html)
	}
	if p.h.Get("List-Unsubscribe") != "" {
		t.Fatal("у служебного письма есть отписка")
	}
	if p.h.Get("Date") == "" || p.h.Get("Message-ID") == "" || p.h.Get("MIME-Version") != "1.0" {
		t.Fatalf("нет обязательных заголовков: %v", p.h)
	}
	if len(srv.auth) != 1 || srv.auth[0] != "|robot|s3cret-pass" {
		t.Fatalf("вход на сервер: %v", srv.auth)
	}
}

// Имя отправителя: mail.from_name, а пустое заменяет название сервиса на языке письма, чтобы письмо не пришло
// от голого адреса.
func TestFromNameFallsBackToAppName(t *testing.T) {
	for _, tc := range []struct{ fromName, want string }{
		{"Поддержка Севера", "Поддержка Севера"},
		{"", "Север en"},
	} {
		srv := newFakeSMTP(t, false, false)
		s := newSender(srv, SecurityStartTLS)
		cfg := s.Config()
		cfg.FromName = tc.fromName
		s.Config = func() Config { return cfg }
		s.App = func(lang string) string { return "Север " + lang }
		if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "en", Key: "mail.code",
			Vars: map[string]string{"code": "1", "minutes": "10"}}); err != nil {
			t.Fatal(err)
		}
		from, err := netmail.ParseAddress(parse(t, srv.messages()[0].Data).h.Get("From"))
		if err != nil || from.Name != tc.want || from.Address != "no-reply@vpn.example.com" {
			t.Errorf("from_name %q: отправитель %+v (%v), ждали имя %q", tc.fromName, from, err, tc.want)
		}
	}
}

// Название сервиса в письме берётся на языке письма: без своего названия нейтральное слово зависит от языка.
func TestComposeAppNameByLang(t *testing.T) {
	s := &Sender{Texts: builtinTexts{}, App: func(lang string) string { return "Север " + lang }, Now: func() time.Time { return fixed }}
	for _, lang := range []string{"ru", "en"} {
		c := s.compose(core.MailMessage{Lang: lang, Key: "mail.code", Vars: map[string]string{"code": "1", "minutes": "10"}})
		if !strings.Contains(c.subject, "Север "+lang) || !strings.Contains(c.text, "Север "+lang) {
			t.Errorf("%s: название не на языке письма: %q\n%s", lang, c.subject, c.text)
		}
	}
}

func TestSendImplicitTLS(t *testing.T) {
	srv := newFakeSMTP(t, true, false)
	if err := newSender(srv, SecurityTLS).Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "en", Key: "mail.code",
		Vars: map[string]string{"code": "000111", "minutes": "10"}}); err != nil {
		t.Fatal(err)
	}
	p := parse(t, srv.messages()[0].Data)
	if !strings.Contains(p.text, "Your sign-in code: 000111") {
		t.Fatalf("английский текст не тот:\n%s", p.text)
	}
}

// STARTTLS не предложен: письмо и пароль не должны уйти открытым текстом.
func TestStartTLSRequiredNotDowngraded(t *testing.T) {
	srv := newFakeSMTP(t, false, true)
	err := newSender(srv, SecurityStartTLS).Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code"})
	if err == nil || len(srv.messages()) != 0 || len(srv.auth) != 0 {
		t.Fatalf("письмо ушло без шифрования: err=%v msgs=%d auth=%v", err, len(srv.messages()), srv.auth)
	}
}

// Сервер с чужим сертификатом не принимается.
func TestUntrustedCertRejected(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	s.TLS = nil
	if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code"}); err == nil {
		t.Fatal("сертификат без доверия принят")
	}
}

func TestWrongPasswordErrorHasNoSecret(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	cfg := s.Config()
	cfg.Password = "wrong-secret-value"
	s.Config = func() Config { return cfg }
	err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code"})
	if err == nil {
		t.Fatal("неверный пароль принят")
	}
	if strings.Contains(err.Error(), "wrong-secret-value") || len(srv.messages()) != 0 {
		t.Fatalf("пароль в ошибке или письмо ушло: %v", err)
	}
}

func TestMailOff(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	s.Config = func() Config { return Config{} }
	if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Key: "mail.code"}); !errors.Is(err, core.ErrMailOff) {
		t.Fatalf("ждали ErrMailOff, получили %v", err)
	}
}

// Подстановки экранируются в HTML, теги в текстах отбрасываются, переводы строк в теме не пропускаются.
func TestEscapingAndHeaderInjection(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	s.App = func(string) string { return "VPN\r\nBcc: evil@example.com" }
	err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "notify.plan_started",
		Vars: map[string]string{"tariff": `<script>alert(1)</script>&"x"`, "until": "01.02.2027", "url": "https://vpn.example.com/app/"}})
	if err != nil {
		t.Fatal(err)
	}
	raw := srv.messages()[0].Data
	p := parse(t, raw)
	if p.h.Get("Bcc") != "" {
		t.Fatal("в заголовки пролез чужой заголовок")
	}
	if strings.Contains(p.html, "<script>") || !strings.Contains(p.html, "&lt;script&gt;") {
		t.Fatalf("подстановка не экранирована:\n%s", p.html)
	}
	if !strings.Contains(p.text, "<script>alert(1)</script>&\"x\"") {
		t.Fatalf("в текстовой версии подстановка искажена:\n%s", p.text)
	}
	if !strings.Contains(p.html, `<a href="https://vpn.example.com/app/">`) {
		t.Fatalf("ссылка кабинета не стала ссылкой:\n%s", p.html)
	}
}

func TestUnsubscribeHeaders(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	err := newSender(srv, SecurityStartTLS).Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "notify.remind",
		Vars:        map[string]string{"days": "3", "until": "07.03.2026", "url": "https://vpn.example.com/app/"},
		Unsubscribe: "https://vpn.example.com/app/unsub?t=abc"})
	if err != nil {
		t.Fatal(err)
	}
	p := parse(t, srv.messages()[0].Data)
	if p.h.Get("List-Unsubscribe") != "<https://vpn.example.com/app/unsub?t=abc>" || p.h.Get("List-Unsubscribe-Post") != "List-Unsubscribe=One-Click" {
		t.Fatalf("заголовки отписки: %v", p.h)
	}
	if !strings.Contains(p.text, "7 марта") || !strings.Contains(p.text, "https://vpn.example.com/app/") || !strings.Contains(p.text, "unsub?t=abc") {
		t.Fatalf("в письме нет даты словами, ссылки на продление или отписки:\n%s", p.text)
	}
}

// Письмо пишет даты словами, как бот, а другой год с годом. Письмо о подключении не просит нажать кнопку бота:
// кнопок в письме нет, оно ведёт в кабинет.
func TestMailDatesInWordsAndNoBotButtons(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityStartTLS)
	for _, m := range []core.MailMessage{
		{To: "a@example.com", Lang: "ru", Key: "notify.bought", Vars: map[string]string{"days": "30", "until": "05.01.2027", "url": "https://vpn.example.com/app/"}},
		{To: "a@example.com", Lang: "en", Key: "notify.not_connected", Vars: map[string]string{"url": "https://vpn.example.com/app/"}},
	} {
		if err := s.Send(context.Background(), m); err != nil {
			t.Fatal(err)
		}
	}
	bought, nudge := parse(t, srv.messages()[0].Data), parse(t, srv.messages()[1].Data)
	if !strings.Contains(bought.text, "5 января 2027 года") || strings.Contains(bought.text, "05.01.2027") {
		t.Fatalf("дата в письме не словами:\n%s", bought.text)
	}
	for _, p := range []parsed{bought, nudge} {
		if strings.Contains(p.text, "«Подключить»") || strings.Contains(p.text, "“Connect”") || !strings.Contains(p.text, "https://vpn.example.com/app/") {
			t.Fatalf("письмо просит нажать кнопку бота или без ссылки на кабинет:\n%s", p.text)
		}
	}
}

func TestBadUnsubscribeRejected(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	err := newSender(srv, SecurityStartTLS).Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "notify.remind",
		Unsubscribe: "https://x.example.com/>\r\nBcc: e@x.com"})
	if err == nil || len(srv.messages()) != 0 {
		t.Fatalf("адрес отписки с переводом строки принят: %v", err)
	}
}

func TestBadRecipientRejected(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	err := newSender(srv, SecurityStartTLS).Send(context.Background(), core.MailMessage{To: "a@example.com\r\nRCPT TO:<x@y.com>", Key: "mail.code"})
	if !errors.Is(err, core.ErrBadEmail) || len(srv.messages()) != 0 {
		t.Fatalf("получатель с переводом строки принят: %v", err)
	}
}

func TestMoneyVars(t *testing.T) {
	for in, want := range map[string]string{"15000": "150 ₽", "15050": "150,50 ₽", "5": "0,05 ₽", "x": "x"} {
		if got := kopecks(in); got != want {
			t.Errorf("kopecks(%q) = %q, ждали %q", in, got, want)
		}
	}
}

// phRe это подстановка {имя} или {имя|формы} в тексте письма.
var phRe = regexp.MustCompile(`\{([A-Za-z0-9_]+)(\|[^{}]*)?\}`)

func TestEveryMailTextHasParams(t *testing.T) {
	for _, d := range texts.Defs() {
		if !strings.HasPrefix(d.Key, "mail.") {
			continue
		}
		for _, m := range phRe.FindAllStringSubmatch(d.Default, -1) {
			found := false
			for _, p := range d.Params {
				found = found || p == m[1]
			}
			if !found {
				t.Errorf("%s: подстановка {%s} вне Params", d.Key, m[1])
			}
		}
	}
}

// Без шифрования можно только локальному серверу: на чужой уйдут и письма, и пароль открытым текстом.
func TestSecurityNoneOnlyLocal(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	s := newSender(srv, SecurityNone)
	if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code"}); err != nil {
		t.Fatalf("локальный сервер без шифрования: %v", err)
	}
	cfg := s.Config()
	cfg.Host = "smtp.example.com"
	s.Config = func() Config { return cfg }
	if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code"}); err == nil || !strings.Contains(err.Error(), "mail.security=none") {
		t.Fatalf("чужой сервер без шифрования принят: %v", err)
	}
	if len(srv.messages()) != 1 {
		t.Fatal("письмо ушло на чужой сервер")
	}
}

// Письмо пишет число со словом в нужной форме, как бот: «1 day left», а не «1 days left».
func TestFillPluralForms(t *testing.T) {
	plain, safe := fill("<b>{days|day|days}</b> left, {x}", map[string]string{"days": "1", "x": "<i>"})
	if plain != "1 day left, <i>" || safe != "1 day left, &lt;i&gt;" {
		t.Fatalf("plain %q, safe %q", plain, safe)
	}
}
