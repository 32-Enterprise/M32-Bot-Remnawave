package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Повтор покупки после обрыва отдаёт ту же ссылку, а после получения подарка только факт повтора.
func TestBuyGiftReplayReturnsSameCode(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 100000)
	first, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	again, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || !again.Replayed || again.Code != first.Code {
		t.Fatalf("повтор: %+v %v", again, err)
	}
	if e.balance(t) != 75000 {
		t.Fatalf("списано дважды: %d", e.balance(t))
	}
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 2002), first.Code); err != nil {
		t.Fatal(err)
	}
	after, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || !after.Replayed || after.Code != "" {
		t.Fatalf("повтор после получения: %+v %v", after, err)
	}
	// Чужой ключ и чужой абонент дают другой код.
	other, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002")
	if err != nil || other.Code == first.Code {
		t.Fatalf("другой ключ: %+v %v", other, err)
	}
}

// Код один и тот же и после перезапуска процесса, если секрет сервера прежний.
func TestGiftCodeStableAcrossRestart(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	key := []byte("0123456789abcdef0123456789abcdef")
	mk := func() *core.Core {
		return core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, GiftKey: key})
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	first, err := mk().BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	again, err := mk().BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || again.Code != first.Code {
		t.Fatalf("после перезапуска: %+v %v", again, err)
	}
	// С другим секретом код другой: по ключу из базы без секрета ссылку не собрать.
	other := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		GiftKey: []byte("another secret another secret 12")})
	if got, err := other.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); err != nil || got.Code == first.Code {
		t.Fatalf("другой секрет: %+v %v", got, err)
	}
}

func TestGiftCodeShowAgain(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 100000)
	out, _ := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	id := out.Gift.ID
	code, g, err := e.c.GiftCode(ctx, e.user.ID, id)
	if err != nil || code != out.Code || g.ID != id {
		t.Fatalf("показ: %q %v", code, err)
	}
	stranger := newEnvUser(t, e, 2002)
	if _, _, err := e.c.GiftCode(ctx, stranger, id); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("чужой подарок: %v", err)
	}
	if _, _, err := e.c.GiftCode(ctx, e.user.ID, 999); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("нет подарка: %v", err)
	}
	if _, err := e.c.ClaimGift(ctx, stranger, out.Code); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.GiftCode(ctx, e.user.ID, id); !errors.Is(err, core.ErrGiftClaimed) {
		t.Errorf("после получения: %v", err)
	}
	// Срок вышел: ссылку не показываем.
	out2, _ := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002")
	e.clock.Add(31 * 24 * time.Hour)
	if _, _, err := e.c.GiftCode(ctx, e.user.ID, out2.Gift.ID); !errors.Is(err, core.ErrGiftGone) {
		t.Errorf("после срока: %v", err)
	}
}

func TestCancelGift(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	out, _ := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	stranger := newEnvUser(t, e, 2002)
	if _, err := e.c.CancelGift(ctx, stranger, out.Gift.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("чужой подарок вернули: %v", err)
	}
	if _, err := e.c.CancelGift(ctx, e.user.ID, out.Gift.ID); err != nil || e.balance(t) != 30000 {
		t.Fatalf("возврат: %v, баланс %d", err, e.balance(t))
	}
	// Повтор денег не двигает, ссылка мертва.
	if _, err := e.c.CancelGift(ctx, e.user.ID, out.Gift.ID); !errors.Is(err, core.ErrGiftBack) || e.balance(t) != 30000 {
		t.Fatalf("повторный возврат: %v, баланс %d", err, e.balance(t))
	}
	if _, err := e.c.ClaimGift(ctx, stranger, out.Code); !errors.Is(err, core.ErrGiftGone) {
		t.Fatalf("возвращённый подарок получен: %v", err)
	}
	// Полученный подарок не возвращается.
	out2, _ := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002")
	if _, err := e.c.ClaimGift(ctx, stranger, out2.Code); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.CancelGift(ctx, e.user.ID, out2.Gift.ID); !errors.Is(err, core.ErrGiftClaimed) || e.balance(t) != 5000 {
		t.Fatalf("возврат полученного: %v, баланс %d", err, e.balance(t))
	}
	// Фоновый возврат по сроку ничего не добавляет к уже возвращённому.
	e.clock.Add(40 * 24 * time.Hour)
	if n, _ := e.c.RefundDueGifts(ctx); n != 0 {
		t.Errorf("повторный возврат по сроку: %d", n)
	}
}
