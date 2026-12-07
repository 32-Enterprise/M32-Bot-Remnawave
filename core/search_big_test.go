package core_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Большая база: поиск отвечает не дольше 300 мс на 100 000 абонентах в настоящей SQLite и отдаёт не больше
// 8 абонентов. Время меряется только во втором прогоне make check (WORKER_CORE_STORE=sqlite, без детектора гонок,
// который замедляет SQLite в разы); в фейке в памяти время ничего не говорит о базе. Абоненты заводятся одной
// транзакцией, ники из слогов: у начала «an» около 5 000 совпадений.
func TestAdminSearchBigBase(t *testing.T) {
	if os.Getenv("WORKER_CORE_STORE") != "sqlite" || testing.Short() {
		t.Skip("время поиска меряется на настоящей SQLite: WORKER_CORE_STORE=sqlite")
	}
	ctx := context.Background()
	st := baseStore(t).(*sqliteStore)
	syl := []string{"an", "iv", "ma", "ol", "se", "de", "ni", "ka", "ro", "le", "ti", "pa", "vo", "su", "me", "ra", "go", "li", "za", "bo"}
	users := make([]core.User, 0, 100_000)
	for i := range cap(users) {
		users = append(users, core.User{TgID: int64(5_000_000 + i), Username: syl[i%len(syl)] + syl[i/len(syl)%len(syl)] + fmt.Sprint(i),
			RefCode: fmt.Sprintf("R%07d", i), CreatedAt: t0})
	}
	st.check(st.in.BulkUsers(ctx, users))
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: coretest.NewConfig(t), OwnerID: owner})
	for _, q := range []string{"ан", "an", "@ivan", "48213", "5048213"} {
		start := time.Now()
		r, err := c.AdminSearch(ctx, core.AsActor(owner), q)
		took := time.Since(start)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Users) > 8 || took > 300*time.Millisecond {
			t.Errorf("%q: %d абонентов за %v, ждали не больше 8 за 300 мс", q, len(r.Users), took)
		}
	}
}
