package gaps

import (
	"encoding/json"
	"fmt"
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
		"the same words, other values":   {"func TestA() { next := 1; use(Route{next, 2, 3}) }\nfunc TestB(next int) { use(Route{next, 2, 3}) }\n", ""},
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
// two fields are enough, and no variable of the package keeps an object, a slice or
// a map, written out or built by a function of the tests. That two calls share nothing
// is shown by the example itself (TestStatesAreBuiltAnew).
func TestSharedTestStatesHaveOneFactory(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../domains/hotam-spec-self/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Packages []string `json:"self_executing_atom_packages"`
	}
	if err := json.Unmarshal(raw, &manifest); err != nil || len(manifest.Packages) == 0 {
		t.Fatalf("no atom packages in the manifest: %v", err)
	}
	for _, pkg := range append(manifest.Packages, "cmd/hotam/testdata/corpus/worklog/spec/model") {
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
		for _, problem := range unsharedStateProblems(fset, files) {
			t.Error(problem)
		}
	}
}

func TestUnsharedStatesAreHeldToTheLetter(t *testing.T) {
	t.Parallel()
	const uses = "func TestA() { use(free()) }\nfunc TestB() { use(free()) }\n"
	for name, c := range map[string]struct {
		source string
		want   int
	}{
		"a factory":                 {"func free() Work { return Work{Next: 1, Rest: []Task{{}}} }\n" + uses, 0},
		"a shared slice inside one": {"var rest = []Task{{}, {}}\nfunc free() Work { return Work{Next: 1, Rest: rest} }\n" + uses, 1},
		"a shared map inside one":   {"var rest = make(map[int]Task)\nfunc free() Work { return Work{Next: 1, Rest: rest} }\n" + uses, 1},
		"a shared pointer":          {"var rest = &Task{}\nfunc free() Work { return Work{Next: 1, Rest: rest} }\n" + uses, 1},
		"a shared slice by a call":  {"func tasks() []Task { return []Task{{}, {}} }\nvar rest = tasks()\nfunc free() Work { return Work{Next: 1, Rest: rest} }\n" + uses, 1},
		"a variable":                {"var free = Work{Next: 1, Rest: 2}\nfunc TestA() { use(free) }\n", 1},
		"two fields, twice":         {"func TestA() { use(Sale{1, 2}) }\nfunc TestB() { use(Sale{1, 2}) }\n", 1},
		"a pattern":                 {"var verb = regexp.MustCompile(`%d`)\nconst limit = 3\n" + uses, 0},
	} {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, "p_test.go", "package p\n\n"+c.source, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := unsharedStateProblems(fset, []*ast.File{file}); len(got) != c.want {
			t.Errorf("%s: %q, want %d", name, got, c.want)
		}
	}
}

func unsharedStateProblems(fset *token.FileSet, files []*ast.File) []string {
	var out []string
	for _, object := range writtenObjects(fset, files, func(string, string) bool { return false }) {
		if len(object.places) > 1 {
			out = append(out, fmt.Sprintf("%s: %s is written out in %s: build it in one function named after the state", object.at, object.text, strings.Join(object.places, ", ")))
		}
	}
	builders := map[string]bool{"make": true, "new": true}
	for _, file := range files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
				builders[fn.Name.Name] = true
			}
		}
	}
	for _, file := range files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			ast.Inspect(gen, func(n ast.Node) bool {
				_, literal := n.(*ast.CompositeLit)
				call, isCall := n.(*ast.CallExpr)
				if isCall {
					made, ok := call.Fun.(*ast.Ident)
					literal = ok && builders[made.Name]
				}
				if literal {
					out = append(out, fmt.Sprintf("%s: a package variable is shared by every test: build the object in a function", fset.Position(n.Pos())))
				}
				return !literal
			})
		}
	}
	return out
}
