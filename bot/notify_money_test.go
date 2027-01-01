package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/texts"
)

// sums это подстановки, в которых ядро передаёт копейки: суммы платежей, возвратов, балансов, цен и выручки.
// Значения разные, чтобы рубли одной суммы не прикрыли копейки другой.
var sums = map[string]int64{"amount": 1234567, "missing": 2345678, "revenue": 3456789, "want": 4567891, "got": 5678912}

// Копейки не доходят до текста: в каждой тревоге админам и в каждом уведомлении абоненту сумма из ядра видна
// рублями, а не числом копеек. Тест проходит по всем текстам с такими подстановками, новые попадут в него сами.
func TestNoKopecksInText(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	ctx := context.Background()
	for _, d := range texts.Defs() {
		admin := strings.HasPrefix(d.Key, "admin.")
		if !admin && !strings.HasPrefix(d.Key, "notify.") {
			continue
		}
		vars := map[string]string{"user_id": itoa(u.ID)}
		for _, p := range d.Params {
			if kop, ok := sums[p]; ok {
				vars[p] = itoa(kop)
			}
		}
		if len(vars) == 1 {
			continue
		}
		t.Run(d.Key, func(t *testing.T) {
			var text string
			if admin {
				text, _ = e.b.eventText(ctx, e.b.sysReq(), core.AdminTask{Key: d.Key, Vars: vars})
			} else {
				if err := e.b.User(ctx, core.NotifyTask{UserID: u.ID, Key: d.Key, Vars: vars}); err != nil {
					t.Fatal(err)
				}
				for _, c := range e.api.take() {
					text += c.text
				}
			}
			for _, p := range d.Params {
				kop, ok := sums[p]
				if !ok {
					continue
				}
				if strings.Contains(text, itoa(kop)) {
					t.Errorf("{%s} копейками: %q", p, text)
				}
				if strings.Contains(d.Default, "{"+p) && !strings.Contains(text, money(kop)) {
					t.Errorf("{%s} не рублями (%s): %q", p, money(kop), text)
				}
			}
		})
	}
}
