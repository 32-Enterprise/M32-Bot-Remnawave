package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Сторож Actor: собрать Actor из числа может только ядро и только во входах, где личность уже проверена.

// actorEntries это экспортированные функции ядра, которые выдают Actor, и почему им можно.
var actorEntries = map[string]string{
	"Core.SessionAdmin": "вход админки: живая сессия, открытая паролем и подтверждением в Telegram",
	"Core.StaffActor":   "кнопка или код в Telegram от того, кого ядро сейчас признаёт админом",
	"Core.GroupActor":   "сообщение в привязанной группе админов, автора подтверждает Telegram",
	"Core.ConsoleActor": "команда на сервере: владелец из OWNER_TG_ID",
	"Core.ReadKeyActor": "ключ чтения, который владелец подтвердил «Да», с адреса ключа: только чтение stats и users",
}

// actorMakers это кто зовёт actorOf, и откуда у него число.
var actorMakers = map[string]string{
	"Core.ownerActor":          "владелец из OWNER_TG_ID",
	"Core.SessionAdmin":        "админ живой сессии",
	"Core.StaffActor":          "отправитель, которого ядро признало админом",
	"Core.GroupActor":          "автор сообщения в привязанной группе",
	"Core.execute":             "автор заявки, которую ядро само записало, после «Да» владельца",
	"Core.onBroadcastApproved": "автор рассылки из заявки, которую ядро само записало",
}

// consoleCallers это пакеты вне ядра, которым можно звать ConsoleActor: бот и API его не зовут никогда.
var consoleCallers = map[string]string{
	"cmd/worker":      "команды на сервере от имени владельца",
	"pay/gatewaytest": "общий набор тестов касс, в рабочий бинарник не входит",
}

func TestArchActor(t *testing.T) {
	for _, v := range actorViolations(parseDir(t, ".")) {
		t.Errorf("Actor: %s", v)
	}
	for _, v := range consoleViolations(t, "..") {
		t.Errorf("ConsoleActor: %s", v)
	}
}

// actorViolations: поле Actor закрыто, заполненный Actor{...} собирает только actorOf, actorOf зовут только
// входы из actorMakers и не передают её значением, Actor отдают наружу только входы из actorEntries.
func actorViolations(files map[string]*ast.File) []string {
	var out []string
	found := false
	called := map[*ast.Ident]bool{}
	eachNode(files, func(file, fn string, n ast.Node) {
		at := file + " " + fn
		switch n := n.(type) {
		case *ast.TypeSpec:
			if n.Name.Name != "Actor" {
				return
			}
			found = true
			st, ok := n.Type.(*ast.StructType)
			if !ok {
				out = append(out, at+": Actor не структура с закрытым полем")
				return
			}
			for _, f := range st.Fields.List {
				for _, name := range f.Names {
					if name.IsExported() {
						out = append(out, at+": открытое поле Actor."+name.Name)
					}
				}
				if len(f.Names) == 0 {
					out = append(out, at+": встроенное поле в Actor")
				}
			}
		case *ast.CompositeLit:
			if id, ok := n.Type.(*ast.Ident); ok && id.Name == "Actor" && len(n.Elts) > 0 && fn != "actorOf" {
				out = append(out, at+": Actor собирается мимо actorOf")
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == "actorOf" {
				called[id] = true
				if _, ok := actorMakers[fn]; !ok {
					out = append(out, at+": actorOf без причины в actorMakers")
				}
			}
		case *ast.FuncDecl:
			name := funcName(n)
			if n.Name.IsExported() && returnsActor(n) {
				if _, ok := actorEntries[name]; !ok {
					out = append(out, at+": "+name+" отдаёт Actor, а его нет во входах actorEntries")
				}
			}
		}
	})
	eachNode(files, func(file, fn string, n ast.Node) {
		if id, ok := n.(*ast.Ident); ok && id.Name == "actorOf" && !called[id] && fn != "actorOf" {
			out = append(out, file+" "+fn+": actorOf передаётся значением")
		}
	})
	if !found {
		out = append(out, "тип Actor не найден: сторож смотрит не туда")
	}
	return out
}

func returnsActor(fd *ast.FuncDecl) bool {
	if fd.Type.Results == nil {
		return false
	}
	for _, r := range fd.Type.Results.List {
		if isIdent(r.Type, "Actor") {
			return true
		}
	}
	return false
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// consoleViolations: ConsoleActor зовут только пакеты из consoleCallers. Тесты не смотрятся: им можно.
func consoleViolations(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	seen := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			if rel == "core" || rel == "web" || rel == "openspec" || strings.HasPrefix(d.Name(), ".") && rel != "." ||
				d.Name() == "testdata" || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		bad, n := consoleCalls(filepath.ToSlash(filepath.Dir(rel)), filepath.ToSlash(rel), f)
		out, seen = append(out, bad...), seen+n
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen == 0 {
		out = append(out, "ни одного вызова ConsoleActor: сторож смотрит не туда")
	}
	return out
}

// consoleCalls отдаёт вызовы ConsoleActor вне разрешённых пакетов и сколько вызовов в файле всего.
func consoleCalls(pkg, file string, f *ast.File) ([]string, int) {
	_, allowed := consoleCallers[pkg]
	var out []string
	n := 0
	ast.Inspect(f, func(node ast.Node) bool {
		if s, ok := node.(*ast.SelectorExpr); ok && s.Sel.Name == "ConsoleActor" {
			n++
			if !allowed {
				out = append(out, file+": ConsoleActor вне "+strings.Join(slices.Sorted(mapKeys(consoleCallers)), ", "))
			}
		}
		return true
	})
	return out, n
}

// TestArchActorCatch подкладывает сторожу Actor нарушения.
func TestArchActorCatch(t *testing.T) {
	const base = "type Actor struct{ tg int64 }\nfunc actorOf(tg int64) Actor { return Actor{tg: tg} }\n"
	cases := []struct{ name, src string }{
		{"открытое поле", "type Actor struct{ TG int64 }\n"},
		{"встроенное поле", "type Actor struct{ Admin }\n"},
		{"не структура", "type Actor int64\n"},
		{"литерал мимо actorOf", base + "func (c *Core) Buy() { _ = Actor{tg: 5} }"},
		{"actorOf из сценария", base + "func (c *Core) Buy(tg int64) { _ = actorOf(tg) }"},
		{"actorOf значением", base + "func (c *Core) Buy() { f := actorOf; _ = f }"},
		{"новый вход без причины", base + "func (c *Core) AnyActor(tg int64) Actor { return Actor{} }"},
		{"нет типа", "func f() {}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package core\n"+tc.src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := actorViolations(map[string]*ast.File{"x.go": f}); len(got) == 0 {
				t.Fatalf("нарушение не найдено:\n%s", tc.src)
			}
		})
	}
	f, err := parser.ParseFile(token.NewFileSet(), "api/x.go", "package api\nfunc f() { _ = c.ConsoleActor() }", 0)
	if err != nil {
		t.Fatal(err)
	}
	if bad, _ := consoleCalls("api", "api/x.go", f); len(bad) == 0 {
		t.Fatal("ConsoleActor в API не найден")
	}
	if bad, n := consoleCalls("cmd/worker", "cmd/worker/x.go", f); len(bad) != 0 || n != 1 {
		t.Fatal("ConsoleActor в консольной команде считается нарушением")
	}
}
