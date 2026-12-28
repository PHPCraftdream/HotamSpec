package selfcheck

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

const splitLater = "composite: production reports its parts one by one; split in #163"

// atomsNotCalled lists the atoms production code does not call, each with why.
var atomsNotCalled = map[string]string{
	"internal/rules/conflict.go:Tension.IsVisible":           splitLater,
	"internal/rules/domain.go:Body.FitsStrictSize":           splitLater,
	"internal/rules/history.go:Revision.IsWellFormed":        splitLater,
	"internal/rules/record.go:Introduction.IsComplete":       splitLater,
	"internal/rules/record.go:Qualification.IsJustified":     splitLater,
	"internal/rules/record.go:Reading.IsComplete":            splitLater,
	"internal/rules/requirement.go:DecisionTag.IsWellPlaced": splitLater,
	"internal/rules/signoff.go:Testimony.IsAttributed":       splitLater,
	"internal/rules/stage.go:Passage.IsSigned":               splitLater,
	"internal/rules/stage.go:Postponement.IsExplained":       splitLater,
	"internal/localization/atoms.go:Catalog.Supported":       "zero-argument facade for the atom pipeline: production calls localization.Supported, the same single implementation",
	"internal/localization/atoms.go:Catalog.Translated":      "zero-argument facade for the atom pipeline: production calls localization.Lookup, whose error is the whole rule",
}

// TestEveryAtomIsCalledByProductionCode: a rule's method is the one production
// code runs, not a copy of its condition.
func TestEveryAtomIsCalledByProductionCode(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	raw, err := os.ReadFile(filepath.Join(root, "domains", "hotam-spec-self", "graph.json"))
	if err != nil {
		t.Fatal(err)
	}
	var graph struct {
		Requirements []struct {
			AtomDiscovered bool     `json:"atom_discovered"`
			ImplementedBy  []string `json:"implemented_by"`
		} `json:"requirements"`
	}
	if err := json.Unmarshal(raw, &graph); err != nil {
		t.Fatal(err)
	}
	var atoms []string
	for _, r := range graph.Requirements {
		if r.AtomDiscovered && len(r.ImplementedBy) > 0 {
			atoms = append(atoms, r.ImplementedBy[0])
		}
	}
	if len(atoms) == 0 {
		t.Fatal("no discovered atoms in graph.json")
	}
	declared, called, err := productionUse(root, modulePath, "cmd", "internal")
	if err != nil {
		t.Fatal(err)
	}
	for _, problem := range atomUseProblems(atoms, declared, called, atomsNotCalled) {
		t.Error(problem)
	}
}

func atomUseProblems(atoms []string, declared, called map[string]bool, exceptions map[string]string) []string {
	var out []string
	for _, atom := range atoms {
		_, excused := exceptions[atom]
		switch {
		case !declared[atom]:
			out = append(out, atom+": atom is not a declared method")
		case !called[atom] && !excused:
			out = append(out, atom+": no production code calls this atom; call it or add an exception with a reason")
		}
	}
	for atom, reason := range exceptions {
		switch {
		case strings.TrimSpace(reason) == "":
			out = append(out, atom+": exception without a reason")
		case !slices.Contains(atoms, atom):
			out = append(out, atom+": exception for something that is not an atom")
		case called[atom]:
			out = append(out, atom+": production code calls it now; drop the exception")
		}
	}
	sort.Strings(out)
	return out
}

// moduleSource type-checks a module from source, test files left out.
type moduleSource struct {
	root, path string
	fset       *token.FileSet
	std        types.Importer
	packages   map[string]*types.Package
	files      []*ast.File
	info       *types.Info
}

func (m *moduleSource) Import(path string) (*types.Package, error) {
	rel, own := strings.CutPrefix(path, m.path+"/")
	if !own {
		return m.std.Import(path)
	}
	if pkg := m.packages[path]; pkg != nil {
		return pkg, nil
	}
	dir := filepath.Join(m.root, filepath.FromSlash(rel))
	listed, err := build.Default.ImportDir(dir, 0)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, name := range listed.GoFiles {
		file, err := parser.ParseFile(m.fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	config := types.Config{Importer: m, Sizes: types.SizesFor("gc", build.Default.GOARCH)}
	pkg, err := config.Check(path, m.fset, files, m.info)
	if err != nil {
		return nil, err
	}
	m.packages[path] = pkg
	m.files = append(m.files, files...)
	return pkg, nil
}

func (m *moduleSource) loadTree(top string) error {
	return filepath.WalkDir(filepath.Join(m.root, top), func(dir string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if name := d.Name(); name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			return filepath.SkipDir
		}
		var noGo *build.NoGoError
		if _, err := build.Default.ImportDir(dir, 0); errors.As(err, &noGo) {
			return nil
		}
		rel, err := filepath.Rel(m.root, dir)
		if err != nil {
			return err
		}
		_, err = m.Import(m.path + "/" + filepath.ToSlash(rel))
		return err
	})
}

// key is the implemented_by form of a method, "" for anything else.
func (m *moduleSource) key(f *types.Func) string {
	recv := f.Signature().Recv()
	if recv == nil {
		return ""
	}
	typ := types.Unalias(recv.Type())
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(pointer.Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok {
		return ""
	}
	rel, err := filepath.Rel(m.root, m.fset.Position(f.Pos()).Filename)
	if err != nil {
		return ""
	}
	return filepath.ToSlash(rel) + ":" + named.Obj().Name() + "." + f.Name()
}

// productionUse reports the methods declared under tops and those reachable
// from main, init, package variables and Error methods. A reference counts as a
// call; an interface method reaches every implementation in the module. Methods
// only the standard library dispatches to (String, MarshalJSON) are not followed.
func productionUse(root, module string, tops ...string) (declared, called map[string]bool, err error) {
	fset := token.NewFileSet()
	m := &moduleSource{
		root: root, path: module, fset: fset,
		std:      importer.ForCompiler(fset, "source", nil),
		packages: map[string]*types.Package{},
		info:     &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}},
	}
	for _, top := range tops {
		if err := m.loadTree(top); err != nil {
			return nil, nil, err
		}
	}

	declared = map[string]bool{}
	uses := map[*types.Func][]*types.Func{}
	var queue []*types.Func
	collect := func(node ast.Node) []*types.Func {
		var out []*types.Func
		ast.Inspect(node, func(n ast.Node) bool {
			if ident, ok := n.(*ast.Ident); ok {
				if f, ok := m.info.Uses[ident].(*types.Func); ok {
					out = append(out, f.Origin())
				}
			}
			return true
		})
		return out
	}
	for _, file := range m.files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				f, ok := m.info.Defs[d.Name].(*types.Func)
				if !ok { // init has an object too; this is only a safeguard
					queue = append(queue, collect(d)...)
					continue
				}
				uses[f] = collect(d)
				if key := m.key(f); key != "" {
					declared[key] = true
				}
				if d.Recv == nil && (d.Name.Name == "init" || d.Name.Name == "main" && file.Name.Name == "main") {
					queue = append(queue, f)
				}
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					queue = append(queue, collect(d)...)
				}
			}
		}
	}

	var concrete []types.Type
	errorType := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	for _, pkg := range m.packages {
		for _, name := range pkg.Scope().Names() {
			obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)
			if !ok || obj.IsAlias() {
				continue
			}
			named, ok := obj.Type().(*types.Named)
			if !ok || named.TypeParams().Len() > 0 || types.IsInterface(named) {
				continue
			}
			pointer := types.NewPointer(named)
			concrete = append(concrete, pointer)
			if types.Implements(pointer, errorType) {
				method, _, _ := types.LookupFieldOrMethod(pointer, false, pkg, "Error")
				if f, ok := method.(*types.Func); ok {
					queue = append(queue, f)
				}
			}
		}
	}

	called = map[string]bool{}
	seen := map[*types.Func]bool{}
	for len(queue) > 0 {
		f := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if seen[f] {
			continue
		}
		seen[f] = true
		if key := m.key(f); key != "" {
			called[key] = true
		}
		queue = append(queue, uses[f]...)
		recv := f.Signature().Recv()
		if recv == nil {
			continue
		}
		iface, ok := recv.Type().Underlying().(*types.Interface)
		if !ok {
			continue
		}
		for _, typ := range concrete {
			if !types.Implements(typ, iface) {
				continue
			}
			method, _, _ := types.LookupFieldOrMethod(typ, false, f.Pkg(), f.Name())
			if impl, ok := method.(*types.Func); ok {
				queue = append(queue, impl.Origin())
			}
		}
	}
	return declared, called, nil
}

func fixtureUse(t *testing.T, files map[string]string) (declared, called map[string]bool) {
	t.Helper()
	root := t.TempDir()
	for name, src := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	declared, called, err := productionUse(root, "fixture", "cmd", "internal")
	if err != nil {
		t.Fatal(err)
	}
	return declared, called
}

func wantCalled(t *testing.T, declared, called map[string]bool, want map[string]bool) {
	t.Helper()
	for key, used := range want {
		if !declared[key] {
			t.Errorf("%s not declared", key)
		}
		if called[key] != used {
			t.Errorf("%s: called = %v, want %v", key, called[key], used)
		}
	}
}

func TestProductionUse_SameNameOtherType(t *testing.T) {
	t.Parallel()
	declared, called := fixtureUse(t, map[string]string{
		"internal/a/a.go": "package a\ntype A struct{}\nfunc (A) IsKnown() bool { return true }\ntype B struct{}\nfunc (B) IsKnown() bool { return true }\n",
		"cmd/x/main.go":   "package main\nimport \"fixture/internal/a\"\nfunc main() { _ = a.A{}.IsKnown() }\n",
	})
	wantCalled(t, declared, called, map[string]bool{
		"internal/a/a.go:A.IsKnown": true,
		"internal/a/a.go:B.IsKnown": false,
	})
}

func TestProductionUse_CallFromTestOnly(t *testing.T) {
	t.Parallel()
	declared, called := fixtureUse(t, map[string]string{
		"internal/a/a.go":      "package a\ntype A struct{}\nfunc (A) Holds() bool { return true }\n",
		"internal/a/a_test.go": "package a\nvar _ = A{}.Holds()\n",
		"cmd/x/main.go":        "package main\nimport _ \"fixture/internal/a\"\nfunc main() {}\n",
	})
	wantCalled(t, declared, called, map[string]bool{"internal/a/a.go:A.Holds": false})
}

func TestProductionUse_IndirectCalls(t *testing.T) {
	t.Parallel()
	declared, called := fixtureUse(t, map[string]string{
		"internal/a/a.go": `package a

type A struct{}

func (A) Inner() bool  { return true }
func (a A) Whole() bool { return a.Part() }
func (A) Part() bool   { return true }
func (A) Dead() bool   { return true }
func Run()             { helper() }
func helper()          { _ = A{}.Inner(); _ = A{}.Part() }
func Unused()          { _ = A{}.Dead() }

type Failure struct{}

func (*Failure) Error() string   { return (&Failure{}).Message() }
func (*Failure) Message() string { return "" }

type Check interface{ Passes() bool }
type C struct{}

func (C) Passes() bool { return true }
`,
		"cmd/x/main.go": "package main\nimport \"fixture/internal/a\"\nfunc main() { a.Run(); var c a.Check = a.C{}; _ = c.Passes() }\n",
	})
	wantCalled(t, declared, called, map[string]bool{
		"internal/a/a.go:A.Inner":         true,
		"internal/a/a.go:A.Part":          true,
		"internal/a/a.go:A.Whole":         false,
		"internal/a/a.go:A.Dead":          false,
		"internal/a/a.go:Failure.Message": true,
		"internal/a/a.go:C.Passes":        true,
	})
}

func TestAtomUseProblems(t *testing.T) {
	t.Parallel()
	atoms := []string{"used", "idle", "excused", "stale", "mute"}
	declared := map[string]bool{"used": true, "idle": true, "excused": true, "stale": true, "mute": true}
	called := map[string]bool{"used": true, "stale": true}
	got := atomUseProblems(atoms, declared, called, map[string]string{
		"excused": "why", "stale": "why", "mute": " ", "gone": "why",
	})
	var names []string
	for _, problem := range got {
		name, _, _ := strings.Cut(problem, ":")
		names = append(names, name)
	}
	if want := []string{"gone", "idle", "mute", "stale"}; !slices.Equal(names, want) {
		t.Fatalf("problems = %v, want one for each of %v", got, want)
	}
}
