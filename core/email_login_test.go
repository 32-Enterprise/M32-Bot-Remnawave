package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

var web = core.LoginInfo{IP: "203.0.113.5", Agent: "test"}

// mailOn включает почту и заполняет SMTP: адрес сервера и отправителя.
func mailOn(t *testing.T, e *emailEnv) {
	t.Helper()
	for k, v := range map[string]string{"mail.enabled": "true", "mail.host": "smtp.example.com", "mail.from": "no-reply@example.com"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
}

// codeFor запрашивает код входа, прогоняет очередь и достаёт код из письма.
func (e *emailEnv) codeFor(t *testing.T, email string, info core.LoginInfo) string {
	t.Helper()
	before := len(e.mail.Messages())
	if err := e.c.EmailStart(context.Background(), email, "ru", info); err != nil {
		t.Fatalf("запрос кода для %s: %v", email, err)
	}
	e.process(t)
	msgs := e.mail.Messages()
	if len(msgs) != before+1 {
		t.Fatalf("писем %d, ждали %d", len(msgs), before+1)
	}
	m := msgs[len(msgs)-1]
	if m.Key != "mail.code" || m.Vars["code"] == "" || len(m.Vars["code"]) != 6 {
		t.Fatalf("письмо с кодом не то: %+v", m)
	}
	return m.Vars["code"]
}

func TestEmailLoginNewAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	code := e.codeFor(t, "  New.User@Example.com ", web)
	if msgs := e.mail.Messages(); msgs[0].To != "new.user@example.com" {
		t.Fatalf("письмо ушло на %q", msgs[0].To)
	}
	token, u, err := e.c.EmailVerify(ctx, "new.user@example.com", code, "ru", web)
	if err != nil || token == "" {
		t.Fatalf("вход не удался: %v", err)
	}
	if u.Email != "new.user@example.com" || u.TgID != 0 || u.EmailVerifiedAt.IsZero() {
		t.Fatalf("аккаунт заведён не так: %+v", u)
	}
	got, _, err := e.c.SessionUser(ctx, token)
	if err != nil || got.ID != u.ID {
		t.Fatalf("сессия не открывает кабинет: %v", err)
	}
	if _, _, err := e.c.EmailVerify(ctx, "new.user@example.com", code, "ru", web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("код сработал дважды: %v", err)
	}
}

func TestEmailLoginExistingAccount(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	code := e.codeFor(t, "ivan@example.com", web)
	_, u, err := e.c.EmailVerify(context.Background(), "IVAN@example.com", code, "ru", web)
	if err != nil || u.ID != e.u.ID {
		t.Fatalf("вошли не в тот аккаунт: %+v, %v", u, err)
	}
}

// Пятая неверная попытка сжигает код: даже верный код после неё не подходит.
func TestEmailCodeBurnsAfterFiveWrong(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	code := e.codeFor(t, "ivan@example.com", web)
	wrong := "000000"
	if code == wrong {
		wrong = "000001"
	}
	for i := range 5 {
		if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", wrong, "ru", web); !errors.Is(err, core.ErrEmailCode) {
			t.Fatalf("попытка %d: ждали ErrEmailCode, получили %v", i+1, err)
		}
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", code, "ru", web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("сгоревший код подошёл: %v", err)
	}
	// Новый код работает.
	e.clock.Add(time.Minute)
	code2 := e.codeFor(t, "ivan@example.com", web)
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", code2, "ru", web); err != nil {
		t.Fatalf("новый код не подошёл: %v", err)
	}
}

func TestEmailCodeExpires(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	code := e.codeFor(t, "ivan@example.com", web)
	e.clock.Add(10*time.Minute + time.Second)
	if _, _, err := e.c.EmailVerify(context.Background(), "ivan@example.com", code, "ru", web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("просроченный код подошёл: %v", err)
	}
}

// Новый запрос не гасит прежний живой код: чужой не может закрыть вход владельцу. Живых кодов не больше трёх.
func TestEmailLiveCodesUpToThree(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	var codes []string
	for i := range 4 {
		codes = append(codes, e.codeFor(t, "ivan@example.com", core.LoginInfo{IP: fmt.Sprintf("198.51.100.%d", i)}))
	}
	// Самый старый вытеснен, остальные три подходят.
	if codes[0] != codes[1] {
		if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", codes[0], "ru", web); !errors.Is(err, core.ErrEmailCode) {
			t.Fatalf("вытесненный код подошёл: %v", err)
		}
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", codes[1], "ru", web); err != nil {
		t.Fatalf("второй по возрасту живой код не подошёл: %v", err)
	}
	// Верный код гасит остальные: ими второй раз не войти.
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", codes[3], "ru", web); !errors.Is(err, core.ErrEmailCode) {
		t.Fatalf("код после входа не погашен: %v", err)
	}
}

func TestStrangerCannotKillOwnersCode(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	owners := e.codeFor(t, "ivan@example.com", web)
	for i := range 2 {
		if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", core.LoginInfo{IP: fmt.Sprintf("192.0.2.%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", owners, "ru", web); err != nil {
		t.Fatalf("код владельца погашен чужими запросами: %v", err)
	}
}

// Ответ на запрос кода не выдаёт, есть ли адрес: ни ошибкой, ни тем, уходит ли письмо.
func TestEmailStartSameForKnownAndUnknown(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	errKnown := e.c.EmailStart(ctx, "ivan@example.com", "ru", web)
	errUnknown := e.c.EmailStart(ctx, "nobody@example.com", "ru", core.LoginInfo{IP: "203.0.113.9"})
	if errKnown != nil || errUnknown != nil {
		t.Fatalf("ответы разные: %v и %v", errKnown, errUnknown)
	}
	e.process(t)
	msgs := e.mail.Messages()
	if len(msgs) != 2 || msgs[0].Key != msgs[1].Key {
		t.Fatalf("письма разные: %+v", msgs)
	}
	// Аккаунт по неизвестному адресу без кода не заведён.
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		if _, err := tx.UserByEmail("nobody@example.com"); err == nil {
			t.Error("аккаунт заведён без кода")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Пара «адрес и IP»: четвёртое письмо с одного IP на адрес отказ, другой IP не задет. Всего на адрес 10 в час.
func TestEmailLimitPerPairAndAddress(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
		t.Fatal(err)
	}
	a := core.LoginInfo{IP: "198.51.100.1"}
	for i := range 3 {
		if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", a); err != nil {
			t.Fatalf("письмо %d: %v", i+1, err)
		}
	}
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", a); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("четвёртое письмо с того же IP: %v", err)
	}
	// Чужой IP, исчерпавший свою пару, не мешает другому IP владельца.
	for i := range 7 {
		if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", core.LoginInfo{IP: fmt.Sprintf("203.0.113.%d", i)}); err != nil {
			t.Fatalf("письмо с нового IP %d: %v", i+1, err)
		}
	}
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", core.LoginInfo{IP: "203.0.113.99"}); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("одиннадцатое письмо на адрес: %v", err)
	}
	e.clock.Add(61 * time.Minute)
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", a); err != nil {
		t.Fatalf("через час предел не снят: %v", err)
	}
}

// С IP, с которого в аккаунт уже входили, общий предел на адрес не действует: владельца не запереть чужими запросами.
func TestEmailKnownIPSkipsAddressLimit(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
		t.Fatal(err)
	}
	home := core.LoginInfo{IP: "198.51.100.77", Key: "198.51.100.77"}
	if _, _, err := e.c.OpenSession(ctx, e.u.ID, core.SessionWeb, home); err != nil {
		t.Fatal(err)
	}
	for i := range 10 { // чужие запросы исчерпали общий предел
		if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", core.LoginInfo{IP: fmt.Sprintf("192.0.2.%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", core.LoginInfo{IP: "192.0.2.200"}); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("чужой IP после исчерпания: %v", err)
	}
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", home); err != nil {
		t.Fatalf("владелец со своего IP заперт: %v", err)
	}
}

// Десять неверных вводов за сутки по всем кодам адреса закрывают вход по адресу на сутки, владелец ящика получает письмо.
func TestEmailDailyFailLock(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("mail.fail_per_hour", "0"); err != nil {
		t.Fatal(err)
	}
	var last string
	for i := range 10 {
		if i%2 == 0 { // новый код каждые два неверных ввода: сгоревшие не мешают счёту
			last = e.codeFor(t, "ivan@example.com", core.LoginInfo{IP: fmt.Sprintf("198.51.100.%d", i)})
		}
		_, _, err := e.c.EmailVerify(ctx, "ivan@example.com", wrongOf(last), "ru", core.LoginInfo{IP: fmt.Sprintf("203.0.113.%d", i)})
		if !errors.Is(err, core.ErrEmailCode) {
			t.Fatalf("неверный ввод %d: %v", i+1, err)
		}
	}
	e.process(t)
	if _, ok := e.msg("mail.attempts"); !ok {
		t.Fatalf("владелец ящика не получил письмо о переборе: %v", e.mailKeys())
	}
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("вход по закрытому адресу: %v", err)
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", last, "ru", web); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("проверка кода по закрытому адресу: %v", err)
	}
	e.clock.Add(25 * time.Hour)
	code := e.codeFor(t, "ivan@example.com", web)
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", code, "ru", web); err != nil {
		t.Fatalf("через сутки вход закрыт: %v", err)
	}
}

func wrongOf(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

// Общий потолок неверных вводов по базе: превышение закрывает проверки до конца часа и тревожит владельца.
func TestEmailGlobalFailCeiling(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("mail.fail_per_hour", "3"); err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		addr := fmt.Sprintf("user%d@example.com", i)
		code := e.codeFor(t, addr, core.LoginInfo{IP: fmt.Sprintf("198.51.100.%d", i)})
		if _, _, err := e.c.EmailVerify(ctx, addr, wrongOf(code), "ru", web); !errors.Is(err, core.ErrEmailCode) {
			t.Fatalf("ввод %d: %v", i+1, err)
		}
	}
	e.process(t)
	if len(e.notes.ToOwner) != 1 || e.notes.ToOwner[0].Key != "admin.mail_bruteforce" {
		t.Fatalf("тревога владельцу: %+v", e.notes.ToOwner)
	}
	code := e.codeFor(t, "user9@example.com", core.LoginInfo{IP: "198.51.100.50"})
	if _, _, err := e.c.EmailVerify(ctx, "user9@example.com", code, "ru", web); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("проверки не закрыты: %v", err)
	}
	e.clock.Add(61 * time.Minute)
	code = e.codeFor(t, "user9@example.com", core.LoginInfo{IP: "198.51.100.51"})
	if _, _, err := e.c.EmailVerify(ctx, "user9@example.com", code, "ru", web); err != nil {
		t.Fatalf("через час проверки закрыты: %v", err)
	}
}

func TestEmailLimitPerIP(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	info := core.LoginInfo{IP: "2001:db8:1:2::1", Key: "2001:db8:1:2::/64"}
	for i := range 10 {
		if err := e.c.EmailStart(ctx, fmt.Sprintf("u%d@example.com", i), "ru", info); err != nil {
			t.Fatalf("письмо %d: %v", i+1, err)
		}
	}
	// Другой адрес из той же сети /64 считается тем же клиентом.
	other := core.LoginInfo{IP: "2001:db8:1:2::ffff", Key: "2001:db8:1:2::/64"}
	if err := e.c.EmailStart(ctx, "u11@example.com", "ru", other); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("одиннадцатое письмо с IP: ждали ErrTooManyTries, получили %v", err)
	}
	e.process(t)
	if n := len(e.mail.Messages()); n != 10 {
		t.Fatalf("ушло %d писем, ждали 10", n)
	}
}

func TestEmailLimitPerMinute(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	if err := e.cfg.Set("mail.per_minute", "2"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := range 2 {
		if err := e.c.EmailStart(ctx, fmt.Sprintf("u%d@example.com", i), "ru", core.LoginInfo{IP: fmt.Sprintf("192.0.2.%d", i)}); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.c.EmailStart(ctx, "u9@example.com", "ru", core.LoginInfo{IP: "192.0.2.99"}); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("общий предел в минуту: %v", err)
	}
	e.clock.Add(61 * time.Second)
	if err := e.c.EmailStart(ctx, "u9@example.com", "ru", core.LoginInfo{IP: "192.0.2.99"}); err != nil {
		t.Fatalf("через минуту предел не снят: %v", err)
	}
}

func TestEmailVerifyLimitPerIP(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	for range 30 {
		_, _, _ = e.c.EmailVerify(ctx, "ivan@example.com", "123456", "ru", web)
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", "123456", "ru", web); !errors.Is(err, core.ErrTooManyTries) {
		t.Fatalf("перебор кодов с IP не остановлен: %v", err)
	}
}

func TestEmailLoginOffAndBadAddress(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); !errors.Is(err, core.ErrEmailOff) {
		t.Fatalf("почта выключена: %v", err)
	}
	if _, _, err := e.c.EmailVerify(ctx, "ivan@example.com", "123456", "ru", web); !errors.Is(err, core.ErrEmailOff) {
		t.Fatalf("проверка при выключенной почте: %v", err)
	}
	mailOn(t, e)
	if err := e.c.EmailStart(ctx, "ivan example.com", "ru", web); !errors.Is(err, core.ErrBadEmail) {
		t.Fatalf("неверный адрес: %v", err)
	}
}

func TestEmailDisposableBlocked(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	if err := e.c.EmailStart(ctx, "x@mailinator.com", "ru", web); err != nil {
		t.Fatalf("по умолчанию одноразовые не запрещены: %v", err)
	}
	if err := e.cfg.Set("mail.block_disposable", "true"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.EmailStart(ctx, "y@sub.mailinator.com", "ru", web); !errors.Is(err, core.ErrEmailBlock) {
		t.Fatalf("одноразовый домен: %v", err)
	}
	if err := e.cfg.Set("mail.block_domains", "spam.example, Bad.Test"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.EmailStart(ctx, "z@bad.test", "ru", web); !errors.Is(err, core.ErrEmailBlock) {
		t.Fatalf("свой запрещённый домен: %v", err)
	}
	if err := e.c.EmailStart(ctx, "z@notbad.test", "ru", web); err != nil {
		t.Fatalf("похожий домен не должен блокироваться: %v", err)
	}
}

func TestEmailBannedGetsNoSession(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	if err := e.c.Ban(context.Background(), core.AsActor(owner), e.u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	code := e.codeFor(t, "ivan@example.com", web)
	if _, _, err := e.c.EmailVerify(context.Background(), "ivan@example.com", code, "ru", web); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненному выдана сессия: %v", err)
	}
}

// Код не лежит в очереди открытым текстом.
func TestEmailCodeNotInQueue(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	code := e.codeFor(t, "ivan@example.com", web)
	for _, task := range e.st.Tasks() {
		if strings.Contains(string(task.Payload), code) {
			t.Fatalf("код в очереди: %s", task.Payload)
		}
	}
}

// Код, который не удалось отправить, после истечения письмом уже не уходит.
func TestExpiredCodeMailNotSent(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	if err := e.c.EmailStart(context.Background(), "ivan@example.com", "ru", web); err != nil {
		t.Fatal(err)
	}
	e.mail.Fail = errors.New("smtp недоступен")
	e.process(t)
	e.mail.Fail = nil
	e.clock.Add(11 * time.Minute)
	e.process(t)
	if n := len(e.mail.Messages()); n != 0 {
		t.Fatalf("просроченный код ушёл письмом: %d", n)
	}
}

func TestAdminFindsUserByEmail(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	page, err := e.c.FindUsers(ctx, core.AsActor(owner), " Ivan@Example.com ", "", 0)
	if err != nil || len(page.Items) != 1 || page.Items[0].User.ID != e.u.ID {
		t.Fatalf("поиск по почте: %+v (%v)", page.Items, err)
	}
	page, err = e.c.FindUsers(ctx, core.AsActor(owner), "ivan@", "", 0)
	if err != nil || len(page.Items) != 0 {
		t.Fatalf("по началу почты искать нельзя: %+v (%v)", page.Items, err)
	}
	if card, err := e.c.UserCard(ctx, core.AsActor(owner), e.u.ID); err != nil || card.User.Email != "ivan@example.com" {
		t.Fatalf("карточка: %+v (%v)", card.User, err)
	}
}
