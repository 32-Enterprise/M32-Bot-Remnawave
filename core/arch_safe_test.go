package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// Сторожа безопасных умолчаний: наружу и в базу уходит только свой текст ошибки.

func TestArchSafeDefaults(t *testing.T) {
	core := parseDir(t, ".")
	for name, got := range map[string][]string{
		"текст ошибки": errorTextViolations(core),
	} {
		for _, v := range got {
			t.Errorf("%s: %s", name, v)
		}
	}
}

func TestArchSafeDefaultsCatch(t *testing.T) {
	cases := []struct {
		name, src string
		check     func(map[string]*ast.File) []string
	}{
		{"чужой текст в пояснении", `func f(err error) error { return WithDetail(ErrInvalid, err.Error()) }`, errorTextViolations},
		{"чужой текст в пояснении через склейку", `func f(err error) error { return WithDetail(ErrInvalid, "x: "+err.Error()) }`, errorTextViolations},
		{"текст ошибки в очередь мимо shortErr", `func (c *Core) f(err error) { c.store.TaskFailed(ctx, 1, 1, now, err.Error()) }`, errorTextViolations},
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
}

// errorTextViolations ищет чужой текст ошибки там, где он уходит наружу или в базу: пояснение WithDetail
// не строится из err.Error(), а текст ошибки задачи очереди идёт только через shortErr.
func errorTextViolations(files map[string]*ast.File) []string {
	var out []string
	eachNode(files, func(file, fn string, n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}
		switch sel, _ := call.Fun.(*ast.SelectorExpr); {
		case calleeName(call) == "WithDetail" && len(call.Args) == 2 && callsError(call.Args[1]):
			out = append(out, file+": "+fn+" пишет в пояснение текст чужой ошибки")
		case sel != nil && sel.Sel.Name == "TaskFailed" && len(call.Args) > 0 && !isShortErr(call.Args[len(call.Args)-1]):
			out = append(out, file+": "+fn+" пишет текст ошибки задачи мимо shortErr")
		}
	})
	return out
}

// callsError говорит, что в выражении зовётся метод Error().
func callsError(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Error" && len(call.Args) == 0 {
				found = true
			}
		}
		return !found
	})
	return found
}

func isShortErr(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	return ok && calleeName(call) == "Core.shortErr"
}
