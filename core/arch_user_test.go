package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"sort"
	"strconv"
	"testing"
)

// Сторожа входа абонента: действия абонента идут через asUser, денежные с ключом повтора.

// userChecks это проверки входа абонента и кто может их звать: всё остальное идёт через asUser.
var userChecks = map[string][]string{
	"Core.serving":        {"Core.Serving"},
	"Core.maintenanceFor": {"Core.serving", "Core.asUser"},
}

// moneyByEvent это экспортированные методы ядра, которые двигают деньги без ключа запроса и без Actor: повтор
// у них держит номер события, а не ключ.
var moneyByEvent = map[string]string{
	"ApplyPromo":        "промокод: повтор держит отметка использования промокода абонентом",
	"ClaimGift":         "получение подарка: повтор держит номер подарка",
	"CancelGift":        "отмена подарка: возврат держит номер подарка",
	"MyPayment":         "проверка оплаты абонентом: зачисление держит номер платежа",
	"Credit":            "вебхук кассы: зачисление держит номер платежа",
	"CreditOwn":         "оплата Stars через бота: зачисление держит номер платежа",
	"ChargeRecurring":   "списание автоплатежа звёздами: повтор держит номер списания Telegram",
	"ChargeDue":         "воркер автоплатежа: повтор держит номер попытки",
	"AutoRenewDue":      "воркер автопродления: повтор держит срок и время правки подписки",
	"ExpireDue":         "воркер окончания: смена тарифа и возврат держат номер оплаты смены",
	"ReconcilePayments": "сверка с кассой: зачисление держит номер платежа",
	"RefundDueGifts":    "возврат незабранных подарков: держит номер подарка",
	"ExtPay":            "покупка на своём сайте: повтор держит номер платежа сайта (отметка ext_pay)",
	"ExtPayVoid":        "отмена покупки на сайте: возврат держит номер платежа сайта (отметка ext_pay_void)",
}

func TestArchUserEntry(t *testing.T) {
	core := parseDir(t, ".")
	for name, got := range map[string][]string{
		"вход абонента": userCheckViolations(core),
		"asUser":        asUserViolations(core),
		"деньги":        moneyEntryViolations(core, moneyByEvent),
	} {
		for _, v := range got {
			t.Errorf("%s: %s", name, v)
		}
	}
}

func TestArchUserEntryCatch(t *testing.T) {
	money := func(f map[string]*ast.File) []string { return moneyEntryViolations(f, map[string]string{}) }
	cases := []struct {
		name, src string
		check     func(map[string]*ast.File) []string
	}{
		{"техработы мимо asUser", `func (c *Core) Trial(ctx context.Context, id int64) error { return c.serving(ctx, id) }`, userCheckViolations},
		{"правило техработ мимо asUser", `func (c *Core) f(tx Tx, u User) error { return c.maintenanceFor(tx, u) }`, userCheckViolations},
		{"вид действия переменной", `func (c *Core) Buy(ctx context.Context, id int64, key string) error { return c.asUser(ctx, id, act, key, nil) }`, asUserViolations},
		{"денежное без ключа", `func (c *Core) Buy(ctx context.Context, id int64) error { return c.asUser(ctx, id, userAct{kind: "buy"}, "", nil) }`, asUserViolations},
		{"денежное с ключом из воздуха", `func (c *Core) Buy(ctx context.Context, id int64) error { return c.asUser(ctx, id, userAct{kind: "buy"}, "k", nil) }`, asUserViolations},
		{"ключ без денег", `func (c *Core) Trial(ctx context.Context, id int64, key string) error { return c.asUser(ctx, id, userAct{}, key, nil) }`, asUserViolations},
		{"деньги без ключа и без asUser", `func (c *Core) Pay(ctx context.Context, id int64) { debit(tx, now, entry{}) }`, money},
		{"деньги с ключом, но мимо asUser", `func (c *Core) Pay(ctx context.Context, id int64, key string) { c.pay(key) }
func (c *Core) pay(key string) { credit(tx, now, entry{Key: key}) }`, money},
		{"деньги с ключом, а asUser только пускает", `func (c *Core) Pay(ctx context.Context, id int64, key string) {
	c.asUser(ctx, id, userAct{}, "", nil)
	credit(tx, now, entry{Key: key})
}`, money},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package core\n"+tc.src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := tc.check(map[string]*ast.File{"x.go": f}); len(got) == 0 {
				t.Fatalf("нарушение не найдено:\n%s", tc.src)
			}
		})
	}
	// Метод из списка, который денег не двигает, тоже ошибка: список не копит устаревшие причины.
	f, _ := parser.ParseFile(token.NewFileSet(), "x.go", "package core\nfunc (c *Core) Quote() {}", 0)
	if got := moneyEntryViolations(map[string]*ast.File{"x.go": f}, map[string]string{"Quote": "x"}); len(got) == 0 {
		t.Fatal("устаревшая запись списка не найдена")
	}
}

// userCheckViolations: проверки входа абонента зовут только asUser и Serving.
func userCheckViolations(files map[string]*ast.File) []string {
	var out []string
	eachNode(files, func(file, fn string, n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}
		callers, guarded := userChecks[calleeName(call)]
		if guarded && !slices.Contains(callers, fn) {
			out = append(out, file+": "+fn+" зовёт "+calleeName(call)+" мимо asUser")
		}
	})
	return out
}

// asUserViolations: вид действия у asUser виден в месте вызова (литерал userAct). Денежное действие (есть kind)
// получает ключ параметром key string своей функции, а не строкой; действие без денег получает пустой ключ.
func asUserViolations(files map[string]*ast.File) []string {
	var out []string
	for name, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || calleeName(call) != "Core.asUser" {
					return true
				}
				at := name + ": " + funcName(fd)
				lit, ok := asUserAct(call)
				if !ok {
					out = append(out, at+": вид действия не литералом userAct, сторож его не видит")
					return true
				}
				money := hasField(lit, "kind")
				switch key := call.Args[3]; {
				case money && !isStringParam(fd, key):
					out = append(out, at+": денежное действие без ключа повтора из параметра key string")
				case !money && !isEmptyString(key):
					out = append(out, at+": ключ повтора у действия без денег")
				}
				return true
			})
		}
	}
	sort.Strings(out)
	return out
}

func hasField(lit *ast.CompositeLit, field string) bool {
	for _, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok && isIdent(kv.Key, field) {
			return true
		}
	}
	return false
}

// isStringParam говорит, что e это параметр key типа string функции fd.
func isStringParam(fd *ast.FuncDecl, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok || id.Name != "key" {
		return false
	}
	for _, p := range fd.Type.Params.List {
		for _, n := range p.Names {
			if n.Name == "key" && isIdent(p.Type, "string") {
				return true
			}
		}
	}
	return false
}

func isEmptyString(e ast.Expr) bool {
	l, ok := e.(*ast.BasicLit)
	if !ok || l.Kind != token.STRING {
		return false
	}
	s, err := strconv.Unquote(l.Value)
	return err == nil && s == ""
}

// moneyEntryViolations: экспортированный метод ядра, который двигает деньги (зовёт credit или debit сам или через
// свои функции), это функция админа (принимает Actor), действие абонента с ключом (параметр key string и путь
// через asUser) или метод из списка byEvent с причиной. Запись списка без денег тоже нарушение.
func moneyEntryViolations(files map[string]*ast.File, byEvent map[string]string) []string {
	calls := map[string]map[string]bool{}
	decls := map[string]*ast.FuncDecl{}
	eachNode(files, func(_, fn string, n ast.Node) {
		if fd, ok := n.(*ast.FuncDecl); ok {
			decls[funcName(fd)] = fd
		}
		call, ok := n.(*ast.CallExpr)
		if !ok || fn == "" {
			return
		}
		if calls[fn] == nil {
			calls[fn] = map[string]bool{}
		}
		calls[fn][calleeName(call)] = true
		if lit, ok := asUserAct(call); ok && hasField(lit, "kind") {
			calls[fn][moneyEntry] = true
		}
	})
	moves := reach(calls, "credit", "debit")
	entry := reach(calls, moneyEntry)
	var out []string
	for name, fd := range decls {
		if fd.Recv == nil || !fd.Name.IsExported() || name != "Core."+fd.Name.Name {
			continue
		}
		_, listed := byEvent[fd.Name.Name]
		switch {
		case !moves[name] && listed:
			out = append(out, fd.Name.Name+": в списке moneyByEvent, а денег не двигает")
		case !moves[name], listed, hasParamType(fd, "Actor"):
		case hasStringKey(fd) && entry[name]:
		default:
			out = append(out, fd.Name.Name+": двигает деньги без ключа повтора и без asUser: нужен key string и asUser "+
				"или причина в moneyByEvent")
		}
	}
	for name := range byEvent {
		if decls["Core."+name] == nil {
			out = append(out, name+": в списке moneyByEvent, а метода нет")
		}
	}
	sort.Strings(out)
	return out
}

// moneyEntry это вызов asUser с денежным видом действия (kind): ключ повтора проверен и записан в транзакции.
const moneyEntry = "asUser с ключом"

// asUserAct отдаёт литерал вида действия у вызова asUser.
func asUserAct(call *ast.CallExpr) (*ast.CompositeLit, bool) {
	if calleeName(call) != "Core.asUser" || len(call.Args) != 5 {
		return nil, false
	}
	lit, ok := call.Args[2].(*ast.CompositeLit)
	return lit, ok && isIdent(lit.Type, "userAct")
}

// reach отдаёт функции, из которых по вызовам внутри ядра доходят до одной из целей.
func reach(calls map[string]map[string]bool, targets ...string) map[string]bool {
	got := map[string]bool{}
	for _, t := range targets {
		got[t] = true
	}
	for changed := true; changed; {
		changed = false
		for fn, cs := range calls {
			if got[fn] {
				continue
			}
			for c := range cs {
				if got[c] {
					got[fn], changed = true, true
					break
				}
			}
		}
	}
	return got
}

func hasParamType(fd *ast.FuncDecl, typ string) bool {
	for _, p := range fd.Type.Params.List {
		if isIdent(p.Type, typ) {
			return true
		}
	}
	return false
}

func hasStringKey(fd *ast.FuncDecl) bool {
	for _, p := range fd.Type.Params.List {
		for _, n := range p.Names {
			if n.Name == "key" && isIdent(p.Type, "string") {
				return true
			}
		}
	}
	return false
}
