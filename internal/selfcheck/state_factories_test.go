package selfcheck

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The packages that show how it is done: the engine's own atoms and the worked
// example of behaviour (docs/DESCRIBING-ANY-SPEC.md).
var stateFactoryPackages = []string{
	"internal/rules", "internal/freshness", "internal/localization",
	"cmd/hotam/testdata/corpus/worklog/spec/model",
}

func TestSharedTestStatesHaveOneFactory(t *testing.T) {
	t.Parallel()
	for _, pkg := range stateFactoryPackages {
		if found := repeatedStates(collectGoFiles(t, []string{pkg}, true, true)); len(found) > 0 {
			t.Errorf("%s: build each of these in one function named after the state (R-shared-test-state-has-one-factory):\n%s", pkg, strings.Join(found, "\n"))
		}
	}
}

func TestRepeatedStatesAreFound(t *testing.T) {
	t.Parallel()
	const lone = "package p\n\nfunc TestA() { use(Work{Next: 1, Rest: 2}) }\n"
	for name, c := range map[string]struct {
		source string
		want   int
	}{
		"one test":            {lone, 0},
		"two tests":           {lone + "func TestB() { use(Work{Next: 1, Rest: 2}) }\n", 1},
		"two different":       {lone + "func TestB() { use(Work{Next: 1, Rest: 3}) }\n", 0},
		"one short value":     {"package p\n\nfunc TestA() { use(Year{1}) }\nfunc TestB() { use(Year{1}) }\n", 0},
		"a shared variable":   {"package p\n\nvar busy = Work{Next: 1, Rest: 2}\n", 1},
		"a factory, two uses": {"package p\n\nfunc busy() Work { return Work{Next: 1, Rest: 2} }\nfunc TestA() { use(busy()) }\nfunc TestB() { use(busy()) }\n", 0},
	} {
		file, err := parser.ParseFile(token.NewFileSet(), "p_test.go", c.source, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := repeatedStates([]goFileInfo{{path: "p_test.go", ast: file}}); len(got) != c.want {
			t.Errorf("%s: found %q, want %d", name, got, c.want)
		}
	}
}

// repeatedStates lists the objects of two or more fields that several functions of
// the test files write out, or that a variable of the package holds.
func repeatedStates(files []goFileInfo) []string {
	places := map[string][]string{}
	for _, file := range files {
		if !strings.HasSuffix(file.path, "_test.go") {
			continue
		}
		for _, decl := range file.ast.Decls {
			place := "a package variable of " + filepath.Base(file.path)
			shared := true
			if fn, ok := decl.(*ast.FuncDecl); ok {
				place, shared = fn.Name.Name, false
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				object, ok := n.(*ast.CompositeLit)
				if !ok || len(object.Elts) < 2 {
					return true
				}
				if _, named := object.Type.(*ast.Ident); !named {
					return true
				}
				var text bytes.Buffer
				_ = printer.Fprint(&text, token.NewFileSet(), object)
				if !slices.Contains(places[text.String()], place) {
					places[text.String()] = append(places[text.String()], place)
				}
				if shared {
					places[text.String()] = append(places[text.String()], "every test that reads it")
				}
				return true
			})
		}
	}
	var out []string
	for text, where := range places {
		if len(where) > 1 {
			out = append(out, text+" in "+strings.Join(where, ", "))
		}
	}
	slices.Sort(out)
	return out
}
