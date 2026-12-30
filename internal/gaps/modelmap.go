package gaps

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Model-map hint codes.
const (
	CodeFieldUnread        = "field-unread"
	CodeStateUnreached     = "state-unreached"
	CodeOperationUnguarded = "operation-unguarded"
	CodeSharedState        = "shared-state"
)

// ModelMap is the structure of the atom packages at a glance: for each type,
// its fields and the atoms that read them, and the holes of that structure.
// It is static: no test runs.
type ModelMap struct {
	Types []ModelType `json:"types"`
	Hints []Hint      `json:"hints"`
}

// ModelType is one struct type of an atom package.
type ModelType struct {
	Name   string       `json:"name"`
	File   string       `json:"file"`
	Fields []ModelField `json:"fields"`
	// Atoms are the requirement IDs whose atom is a method of this type.
	Atoms []string `json:"atoms,omitempty"`
}

// ModelField is one field and the requirements whose atoms read it.
type ModelField struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	ReadBy  []string `json:"read_by,omitempty"`
	Unread  bool     `json:"unread,omitempty"`
	IsState bool     `json:"state,omitempty"`
}

// BuildModelMap reads every atom package of g.
func BuildModelMap(g *ontology.Graph) (ModelMap, error) {
	mm := ModelMap{Types: []ModelType{}, Hints: []Hint{}}
	if !g.SelfExecutingAtoms {
		return mm, nil
	}
	specRoot := gate.SpecRootForGraph(g)
	all, _, err := loadAtoms(g, specRoot)
	if err != nil {
		return mm, err
	}
	byPkg := map[*gate.PackageFuncs][]*atomReq{}
	var pkgs []*gate.PackageFuncs
	for _, a := range all {
		if byPkg[a.pkg] == nil {
			pkgs = append(pkgs, a.pkg)
		}
		byPkg[a.pkg] = append(byPkg[a.pkg], a)
	}
	for _, pkg := range pkgs {
		if err := mapPackage(&mm, specRoot, pkg, byPkg[pkg]); err != nil {
			return mm, err
		}
	}
	return mm, nil
}

type fieldKey struct{ typ, field string }

func mapPackage(mm *ModelMap, specRoot string, pkg *gate.PackageFuncs, atoms []*atomReq) error {
	m := newPackageModel(pkg)
	decls := structDecls(pkg)
	reads := map[fieldKey][]string{}
	receivers := map[string][]string{}
	for _, a := range atoms {
		typ := receiverTypeName(a.atom.Decl)
		receivers[typ] = append(receivers[typ], a.req.ID)
		seen := map[fieldKey]bool{}
		for _, fn := range readBodies(a) {
			for _, k := range fieldReads(fn, m) {
				if !seen[k] {
					seen[k] = true
					reads[k] = append(reads[k], a.req.ID)
				}
			}
		}
	}
	// The mapped types: atom receivers and the struct types their fields hold.
	include := map[string]bool{}
	var queue []string
	for t := range receivers {
		queue = append(queue, t)
	}
	sort.Strings(queue)
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		if include[t] || decls[t] == nil {
			continue
		}
		include[t] = true
		for ft := range m.fieldTypes[t] {
			if decls[ft] != nil {
				queue = append(queue, ft)
			}
		}
	}
	names := make([]string, 0, len(include))
	for t := range include {
		names = append(names, t)
	}
	sort.Slice(names, func(i, j int) bool {
		pi, pj := pkg.Fset.Position(decls[names[i]].Pos()), pkg.Fset.Position(decls[names[j]].Pos())
		if pi.Filename != pj.Filename {
			return pi.Filename < pj.Filename
		}
		return pi.Offset < pj.Offset
	})
	for _, t := range names {
		pos := pkg.Fset.Position(decls[t].Pos())
		rel, err := filepath.Rel(specRoot, pos.Filename)
		if err != nil {
			return err
		}
		mt := ModelType{Name: t, File: filepath.ToSlash(rel), Fields: []ModelField{}, Atoms: receivers[t]}
		for _, f := range structFields(pkg.Fset, decls[t]) {
			if f.name == "_" {
				continue
			}
			mf := ModelField{Name: f.name, Type: f.typ, ReadBy: reads[fieldKey{t, f.name}], IsState: m.enums[f.typ] != nil}
			// An embedded field is read through its promoted fields, which this
			// syntactic view does not attribute; it is listed, never flagged.
			if len(mf.ReadBy) == 0 && !f.embedded {
				mf.Unread = true
				mm.Hints = append(mm.Hints, Hint{Code: CodeFieldUnread, Ref: fmt.Sprintf("%s:%d", mt.File, f.line),
					Text: fmt.Sprintf("%s.%s is read by no atom: either a rule that uses it is missing, or the field is not needed", t, f.name)})
			}
			mt.Fields = append(mt.Fields, mf)
		}
		mm.Types = append(mm.Types, mt)
	}
	hints, err := stateHints(pkg, m, include)
	if err != nil {
		return err
	}
	mm.Hints = append(mm.Hints, hints...)
	mm.Hints = append(mm.Hints, operationHints(pkg, include)...)
	shared, err := sharedStateHints(specRoot, pkg, m)
	if err != nil {
		return err
	}
	mm.Hints = append(mm.Hints, shared...)
	return nil
}

func structDecls(pkg *gate.PackageFuncs) map[string]*ast.TypeSpec {
	out := map[string]*ast.TypeSpec{}
	for _, file := range pkg.Files() {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts := spec.(*ast.TypeSpec)
				if _, ok := ts.Type.(*ast.StructType); ok {
					out[ts.Name.Name] = ts
				}
			}
		}
	}
	return out
}

type structField struct {
	name, typ string
	line      int
	embedded  bool
}

func structFields(fset *token.FileSet, ts *ast.TypeSpec) []structField {
	st := ts.Type.(*ast.StructType)
	var out []structField
	for _, f := range st.Fields.List {
		typ := typeText(f.Type)
		line := fset.Position(f.Pos()).Line
		if len(f.Names) == 0 {
			out = append(out, structField{name: embeddedName(f.Type), typ: typ, line: line, embedded: true})
			continue
		}
		for _, n := range f.Names {
			out = append(out, structField{name: n.Name, typ: typ, line: line})
		}
	}
	return out
}

func typeText(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return "*" + typeText(e.X)
	case *ast.SelectorExpr:
		return typeText(e.X) + "." + e.Sel.Name
	case *ast.ArrayType:
		if e.Len == nil {
			return "[]" + typeText(e.Elt)
		}
		return "[…]" + typeText(e.Elt)
	case *ast.MapType:
		return "map[" + typeText(e.Key) + "]" + typeText(e.Value)
	case *ast.FuncType:
		return "func"
	case *ast.InterfaceType:
		return "interface"
	}
	return "…"
}

// fieldReads returns the struct fields fn reads: selectors on its receiver, on
// parameters and locals of a known struct type, and along chains of fields
// whose types are known (d.Member.Loans reads Desk.Member and Member.Loans).
func fieldReads(fn *ast.FuncDecl, m *packageModel) []fieldKey {
	vars := map[string]string{} // identifier -> struct type name
	if fn.Recv != nil && len(fn.Recv.List) > 0 && len(fn.Recv.List[0].Names) > 0 {
		vars[fn.Recv.List[0].Names[0].Name] = receiverTypeName(fn)
	}
	if fn.Type.Params != nil {
		for _, p := range fn.Type.Params.List {
			// A slice or map parameter is recorded by its element type: it has
			// no fields of its own, and ranging over it yields that type.
			t := elementType(p.Type)
			for _, n := range p.Names {
				vars[n.Name] = t
			}
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range s.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || i >= len(s.Rhs) {
					continue
				}
				if lit, ok := s.Rhs[i].(*ast.CompositeLit); ok {
					vars[id.Name] = embeddedName(lit.Type)
				} else if t := selectorType(s.Rhs[i], vars, m); t != "" {
					vars[id.Name] = t
				}
			}
		case *ast.RangeStmt:
			if id, ok := s.Value.(*ast.Ident); ok {
				t := selectorType(s.X, vars, m)
				if x, ok := s.X.(*ast.Ident); ok && t == "" {
					t = vars[x.Name]
				}
				if t != "" {
					vars[id.Name] = t
				}
			}
		}
		return true
	})
	var out []fieldKey
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if owner := exprType(sel.X, vars, m); owner != "" && m.fields[owner] != nil {
			out = append(out, fieldKey{owner, sel.Sel.Name})
		}
		return true
	})
	return out
}

// exprType is the struct type of an identifier or a chain of field selectors.
func exprType(expr ast.Expr, vars map[string]string, m *packageModel) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return vars[e.Name]
	case *ast.SelectorExpr:
		owner := exprType(e.X, vars, m)
		if owner == "" {
			return ""
		}
		return elementType(m.fieldTypeOf[fieldKey{owner, e.Sel.Name}])
	case *ast.ParenExpr:
		return exprType(e.X, vars, m)
	case *ast.StarExpr:
		return exprType(e.X, vars, m)
	}
	return ""
}

// selectorType is the element struct type a field chain holds (for ranging
// over a slice of structs) or the struct type it is.
func selectorType(expr ast.Expr, vars map[string]string, m *packageModel) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	owner := exprType(sel.X, vars, m)
	if owner == "" {
		return ""
	}
	return elementType(m.fieldTypeOf[fieldKey{owner, sel.Sel.Name}])
}

func elementType(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return elementType(e.X)
	case *ast.ArrayType:
		return elementType(e.Elt)
	case *ast.MapType:
		return elementType(e.Value)
	}
	return ""
}

// stateHints flags a value of a state enumeration (an enum type held by a
// mapped struct's field) that no model code ever sets and no example uses: no
// rule leads into it and no example starts there.
func stateHints(pkg *gate.PackageFuncs, m *packageModel, include map[string]bool) ([]Hint, error) {
	states := map[string]bool{}
	for t := range include {
		for ft := range m.fieldTypes[t] {
			if m.enums[ft] != nil {
				states[ft] = true
			}
		}
	}
	if len(states) == 0 {
		return nil, nil
	}
	set := map[string]bool{}
	for _, file := range pkg.Files() {
		markSetConstants(file, m, set)
	}
	used, err := testMentions(pkg)
	if err != nil {
		return nil, err
	}
	types := make([]string, 0, len(states))
	for t := range states {
		types = append(types, t)
	}
	sort.Strings(types)
	var hints []Hint
	for _, t := range types {
		var never []string
		for _, it := range m.enums[t] {
			if set[it.name] || used.idents[it.name] || (it.literal != "" && used.literals[it.literal]) {
				continue
			}
			never = append(never, it.name)
		}
		if len(never) > 0 {
			hints = append(hints, Hint{Code: CodeStateUnreached, Text: fmt.Sprintf("%s value(s) %s: no rule leads into them and no example starts there", t, strings.Join(never, ", "))})
		}
	}
	return hints, nil
}

// markSetConstants records the enum constants model code produces: assigned,
// returned, passed, or placed in a composite literal value, as opposed to only
// compared or switched on.
func markSetConstants(file *ast.File, m *packageModel, set map[string]bool) {
	mark := func(expr ast.Expr) {
		ast.Inspect(expr, func(n ast.Node) bool {
			if _, ok := n.(*ast.BinaryExpr); ok {
				return false
			}
			if id, ok := n.(*ast.Ident); ok && m.enumOf[id.Name] != "" {
				set[id.Name] = true
			}
			return true
		})
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			for _, r := range s.Rhs {
				mark(r)
			}
		case *ast.ReturnStmt:
			for _, r := range s.Results {
				mark(r)
			}
		case *ast.KeyValueExpr:
			mark(s.Value)
		case *ast.CallExpr:
			for _, arg := range s.Args {
				mark(arg)
			}
		case *ast.CompositeLit:
			for _, e := range s.Elts {
				if _, kv := e.(*ast.KeyValueExpr); !kv {
					mark(e)
				}
			}
		case *ast.ValueSpec:
			if s.Type == nil || len(s.Values) == 0 {
				return true
			}
			// const declarations themselves do not set a state
			return false
		}
		return true
	})
}

type mentions struct {
	idents   map[string]bool
	literals map[string]bool
}

func testMentions(pkg *gate.PackageFuncs) (mentions, error) {
	out := mentions{idents: map[string]bool{}, literals: map[string]bool{}}
	_, files, err := testFiles(pkg)
	if err != nil {
		return out, err
	}
	for _, f := range files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch e := n.(type) {
			case *ast.Ident:
				out.idents[e.Name] = true
			case *ast.BasicLit:
				if e.Kind == token.STRING {
					if s, err := strconv.Unquote(e.Value); err == nil {
						out.literals[s] = true
					}
				}
			}
			return true
		})
	}
	return out, nil
}

// testFiles parses the test files beside the package, in name order.
func testFiles(pkg *gate.PackageFuncs) (*token.FileSet, []*ast.File, error) {
	fset := token.NewFileSet()
	if len(pkg.Files()) == 0 {
		return fset, nil, nil
	}
	dir := filepath.Dir(pkg.Fset.Position(pkg.Files()[0].Pos()).Filename)
	paths, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil, nil, err
	}
	var files []*ast.File
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", path, err)
		}
		files = append(files, f)
	}
	return fset, files, nil
}

// operationHints flags an operation — a method of a mapped type that returns a
// new value of that type — with no case where it is refused: no error result
// and no branch. Something changes the object and nothing says when it must not.
func operationHints(pkg *gate.PackageFuncs, include map[string]bool) []Hint {
	var hints []Hint
	for _, pf := range pkg.Funcs() {
		fn := pf.Decl
		typ := receiverTypeName(fn)
		if fn.Recv == nil || !include[typ] || pf.Atom || fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
			continue
		}
		if embeddedName(fn.Type.Results.List[0].Type) != typ || !ast.IsExported(fn.Name.Name) {
			continue
		}
		last := fn.Type.Results.List[len(fn.Type.Results.List)-1]
		if id, ok := last.Type.(*ast.Ident); ok && id.Name == "error" {
			continue
		}
		if hasBranch(fn.Body) {
			continue
		}
		file, _, _ := splitRef(pf.Ref)
		hints = append(hints, Hint{Code: CodeOperationUnguarded, Ref: fmt.Sprintf("%s:%d", file, pkg.Fset.Position(fn.Pos()).Line),
			Text: fmt.Sprintf("operation %s.%s changes the %s with no case where it is refused: ask the analyst when it must not happen", typ, fn.Name.Name, typ)})
	}
	return hints
}

func hasBranch(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.IfStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			found = true
		}
		return !found
	})
	return found
}
