package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/store"
	"github.com/32-Enterprise/worker/texts"
)

var errImportBotUsage = errors.New("запуск: worker import bot <bedolaga|remnashop> <файл> [--apply] [--max-mb N]")

// importDir это каталог бэкапов переезда, загруженных из админки: в данных службы рядом с базой.
func importDir(dbPath string) string { return filepath.Join(filepath.Dir(dbPath), "import") }

// importBotArgs это разобранные аргументы `worker import bot`: флаги можно ставить и до файла, и после.
type importBotArgs struct {
	source, path string
	apply        bool
	maxBytes     int64
}

func parseImportBot(args []string) (importBotArgs, error) {
	a := importBotArgs{maxBytes: migrate.DefaultFile}
	var pos []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--apply":
			a.apply = true
		case "--max-mb":
			if i+1 >= len(args) {
				return a, errImportBotUsage
			}
			i++
			mb, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil || mb < 1 || mb > 1<<20 {
				return a, errImportBotUsage
			}
			a.maxBytes = mb << 20
		default:
			if len(args[i]) > 1 && args[i][0] == '-' {
				return a, errImportBotUsage
			}
			pos = append(pos, args[i])
		}
	}
	if len(pos) != 2 {
		return a, errImportBotUsage
	}
	a.source, a.path = pos[0], pos[1]
	return a, nil
}

// importBotCommand переносит абонентов из бэкапа чужого бота. Без --apply только считает и печатает отчёт.
// Как и импорт из панели, идёт при остановленной службе: команда берёт замок базы.
func importBotCommand(env Env, args []string, out io.Writer) error {
	a, err := parseImportBot(args)
	if err != nil {
		return err
	}
	unlock, err := lockDB(env.DBPath)
	if err != nil {
		return err
	}
	defer unlock()
	// Опечатка в пути не должна создать пустую базу: переезд идёт только в уже работавшую.
	if _, err := os.Stat(env.DBPath); err != nil {
		return fmt.Errorf("база не найдена: %w", err)
	}
	bundle, err := migrate.Read(a.source, a.path, migrate.Limits{File: a.maxBytes})
	if errors.Is(err, migrate.ErrSource) {
		return err
	}
	if err != nil {
		return fmt.Errorf("бэкап не прочитан: %w", err)
	}
	db, err := store.Open(env.DBPath)
	if err != nil {
		return err
	}
	defer db.Close()
	cfg, err := settings.New(store.NewSettingsStore(db), env.SecretKey, time.Now)
	if err != nil {
		return err
	}
	c := core.New(core.Deps{Store: store.NewCoreStore(db), Config: cfg, OwnerID: env.OwnerID,
		Panel: panel.CoreAdapter{Client: panel.New(env.PanelURL, env.PanelToken, nil).WithCookie(env.PanelCookie)}})
	rep, err := c.ImportBot(context.Background(), c.ConsoleActor(), bundle, a.apply)
	if err != nil {
		return err
	}
	printBotImport(out, rep)
	if !rep.Applied {
		fmt.Fprintf(out, "Записать: worker import bot %s <файл> --apply\n", rep.Source)
	}
	return nil
}

// printBotImport печатает отчёт переезда по-человечески: что перенесено, причины пропуска со счётом и примеры,
// предупреждения разбора бэкапа.
func printBotImport(out io.Writer, rep core.BotImportReport) {
	if rep.Applied {
		fmt.Fprintf(out, "Переезд из %s записан.\n", rep.Source)
	} else {
		fmt.Fprintf(out, "Пробный прогон переезда из %s, база не тронута.\n", rep.Source)
	}
	fmt.Fprintf(out, "Абонентов: новых %d, дополнено пустых %d, уже были с деньгами или подпиской %d\n", rep.Created, rep.Filled, rep.Kept)
	fmt.Fprintf(out, "Балансов: %d на %s\n", rep.Balances, texts.Money(rep.BalanceSum))
	fmt.Fprintf(out, "Подписок: %d\n", rep.Subs)
	fmt.Fprintf(out, "Связей «кто привёл»: %d\n", rep.Referrals)
	fmt.Fprintf(out, "Промокодов: %d, из них выключено (без предела активаций): %d, использований: %d\n", rep.Promos, rep.PromosOff, rep.PromoUses)
	fmt.Fprintf(out, "Банов: %d\n", rep.Bans)
	if len(rep.Reasons) > 0 {
		fmt.Fprintln(out, "Пропущено:")
		// Сначала частые причины, при равенстве по алфавиту, чтобы отчёт не прыгал от запуска к запуску.
		reasons := slices.SortedFunc(maps.Keys(rep.Reasons), func(a, b string) int {
			return cmp.Or(cmp.Compare(rep.Reasons[b], rep.Reasons[a]), cmp.Compare(a, b))
		})
		for _, r := range reasons {
			fmt.Fprintf(out, "  %s: %d\n", r, rep.Reasons[r])
		}
		fmt.Fprintln(out, "Примеры:")
		for _, s := range rep.Skipped {
			what := "абонент"
			if s.Promo {
				what = "промокод"
			}
			fmt.Fprintf(out, "  %s %d: %s\n", what, s.Ref, s.Reason)
		}
	}
	if rep.WarningCount > 0 {
		fmt.Fprintf(out, "Предупреждения разбора: %d, первые:\n", rep.WarningCount)
		for _, w := range rep.Warnings {
			fmt.Fprintf(out, "  %s %d: %s\n", w.Table, w.Ref, w.Reason)
		}
	}
}
