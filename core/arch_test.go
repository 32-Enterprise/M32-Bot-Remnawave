package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/settings"
)

// Архитектурный сторож: законы AGENTS.md, которые раньше держались на дисциплине, проверяются разбором исходников.
// Каждая проверка это функция над разобранными файлами: на настоящем коде она молчит, а таблица
// TestArchGuardsCatch подкладывает ей нарушение и требует, чтобы она его нашла.

// ledgerFunc это единственное место ядра, которое пишет строку истории денег и меняет баланс. Зовут его только
// credit и debit.
const ledgerFile, ledgerFunc = "ledger.go", "post"

var ledgerCallers = []string{"credit", "debit"}

// panelWriters это функции исполнения очереди, которые меняют панель, и методы, которые им можно звать.
var panelWriters = map[string][]string{
	"Core.syncSub":      {"Sync"},
	"Core.resetTraffic": {"ResetTraffic"},
	"Core.runPanelOp":   {"DeleteDevice", "ResetDevices", "RevokeLink"},
}

// panelWriterCallers это кто зовёт исполнителей: только разбор задачи очереди.
var panelWriterCallers = map[string][]string{
	"Core.syncSub":      {"runPanelSync"},
	"Core.resetTraffic": {"runPanelSync"},
	"runPanelSync":      {"Core.runTask"},
	"Core.runPanelOp":   {"runPanelOpTask", "Core.runQueuedOp"},
	"runPanelOpTask":    {"Core.runTask"},
	// runQueuedOp исполняет задачу, уже записанную в очередь вместе с действием (queuePanelOp), чтобы абонент
	// сразу увидел итог; зовут его сценарии, но панель он меняет только по записанной задаче.
}

// panelReads это чтения панели вне очереди: функция, метод и почему так можно.
var panelReads = map[string]struct{ method, why string }{
	"Core.keepSquads":      {"Get", "перед синхронизацией читает сквады, чтобы не стереть чужие"},
	"Core.Devices":         {"Devices", "список устройств абонента показывается как есть"},
	"Core.RenameDevice":    {"Devices", "имя даётся только устройству, которое есть в панели"},
	"Core.importPanel":     {"EachUser", "импорт читает панель, а пишет только в базу"},
	"Core.botPanel":        {"EachUser", "переезд из бота читает пользователей панели по UUID подписок, а пишет только в базу"},
	"Core.Reconcile":       {"Get", "сверка читает панель и ставит синхронизацию в очередь"},
	"Core.PanelSquads":     {"SquadLister", "список сквадов для выбора в тарифе"},
	"Core.runConnectCheck": {"Get", "проверка подключения из очереди читает первое подключение, а пишет только напоминание"},
	"Core.extMove":         {"Entry", "переезд со своего сайта читает пользователя панели, а пишет только в базу"},
	"Core.MarkConnected":   {"Get", "отметка подключения читает первое подключение, а пишет только в базу"},
}

// cfgMethods это методы настроек, ключ которых должен быть в реестре.
var cfgMethods = map[string]bool{"Int": true, "Bool": true, "String": true, "Duration": true, "Money": true, "Secret": true}

func TestArchCore(t *testing.T) {
	core := parseDir(t, ".")
	store := parseDir(t, "../store")
	reg := map[string]bool{}
	for _, d := range settings.Registry() {
		reg[d.Key] = true
	}
	suffixes := gatewaySuffixes(t, parseDir(t, "../settings"))
	for name, got := range map[string][]string{
		"деньги":    ledgerViolations(core),
		"баланс":    storeBalanceViolations(store),
		"панель":    panelViolations(core),
		"время":     clockViolations(core),
		"настройки": settingsViolations(core, reg, suffixes),
		"слои":      importViolations(t),
	} {
		for _, v := range got {
			t.Errorf("%s: %s", name, v)
		}
	}
}

// TestArchGuardsCatch подкладывает каждой проверке нарушение: сторож, который ничего не ловит, хуже, чем никакого.
func TestArchGuardsCatch(t *testing.T) {
	reg := map[string]bool{"trial.days": true}
	suffixes := map[string]bool{".enabled": true}
	cases := []struct {
		name, file, src string
		check           func(map[string]*ast.File) []string
	}{
		{"AddLedger мимо post", "buy.go", `func (c *Core) f(tx Tx) { tx.AddLedger(LedgerEntry{}) }`, ledgerViolations},
		{"AddLedger значением", "buy.go", `func f(tx Tx) { g := tx.AddLedger; _ = g }`, ledgerViolations},
		{"post мимо credit и debit", "buy.go", `func f(tx Tx) { post(tx, now, entry{}, true) }`, ledgerViolations},
		{"причина строкой", "buy.go", `func f(tx Tx) { debit(tx, now, entry{Reason: "buy", Ref: RefTariff}) }`, ledgerViolations},
		{"вид строкой", "buy.go", `func f(tx Tx) { credit(tx, now, entry{Reason: ReasonPromo, Ref: "promo"}) }`, ledgerViolations},
		{"баланс SQL", "users.go", "func f() { q(`UPDATE users SET balance = 0`) }", storeBalanceViolations},
		{"панель из сценария", "buy.go", `func (c *Core) Buy() { c.panel.Sync(ctx, u) }`, panelViolations},
		{"чужой метод исполнителя", "panel.go", `func (c *Core) syncSub() { c.panel.RevokeLink(ctx, r) }`, panelViolations},
		{"исполнитель из сценария", "buy.go", `func (c *Core) Buy() { c.syncSub(ctx, 1) }`, panelViolations},
		{"панель наружу", "buy.go", `func (c *Core) Buy() { p := c.panel; _ = p }`, panelViolations},
		{"чтение без причины", "buy.go", `func (c *Core) Buy() { c.panel.Get(ctx, r) }`, panelViolations},
		{"time.Now", "buy.go", `func f() { _ = time.Now() }`, clockViolations},
		{"time.Since", "buy.go", `func f() { _ = time.Since(x) }`, clockViolations},
		{"time под другим именем", "buy.go", "import tm \"time\"\nfunc f() { _ = tm.Now() }", clockViolations},
		{"ключ с опечаткой", "trial.go", `func (c *Core) f() { c.cfg.Int("trial.dayz") }`, settingsChecker(reg, suffixes)},
		{"ключ кассы с опечаткой", "pay.go", `func (c *Core) f() { c.cfg.Bool(n + ".enabeld") }`, settingsChecker(reg, suffixes)},
		{"ключ переменной", "pay.go", `func (c *Core) f() { c.cfg.Bool(k) }`, settingsChecker(reg, suffixes)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.src
			if !strings.HasPrefix(src, "import") {
				src = "import \"time\"\nvar _ = time.Second\n" + src
			}
			f, err := parser.ParseFile(token.NewFileSet(), tc.file, "package core\n"+src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := tc.check(map[string]*ast.File{tc.file: f}); len(got) == 0 {
				t.Fatalf("нарушение не найдено:\n%s", tc.src)
			}
		})
	}
}

// parseDir разбирает рабочие файлы пакета, без тестов.
func parseDir(t *testing.T, dir string) map[string]*ast.File {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*ast.File{}
	fset := token.NewFileSet()
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		out[filepath.Base(name)] = f
	}
	if len(out) == 0 {
		t.Fatalf("в %s нет файлов", dir)
	}
	return out
}

// eachNode обходит все узлы с именем файла и функции, в которой узел лежит ("" вне функций).
// Имя метода пишется с типом получателя: "Core.syncSub".
func eachNode(files map[string]*ast.File, visit func(file, fn string, n ast.Node)) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		for _, d := range files[name].Decls {
			fn := ""
			if fd, ok := d.(*ast.FuncDecl); ok {
				fn = funcName(fd)
			}
			ast.Inspect(d, func(n ast.Node) bool {
				if n != nil {
					visit(name, fn, n)
				}
				return true
			})
		}
	}
}

func funcName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	typ := fd.Recv.List[0].Type
	if s, ok := typ.(*ast.StarExpr); ok {
		typ = s.X
	}
	if id, ok := typ.(*ast.Ident); ok {
		return id.Name + "." + fd.Name.Name
	}
	return fd.Name.Name
}

// calleeName это имя вызываемой функции: f(...) даёт "f", c.f(...) даёт "Core.f" (получатель в ядре всегда *Core).
func calleeName(call *ast.CallExpr) string {
	switch f := call.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && x.Name == "c" {
			return "Core." + f.Sel.Name
		}
	}
	return ""
}

// ledgerViolations: AddLedger зовёт только post, post только credit и debit, причина и вид в entry не строкой,
// а константой (строку проверила бы только таблица moneyRules во время работы). Поле Balance у User ядро может
// менять в памяти сколько угодно: в базу баланс пишет только AddLedger (storeBalanceViolations).
func ledgerViolations(files map[string]*ast.File) []string {
	var out []string
	found := false
	eachNode(files, func(file, fn string, n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if n.Sel.Name == "AddLedger" {
				found = true
				if file != ledgerFile || fn != ledgerFunc {
					out = append(out, file+" "+fn+": AddLedger мимо "+ledgerFunc)
				}
			}
		case *ast.CallExpr:
			if id, ok := n.Fun.(*ast.Ident); ok && id.Name == ledgerFunc && !slices.Contains(ledgerCallers, fn) {
				out = append(out, file+" "+fn+": "+ledgerFunc+" мимо credit и debit")
			}
		case *ast.CompositeLit:
			if id, ok := n.Type.(*ast.Ident); ok && id.Name == "entry" {
				for _, el := range n.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					k, _ := kv.Key.(*ast.Ident)
					if _, lit := kv.Value.(*ast.BasicLit); lit && k != nil && (k.Name == "Reason" || k.Name == "Ref") {
						out = append(out, file+" "+fn+": "+k.Name+" строкой, а не константой")
					}
				}
			}
		}
	})
	if !found {
		out = append(out, "AddLedger не найден: сторож смотрит не туда")
	}
	return out
}

// balanceSQL ловит запись баланса в SQL: UPDATE ... balance = и INSERT в users со столбцом balance.
var balanceSQL = regexp.MustCompile(`(?is)\bbalance\s*=|insert\s+into\s+users\b[^;]*\bbalance\b`)

// storeBalanceViolations: в store баланс пишет только AddLedger. Inspector.SetUser подменяет строку абонента
// для тестов ядра на SQLite и рабочим кодом не зовётся.
func storeBalanceViolations(files map[string]*ast.File) []string {
	allowed := map[string]bool{"core.go coreTx.AddLedger": true, "inspect.go Inspector.SetUser": true}
	var out []string
	eachNode(files, func(file, fn string, n ast.Node) {
		lit, ok := n.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING || !balanceSQL.MatchString(lit.Value) || allowed[file+" "+fn] {
			return
		}
		out = append(out, file+" "+fn+": баланс пишется мимо AddLedger")
	})
	return out
}

// panelViolations: меняют панель только исполнители очереди, их зовёт только разбор задачи, чтения по списку.
func panelViolations(files map[string]*ast.File) []string {
	var out []string
	used := map[*ast.SelectorExpr]bool{} // c.panel, у которого взяли метод или проверили тип
	var all []*ast.SelectorExpr
	var where []string
	eachNode(files, func(file, fn string, n ast.Node) {
		at := file + " " + fn
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if isPanelField(n.X) {
				used[n.X.(*ast.SelectorExpr)] = true
				out = append(out, panelCall(at, fn, n.Sel.Name)...)
			}
			if isPanelField(n) {
				all, where = append(all, n), append(where, at)
			}
		case *ast.TypeAssertExpr:
			if isPanelField(n.X) {
				used[n.X.(*ast.SelectorExpr)] = true
				id, _ := n.Type.(*ast.Ident)
				if id == nil || panelReads[fn].method != id.Name {
					out = append(out, at+": проверка типа панели без причины в panelReads")
				}
			}
		case *ast.CallExpr:
			callee := calleeName(n)
			if callers, ok := panelWriterCallers[callee]; ok && !slices.Contains(callers, fn) {
				out = append(out, at+": зовёт исполнителя очереди "+callee)
			}
		}
	})
	for i, s := range all {
		if !used[s] {
			out = append(out, where[i]+": панель уходит из ядра значением")
		}
	}
	return out
}

func panelCall(at, fn, method string) []string {
	if allowed, ok := panelWriters[fn]; ok {
		if slices.Contains(allowed, method) {
			return nil
		}
		return []string{at + ": исполнитель зовёт чужой метод панели " + method}
	}
	if panelReads[fn].method == method {
		return nil
	}
	return []string{at + ": панель." + method + " вне исполнения очереди и без причины в panelReads"}
}

func isPanelField(e ast.Expr) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != "panel" {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == "c"
}

// clockViolations: время ядро берёт у Clock, time.Now только в SystemClock.Now.
func clockViolations(files map[string]*ast.File) []string {
	banned := map[string]bool{"Now": true, "Since": true, "Until": true}
	var out []string
	for name, f := range files {
		pkg := importName(f, "time")
		if pkg == "" {
			continue
		}
		eachNode(map[string]*ast.File{name: f}, func(file, fn string, n ast.Node) {
			s, ok := n.(*ast.SelectorExpr)
			if !ok || !banned[s.Sel.Name] || fn == "SystemClock.Now" {
				return
			}
			if x, ok := s.X.(*ast.Ident); ok && x.Name == pkg {
				out = append(out, file+" "+fn+": time."+s.Sel.Name+" вместо Clock")
			}
		})
	}
	return out
}

func importName(f *ast.File, path string) string {
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p != path {
			continue
		}
		if im.Name != nil {
			return im.Name.Name
		}
		return filepath.Base(p)
	}
	return ""
}

func settingsChecker(reg, suffixes map[string]bool) func(map[string]*ast.File) []string {
	return func(files map[string]*ast.File) []string { return settingsViolations(files, reg, suffixes) }
}

// settingsViolations: каждый ключ, который ядро читает из настроек, есть в реестре. Ключ кассы собирается
// из имени кассы и хвоста, хвост должен быть из общих настроек касс (settings.AddGateway).
func settingsViolations(files map[string]*ast.File, reg, suffixes map[string]bool) []string {
	var out []string
	seen := 0
	eachNode(files, func(file, fn string, n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return
		}
		s, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !cfgMethods[s.Sel.Name] || !isCfg(s.X) {
			return
		}
		seen++
		at := file + " " + fn + ": "
		switch a := call.Args[0].(type) {
		case *ast.BasicLit:
			if k, _ := strconv.Unquote(a.Value); !reg[k] {
				out = append(out, at+"ключа "+a.Value+" нет в реестре настроек")
			}
		case *ast.BinaryExpr:
			lit, ok := a.Y.(*ast.BasicLit)
			if k, _ := strconv.Unquote(litValue(lit)); !ok || a.Op != token.ADD || !suffixes[k] {
				out = append(out, at+"ключ кассы с хвостом не из общих настроек касс")
			}
		default:
			out = append(out, at+"ключ настройки не строкой, проверить нельзя")
		}
	})
	if seen == 0 {
		out = append(out, "ни одного чтения c.cfg: сторож смотрит не туда")
	}
	return out
}

func litValue(l *ast.BasicLit) string {
	if l == nil {
		return ""
	}
	return l.Value
}

func isCfg(e ast.Expr) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != "cfg" {
		return false
	}
	x, ok := s.X.(*ast.Ident)
	return ok && x.Name == "c"
}

// gatewaySuffixes достаёт хвосты общих настроек кассы из settings.gatewayDefs: name + ".enabled" и так далее.
func gatewaySuffixes(t *testing.T, files map[string]*ast.File) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	eachNode(files, func(_, fn string, n ast.Node) {
		b, ok := n.(*ast.BinaryExpr)
		if fn != "gatewayDefs" || !ok {
			return
		}
		if x, ok := b.X.(*ast.Ident); ok && x.Name == "name" {
			if k, err := strconv.Unquote(litValue(asLit(b.Y))); err == nil {
				out[k] = true
			}
		}
	})
	if len(out) == 0 {
		t.Fatal("в settings.gatewayDefs не найдено ни одного ключа кассы")
	}
	return out
}

func asLit(e ast.Expr) *ast.BasicLit {
	l, _ := e.(*ast.BasicLit)
	return l
}

// importViolations: ядро не знает про store, панель, кассы и Telegram; бот и API не ходят в базу мимо ядра.
func importViolations(t *testing.T) []string {
	const mod = "github.com/32-Enterprise/worker/"
	rules := map[string]func(string) bool{
		".": func(p string) bool {
			return strings.HasPrefix(p, mod) && p != mod+"settings" && p != mod+"texts"
		},
		"../bot": func(p string) bool { return p == mod+"store" },
		"../api": func(p string) bool { return p == mod+"store" },
	}
	var out []string
	for dir, bad := range rules {
		if _, err := os.Stat(dir); err != nil {
			t.Fatal(err)
		}
		for name, f := range parseDir(t, dir) {
			for _, im := range f.Imports {
				if p, _ := strconv.Unquote(im.Path.Value); bad(p) {
					out = append(out, dir+"/"+name+": импорт "+p)
				}
			}
		}
	}
	return out
}
