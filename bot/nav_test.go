package bot

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// upCalls находит в коде бота все вызовы up и отдаёт имена экранов с местом вызова.
func upCalls(t *testing.T) map[string]string {
	t.Helper()
	files, _ := filepath.Glob("*.go")
	out := map[string]string{}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "up" || len(call.Args) < 2 {
				return true
			}
			lit, ok := call.Args[1].(*ast.BasicLit)
			if !ok {
				t.Errorf("%s: экран в up только строкой, иначе тест не проверит родителя", fset.Position(call.Pos()))
				return true
			}
			name, _ := strconv.Unquote(lit.Value)
			out[name] = fset.Position(call.Pos()).String()
			return true
		})
	}
	return out
}

// У каждого экрана с кнопкой «Назад» есть родитель в карте, родитель это настоящее действие бота,
// а в карте нет экранов, которых нет в коде.
func TestBackParents(t *testing.T) {
	e := newEnv(t)
	calls := upCalls(t)
	if len(calls) == 0 {
		t.Fatal("вызовов up не найдено")
	}
	for screen, at := range calls {
		if _, ok := parents[screen]; !ok {
			t.Errorf("%s: у экрана %q нет родителя в parents", at, screen)
		}
	}
	for screen, act := range parents {
		if _, ok := e.b.acts[act]; !ok {
			t.Errorf("родитель %q экрана %q не действие бота", act, screen)
		}
		if _, ok := calls[screen]; !ok {
			t.Errorf("экран %q есть в parents, но up с ним не зовётся", screen)
		}
	}
}

// Кнопка «Назад» в эталонах не ведёт в меню (для этого «← Меню»), а действия, которые что-то меняют,
// подтверждаются глаголом, а не «Да» и «Нет».
func TestGoldenButtons(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("testdata", "*.golden"))
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s := string(raw)
		for _, bad := range []string{"[← Назад → m]", "[← Back → m]", "[Да →", "[Нет →", "[Yes →", "[No →"} {
			if strings.Contains(s, bad) {
				t.Errorf("%s: кнопка %s", f, bad)
			}
		}
	}
}

// «Поддержка» в меню открывает поддержку: куда писать, а не список команд. Без группы поддержки экран
// даёт контакт из настроек, а без контакта говорит, что поддержка не подключена.
func TestSupportScreen(t *testing.T) {
	e, _ := supportEnv(t)
	e.api.take()
	e.press(t, userTg, 5, "help")
	golden(t, "support", e.api.take())
	e.text(t, userTg, "/help")
	if got := render(e.api.take()); strings.Contains(got, "/start") || !strings.Contains(got, "ответим в этом же чате") {
		t.Fatalf("/help не ведёт в поддержку: %s", got)
	}

	e = newEnv(t)
	e.start(t)
	e.set(t, "support.contact", "@helpdesk")
	e.press(t, userTg, 5, "help")
	if got := render(e.api.take()); !strings.Contains(got, "@helpdesk") || !strings.Contains(got, "↗ https://t.me/helpdesk") {
		t.Fatalf("без группы нет контакта поддержки: %s", got)
	}
	e.set(t, "support.contact", "")
	e.press(t, userTg, 5, "help")
	if got := render(e.api.take()); !strings.Contains(got, "не подключена") {
		t.Fatalf("без группы и контакта: %s", got)
	}
}

// «Отвязать все» сначала спрашивает: случайное нажатие не выкидывает все устройства.
func TestDeviceResetAsks(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	sub, _ := e.c.Sub(context.Background(), u.ID)
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h1", Platform: "iOS", Model: "iPhone"})
	e.press(t, userTg, 5, "devrst")
	golden(t, "devices_reset_ask", e.api.take())
	if list, _ := e.c.Devices(context.Background(), u.ID); len(list) != 1 {
		t.Fatalf("устройства отвязаны без подтверждения: %d", len(list))
	}
	e.press(t, userTg, 5, "devrst:ok")
	e.api.take()
	if list, _ := e.c.Devices(context.Background(), u.ID); len(list) != 0 {
		t.Fatalf("после подтверждения устройств осталось %d", len(list))
	}
}
