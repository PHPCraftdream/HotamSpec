package gaps

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModelMap_NamesTheStateSeveralTestsWriteOut(t *testing.T) {
	t.Parallel()
	const lending = `Desk{Reader: Member{Loans: 1}, Row: 2}`
	twice := func(object string) string {
		return "func TestA() { use(" + object + ") }\nfunc TestB() { use(" + object + ") }\n"
	}
	for name, c := range map[string]struct{ test, want string }{
		"an object with a state":         {twice(`Member{Loans: 1, State: Held}`), "Member{Loans: 1, State: Held} is written out in TestA, TestB: name the state"},
		"an object holding another":      {twice(lending), lending + " is written out in TestA, TestB: name the state"},
		"three fields":                   {twice(`Route{1, 2, 3}`), "Route{1, 2, 3} is written out in TestA, TestB: name the state"},
		"an operand of two values":       {twice(`Sale{1000, 190}`), ""},
		"one field":                      {twice(`Member{State: Held}`), ""},
		"two different states":           {"func TestA() { use(Member{Loans: 1, State: Held}) }\nfunc TestB() { use(Member{Loans: 1, State: Open}) }\n", ""},
		"twice in one test":              {"func TestA() { use(" + lending + ", " + lending + ") }\n", ""},
		"a factory":                      {"func lending() Desk { return " + lending + " }\nfunc TestA() { use(lending()) }\nfunc TestB() { use(lending()) }\n", ""},
		"a factory one test goes around": {"func lending() Desk { return " + lending + " }\nfunc TestA() { use(" + lending + ") }\n", lending + " is written out in lending, TestA: name the state"},
	} {
		g := writeDemoDomain(t, demoModel, demoTest)
		if err := os.WriteFile(filepath.Join(g.DomainDir, "spec", "model", "states_test.go"), []byte("package model\n\n"+c.test), 0o644); err != nil {
			t.Fatal(err)
		}
		mm, err := BuildModelMap(g)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, h := range mm.Hints {
			if h.Code == CodeSharedState {
				got += h.Ref + " " + h.Text
			}
		}
		if (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: hint %q, want %q", name, got, c.want)
		}
		if c.want != "" && !strings.HasPrefix(got, "spec/model/states_test.go:3 ") {
			t.Errorf("%s: hint %q must name the first place", name, got)
		}
	}
}

// The packages that show how it is done: the engine's own atoms and the worked
// example of behaviour (docs/DESCRIBING-ANY-SPEC.md). They are held to the letter:
// two fields are enough, and a variable is no factory.
func TestSharedTestStatesHaveOneFactory(t *testing.T) {
	t.Parallel()
	for _, pkg := range []string{"internal/rules", "internal/freshness", "internal/localization", "cmd/hotam/testdata/corpus/worklog/spec/model"} {
		paths, err := filepath.Glob(filepath.Join("..", "..", filepath.FromSlash(pkg), "*_test.go"))
		if err != nil || len(paths) == 0 {
			t.Fatalf("%s: no test files: %v", pkg, err)
		}
		fset := token.NewFileSet()
		var files []*ast.File
		for _, path := range paths {
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			files = append(files, file)
		}
		for _, object := range writtenObjects(fset, files, func(string, string) bool { return false }) {
			if len(object.places) > 1 || object.variable {
				t.Errorf("%s: %s is written out in %s: build it in one function named after the state", object.at, object.text, strings.Join(object.places, ", "))
			}
		}
	}
}
