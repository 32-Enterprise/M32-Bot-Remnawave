package core_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"testing"
)

// actorLikeName это имя числа, за которым обычно стоит админ: actorTg, adminID, byTg. Такой параметр у функции
// ядра значит, что админ пришёл числом мимо Actor.
var actorLikeName = regexp.MustCompile(`(?i)^(actor|admin|by)`)

// Функция админа это ровно метод ядра с аргументом core.Actor. Каждый такой метод есть в таблице прав, каждая
// строка таблицы это метод с Actor, а админ числом (int64 с именем actor, admin, by) не проходит.
func TestPermTableByActor(t *testing.T) {
	for _, v := range actorSignatureViolations(parseDir(t, "."), permTable) {
		t.Error(v)
	}
}

func actorSignatureViolations[V any](files map[string]*ast.File, table map[string]V) []string {
	var out []string
	withActor := map[string]bool{}
	eachNode(files, func(file, _ string, n ast.Node) {
		fd, ok := n.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || !fd.Name.IsExported() || funcName(fd) != "Core."+fd.Name.Name {
			return
		}
		name := fd.Name.Name
		for _, p := range fd.Type.Params.List {
			if isIdent(p.Type, "Actor") {
				withActor[name] = true
			}
			if !isIdent(p.Type, "int64") {
				continue
			}
			for _, id := range p.Names {
				if actorLikeName.MatchString(id.Name) {
					out = append(out, file+" "+name+": админ числом "+id.Name+" int64, функция админа принимает core.Actor")
				}
			}
		}
		if _, ok := table[name]; withActor[name] && !ok {
			out = append(out, file+" "+name+": принимает Actor, а в таблице прав (permTable) её нет")
		}
	})
	for name := range table {
		if !withActor[name] {
			out = append(out, name+": в таблице прав, но не принимает core.Actor")
		}
	}
	return out
}

// TestPermTableByActorCatch подкладывает сторожу таблицы прав нарушения.
func TestPermTableByActorCatch(t *testing.T) {
	table := map[string]bool{"Grant": true}
	cases := []struct{ name, src string }{
		{"админ числом", "func (c *Core) Grant(ctx context.Context, a Actor) {}\nfunc (c *Core) Ban(ctx context.Context, actorTg, userID int64) {}"},
		{"by числом", "func (c *Core) Grant(ctx context.Context, a Actor) {}\nfunc (c *Core) Bind(ctx context.Context, chatID, byTg int64) {}"},
		{"Actor без таблицы", "func (c *Core) Grant(ctx context.Context, a Actor) {}\nfunc (c *Core) Ban(ctx context.Context, a Actor) {}"},
		{"в таблице без Actor", "func (c *Core) Grant(ctx context.Context, tg int64) {}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package core\n"+tc.src, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := actorSignatureViolations(map[string]*ast.File{"x.go": f}, table); len(got) == 0 {
				t.Fatalf("нарушение не найдено:\n%s", tc.src)
			}
		})
	}
	ok := "func (c *Core) Grant(ctx context.Context, a Actor, userID int64) {}\nfunc (c *Core) AnswerConfirm(ctx context.Context, id, pressedBy int64) {}"
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package core\n"+ok, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := actorSignatureViolations(map[string]*ast.File{"x.go": f}, table); len(got) != 0 {
		t.Fatalf("ложная тревога: %v", got)
	}
}
