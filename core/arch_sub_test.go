package core_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Сторож правил подписки: срок, статус, докупленное, мягкий доступ и ждущую смену меняет только sub_rules.go,
// а хранилище заполняет эти поля только при чтении строки. Имена полей вроде ExpiresAt и Status есть и у других
// типов, поэтому проверка смотрит на типы (go/types), а не на имена.

const subRulesFile = "sub_rules.go"

// subRuleFields это поля Subscription, которые меняют только правила.
var subRuleFields = []string{"ExpiresAt", "Status", "ExtraDevices", "ExtraDevicesUntil", "ExtraTrafficBytes",
	"ExtraTrafficUntil", "GraceUntil", "GraceEndedAt", "NextTariffID", "NextDays", "NextPrice", "NextBuyID", "NextGift",
	"PaidDays", "PaidPrice"}

// storeSubReaders это функции хранилища, которые собирают подписку из строки базы.
var storeSubReaders = []string{"scanSub"}

const corePath = "github.com/32-Enterprise/worker/core"

func TestArchSubRules(t *testing.T) {
	fset := token.NewFileSet()
	coreFiles := parseTyped(t, fset, ".")
	storeFiles := parseTyped(t, fset, "../store")
	imp := exportImporter(t, fset, coreFiles, storeFiles)
	corePkg, coreInfo := typeCheck(t, fset, imp, corePath, coreFiles)
	fields := ruleFields(t, corePkg)
	for _, v := range subRuleViolations(fset, coreFiles, coreInfo, fields, func(file, _ string) bool { return file == subRulesFile }) {
		t.Errorf("ядро: %s", v)
	}
	withCore := importerFunc(func(path string) (*types.Package, error) {
		if path == corePath {
			return corePkg, nil
		}
		return imp.Import(path)
	})
	_, storeInfo := typeCheck(t, fset, withCore, "github.com/32-Enterprise/worker/store", storeFiles)
	reader := func(_, fn string) bool { return slices.Contains(storeSubReaders, fn) }
	for _, v := range subRuleViolations(fset, storeFiles, storeInfo, fields, reader) {
		t.Errorf("хранилище: %s", v)
	}
}

// TestArchSubRulesCatch подкладывает сторожу нарушения и требует, чтобы он их нашёл, а поля других типов
// с теми же именами и само место правил не трогал.
func TestArchSubRulesCatch(t *testing.T) {
	const head = `package core
import "time"
type SubStatus string
type Subscription struct {
	ExpiresAt, ExtraDevicesUntil, ExtraTrafficUntil, GraceUntil, GraceEndedAt time.Time
	Status SubStatus
	ExtraDevices, NextDays int
	ExtraTrafficBytes, NextTariffID, NextPrice, NextBuyID int64
	NextGift bool
}
type Promo struct{ ExpiresAt time.Time; Status string }
type wrap struct{ Subscription }
var now time.Time
`
	cases := []struct {
		name, file, src string
		caught          bool
	}{
		{"срок присвоением", "grant.go", `func f(s *Subscription) { s.ExpiresAt = now }`, true},
		{"срок устройств в копии", "gift.go", `func f(s Subscription) Subscription { s.ExtraDevicesUntil = now; return s }`, true},
		{"устройства ++", "addons.go", `func f(s *Subscription) { s.ExtraDevices++ }`, true},
		{"трафик +=", "addons.go", `func f(s *Subscription) { s.ExtraTrafficBytes += 1 }`, true},
		{"поле по адресу", "grace.go", `func f(s *Subscription) { p := &s.GraceUntil; _ = p }`, true},
		{"поле в литерале", "trial.go", `func f() Subscription { return Subscription{ExpiresAt: now} }`, true},
		{"литерал без имён", "trial.go", `func f() Subscription { return Subscription{now, now, now, now, now, "", 0, 0, 0, 0, 0, 0, false} }`, true},
		{"через встроенный тип", "plan.go", `func f(w *wrap) { w.Status = "active" }`, true},
		{"среди нескольких", "plan.go", `func f(s *Subscription) (a int) { a, s.NextTariffID = 1, 2; return }`, true},
		{"в range", "plan.go", `func f(s *Subscription, xs []int) { for _, s.NextDays = range xs {} }`, true},
		{"другой тип с тем же полем", "promo.go", `func f(p *Promo) { p.ExpiresAt, p.Status = now, "x"; _ = Promo{ExpiresAt: now} }`, false},
		{"само место правил", subRulesFile, `func (s *Subscription) f() { s.ExpiresAt, s.ExtraDevices = now, 1 }`, false},
		{"чтение поля", "buy.go", `func f(s Subscription) bool { return s.ExpiresAt.After(now) && s.ExtraDevices > 0 }`, false},
	}
	fset := token.NewFileSet()
	imp := exportImporter(t, fset, nil, nil)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(fset, tc.file, head+tc.src, 0)
			if err != nil {
				t.Fatal(err)
			}
			files := map[string]*ast.File{tc.file: f}
			pkg, info := typeCheck(t, fset, imp, corePath, files)
			got := subRuleViolations(fset, files, info, ruleFields(t, pkg), func(file, _ string) bool { return file == subRulesFile })
			if tc.caught && len(got) == 0 {
				t.Fatalf("нарушение не найдено:\n%s", tc.src)
			}
			if !tc.caught && len(got) > 0 {
				t.Fatalf("ложная тревога: %v", got)
			}
		})
	}
	// В хранилище подписку собирает только чтение строки.
	src := "package store\nimport \"time\"\ntype Subscription struct{ ExpiresAt time.Time }\n" +
		"func scanSub() (s Subscription) { s.ExpiresAt = time.Unix(0, 0); return }\n" +
		"func saveSub(s *Subscription) { s.ExpiresAt = time.Unix(0, 0) }\n"
	f, err := parser.ParseFile(fset, "subs.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*ast.File{"subs.go": f}
	pkg, info := typeCheck(t, fset, imp, "store", files)
	got := subRuleViolations(fset, files, info, ruleFields(t, pkg), func(_, fn string) bool { return slices.Contains(storeSubReaders, fn) })
	if len(got) != 1 || !strings.Contains(got[0], "saveSub") {
		t.Fatalf("в хранилище ждали одно нарушение в saveSub, нашли %v", got)
	}
}

// subRuleViolations находит, где поля правил подписки присваиваются, увеличиваются, отдаются по адресу или
// задаются в литерале вне разрешённых мест.
func subRuleViolations(fset *token.FileSet, files map[string]*ast.File, info *types.Info, fields map[*types.Var]bool,
	allowed func(file, fn string) bool) []string {
	var out []string
	isField := func(e ast.Expr) (string, bool) {
		sel, ok := ast.Unparen(e).(*ast.SelectorExpr)
		if !ok {
			return "", false
		}
		s, ok := info.Selections[sel]
		if !ok || s.Kind() != types.FieldVal {
			return "", false
		}
		v, _ := s.Obj().(*types.Var)
		return sel.Sel.Name, fields[v]
	}
	hasRuleField := func(typ types.Type) bool {
		st, ok := typ.Underlying().(*types.Struct)
		for i := 0; ok && i < st.NumFields(); i++ {
			if fields[st.Field(i)] {
				return true
			}
		}
		return false
	}
	eachNode(files, func(file, fn string, n ast.Node) {
		if allowed(file, fn) {
			return
		}
		report := func(name, how string) {
			out = append(out, fset.Position(n.Pos()).String()+": "+fn+" "+how+" "+name+" мимо "+subRulesFile)
		}
		check := func(how string, exprs ...ast.Expr) {
			for _, e := range exprs {
				if name, ok := isField(e); ok {
					report(name, how)
				}
			}
		}
		switch n := n.(type) {
		case *ast.AssignStmt:
			check("присваивает", n.Lhs...)
		case *ast.IncDecStmt:
			check("меняет", n.X)
		case *ast.RangeStmt:
			if n.Tok == token.ASSIGN {
				check("присваивает", n.Key, n.Value)
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND {
				check("отдаёт адрес", n.X)
			}
		case *ast.CompositeLit:
			tv, ok := info.Types[n]
			if !ok || !hasRuleField(tv.Type) {
				return
			}
			for _, el := range n.Elts {
				kv, ok := el.(*ast.KeyValueExpr)
				if !ok {
					report("поля", "задаёт литералом без имён")
					return
				}
				if id, ok := kv.Key.(*ast.Ident); ok {
					if v, _ := info.Uses[id].(*types.Var); fields[v] {
						report(id.Name, "задаёт литералом")
					}
				}
			}
		}
	})
	return out
}

// ruleFields это объекты полей правил у типа Subscription пакета.
func ruleFields(t *testing.T, pkg *types.Package) map[*types.Var]bool {
	t.Helper()
	obj := pkg.Scope().Lookup("Subscription")
	if obj == nil {
		t.Fatalf("в %s нет Subscription", pkg.Path())
	}
	st := obj.Type().Underlying().(*types.Struct)
	out := map[*types.Var]bool{}
	for i := range st.NumFields() {
		if f := st.Field(i); slices.Contains(subRuleFields, f.Name()) {
			out[f] = true
		}
	}
	if len(out) == 0 {
		t.Fatal("у Subscription нет полей правил")
	}
	return out
}

// parseTyped разбирает рабочие файлы пакета для проверки типов, в общем наборе позиций.
func parseTyped(t *testing.T, fset *token.FileSet, dir string) map[string]*ast.File {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*ast.File{}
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
	return out
}

func typeCheck(t *testing.T, fset *token.FileSet, imp types.Importer, path string, files map[string]*ast.File) (*types.Package, *types.Info) {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	list := make([]*ast.File, 0, len(names))
	for _, name := range names {
		list = append(list, files[name])
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}}
	pkg, err := (&types.Config{Importer: imp}).Check(path, fset, list, info)
	if err != nil {
		t.Fatalf("типы %s: %v", path, err)
	}
	return pkg, info
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

// exportImporter читает типы зависимостей из данных компилятора, которые отдаёт go list -export (сборка из кэша).
// Ядро и хранилище проверяются из исходников, поэтому в список идут их импорты, кроме самого ядра.
func exportImporter(t *testing.T, fset *token.FileSet, sets ...map[string]*ast.File) types.Importer {
	t.Helper()
	paths := map[string]bool{"time": true}
	for _, files := range sets {
		for _, f := range files {
			for _, im := range f.Imports {
				if p, err := strconv.Unquote(im.Path.Value); err == nil && p != corePath {
					paths[p] = true
				}
			}
		}
	}
	args := []string{"list", "-export", "-deps", "-f", "{{.ImportPath}}\t{{.Export}}"}
	for p := range paths {
		args = append(args, p)
	}
	raw, err := exec.Command("go", args...).Output()
	if err != nil {
		t.Fatalf("go list -export: %v", err)
	}
	export := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if path, file, ok := strings.Cut(line, "\t"); ok && file != "" {
			export[path] = file
		}
	}
	return importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		file, ok := export[path]
		if !ok {
			return nil, os.ErrNotExist
		}
		return os.Open(file)
	})
}
