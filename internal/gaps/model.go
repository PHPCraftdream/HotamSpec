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
)

// packageModel is a static view of one authored package: its constants, the
// enumeration types they form and the field order of its structs.
type packageModel struct {
	ints   map[string]int64      // constant name -> integer value, for integer literals
	enums  map[string][]enumItem // named type -> its constants, in declaration order
	enumOf map[string]string     // constant name -> its named type, for enum constants
	fields map[string][]string   // struct type -> field names, in declaration order
	// fieldTypes: struct type -> the named types its fields hold (directly,
	// through a pointer, or as slice/array/map elements or map keys).
	fieldTypes map[string]map[string]bool
	// fieldTypeOf: (struct type, field) -> the field's declared type.
	fieldTypeOf map[fieldKey]ast.Expr
	globals     map[string]ast.Expr // package-level var name -> initializer
}

type enumItem struct {
	name    string
	literal string // the unquoted string value, "" when not a string literal
}

func newPackageModel(pkg *gate.PackageFuncs) *packageModel {
	m := &packageModel{ints: map[string]int64{}, enums: map[string][]enumItem{}, enumOf: map[string]string{},
		fields: map[string][]string{}, fieldTypes: map[string]map[string]bool{}, fieldTypeOf: map[fieldKey]ast.Expr{}, globals: map[string]ast.Expr{}}
	for _, file := range pkg.Files() {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			switch gen.Tok {
			case token.CONST:
				m.addConsts(gen)
			case token.TYPE:
				for _, spec := range gen.Specs {
					ts := spec.(*ast.TypeSpec)
					if st, ok := ts.Type.(*ast.StructType); ok {
						m.fields[ts.Name.Name] = structFieldNames(st)
						m.fieldTypes[ts.Name.Name] = structFieldTypes(st)
						for _, f := range st.Fields.List {
							if len(f.Names) == 0 {
								m.fieldTypeOf[fieldKey{ts.Name.Name, embeddedName(f.Type)}] = f.Type
							}
							for _, n := range f.Names {
								m.fieldTypeOf[fieldKey{ts.Name.Name, n.Name}] = f.Type
							}
						}
					}
				}
			case token.VAR:
				for _, spec := range gen.Specs {
					vs := spec.(*ast.ValueSpec)
					for i, name := range vs.Names {
						if i < len(vs.Values) {
							m.globals[name.Name] = vs.Values[i]
						}
					}
				}
			}
		}
	}
	for t, items := range m.enums {
		if len(items) < 2 {
			delete(m.enums, t)
			for _, it := range items {
				delete(m.enumOf, it.name)
			}
		}
	}
	return m
}

func (m *packageModel) addConsts(gen *ast.GenDecl) {
	typeName := ""
	for _, spec := range gen.Specs {
		vs := spec.(*ast.ValueSpec)
		switch {
		case vs.Type != nil:
			typeName = ""
			if id, ok := vs.Type.(*ast.Ident); ok && !isBasicTypeName(id.Name) {
				typeName = id.Name
			}
		case len(vs.Values) > 0:
			typeName = ""
		}
		for i, name := range vs.Names {
			if name.Name == "_" {
				continue
			}
			lit := ""
			if i < len(vs.Values) {
				if v, ok := intValue(vs.Values[i], m.ints); ok {
					m.ints[name.Name] = v
				}
				if bl, ok := vs.Values[i].(*ast.BasicLit); ok && bl.Kind == token.STRING {
					lit, _ = strconv.Unquote(bl.Value)
				}
			}
			if typeName != "" {
				m.enums[typeName] = append(m.enums[typeName], enumItem{name: name.Name, literal: lit})
				m.enumOf[name.Name] = typeName
			}
		}
	}
}

func isBasicTypeName(name string) bool {
	switch name {
	case "bool", "string", "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32",
		"uint64", "uintptr", "byte", "rune", "float32", "float64", "complex64", "complex128":
		return true
	}
	return false
}

func structFieldNames(st *ast.StructType) []string {
	var out []string
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			out = append(out, embeddedName(f.Type))
			continue
		}
		for _, n := range f.Names {
			out = append(out, n.Name)
		}
	}
	return out
}

func structFieldTypes(st *ast.StructType) map[string]bool {
	out := map[string]bool{}
	var add func(ast.Expr)
	add = func(expr ast.Expr) {
		switch e := expr.(type) {
		case *ast.Ident:
			out[e.Name] = true
		case *ast.StarExpr:
			add(e.X)
		case *ast.ArrayType:
			add(e.Elt)
		case *ast.MapType:
			add(e.Key)
			add(e.Value)
		}
	}
	for _, f := range st.Fields.List {
		add(f.Type)
	}
	return out
}

func embeddedName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.StarExpr:
		return embeddedName(e.X)
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.Ident:
		return e.Name
	}
	return ""
}

// intValue evaluates an integer literal, a negated one or a known constant.
func intValue(expr ast.Expr, consts map[string]int64) (int64, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.INT {
			return 0, false
		}
		v, err := strconv.ParseInt(strings.ReplaceAll(e.Value, "_", ""), 0, 64)
		return v, err == nil
	case *ast.ParenExpr:
		return intValue(e.X, consts)
	case *ast.UnaryExpr:
		if e.Op == token.SUB {
			v, ok := intValue(e.X, consts)
			return -v, ok
		}
	case *ast.Ident:
		v, ok := consts[e.Name]
		return v, ok
	case *ast.SelectorExpr:
		v, ok := consts[e.Sel.Name]
		return v, ok
	}
	return 0, false
}

// testBody is the body of one verifying test function, or of a function or a
// package variable of its test files that the test uses (a fixture, a helper).
type testBody struct {
	ref  testRef
	body ast.Node
}

func testBodies(specRoot string, tests []testRef) ([]testBody, error) {
	fset := token.NewFileSet()
	dirs := map[string]map[string]ast.Node{} // test dir -> its top-level functions and variables
	var out []testBody
	seen := map[ast.Node]bool{}
	for _, t := range tests {
		dir := filepath.Dir(filepath.Join(specRoot, filepath.FromSlash(t.file)))
		funcs, ok := dirs[dir]
		if !ok {
			var err error
			if funcs, err = testFileNames(fset, dir); err != nil {
				return nil, err
			}
			dirs[dir] = funcs
		}
		top := t.name
		if i := strings.IndexByte(top, '/'); i >= 0 {
			top = top[:i]
		}
		queue := []ast.Node{funcs[top]}
		for len(queue) > 0 {
			body := queue[0]
			queue = queue[1:]
			if body == nil || seen[body] {
				continue
			}
			seen[body] = true
			out = append(out, testBody{ref: t, body: body})
			ast.Inspect(body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && funcs[id.Name] != nil {
					queue = append(queue, funcs[id.Name])
				}
				return true
			})
		}
	}
	return out, nil
}

// testFileNames maps each top-level function of the test files to its body and
// each package variable to its value.
func testFileNames(fset *token.FileSet, dir string) (map[string]ast.Node, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	names := map[string]ast.Node{}
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		for _, decl := range f.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Body != nil {
					names[d.Name.Name] = d.Body
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if v, ok := spec.(*ast.ValueSpec); ok && d.Tok == token.VAR && len(v.Values) == len(v.Names) {
						for i, name := range v.Names {
							names[name.Name] = v.Values[i]
						}
					}
				}
			}
		}
	}
	return names, nil
}

// readBodies returns the bodies the atom's logic lives in: the atom's own and
// those of its helpers.
func readBodies(a *atomReq) []*ast.FuncDecl {
	out := []*ast.FuncDecl{a.atom.Decl}
	for _, h := range a.helpers {
		out = append(out, h.Decl)
	}
	return out
}

func receiverName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 || len(fn.Recv.List[0].Names) == 0 {
		return ""
	}
	return fn.Recv.List[0].Names[0].Name
}

func receiverTypeName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	return embeddedName(fn.Recv.List[0].Type)
}

// threshold is a comparison of a receiver field with an integer constant,
// normalized so the field stands on the left.
type threshold struct {
	field string
	op    token.Token
	value int64
	shown string // the comparison as written, for the hint
}

func flip(op token.Token) token.Token {
	switch op {
	case token.LSS:
		return token.GTR
	case token.GTR:
		return token.LSS
	case token.LEQ:
		return token.GEQ
	case token.GEQ:
		return token.LEQ
	}
	return op
}

func thresholds(a *atomReq, m *packageModel) []threshold {
	typ := receiverTypeName(a.atom.Decl)
	var out []threshold
	seen := map[string]bool{}
	for _, fn := range readBodies(a) {
		recv := receiverName(fn)
		if recv == "" || receiverTypeName(fn) != typ {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			be, ok := n.(*ast.BinaryExpr)
			if !ok {
				return true
			}
			switch be.Op {
			case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ:
			default:
				return true
			}
			field, value, op, ok := fieldVersusConstant(be, recv, m)
			if !ok {
				return true
			}
			shown := exprText(be.X) + " " + be.Op.String() + " " + exprText(be.Y)
			if !seen[shown] {
				seen[shown] = true
				out = append(out, threshold{field: field, op: op, value: value, shown: shown})
			}
			return true
		})
	}
	return out
}

func fieldVersusConstant(be *ast.BinaryExpr, recv string, m *packageModel) (string, int64, token.Token, bool) {
	if f, ok := receiverField(be.X, recv); ok {
		if v, ok := intValue(be.Y, m.ints); ok {
			return f, v, be.Op, true
		}
	}
	if f, ok := receiverField(be.Y, recv); ok {
		if v, ok := intValue(be.X, m.ints); ok {
			return f, v, flip(be.Op), true
		}
	}
	return "", 0, 0, false
}

func receiverField(expr ast.Expr, recv string) (string, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || id.Name != recv {
		return "", false
	}
	return sel.Sel.Name, true
}

func exprText(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.BasicLit:
		return e.Value
	case *ast.SelectorExpr:
		return exprText(e.X) + "." + e.Sel.Name
	case *ast.UnaryExpr:
		return e.Op.String() + exprText(e.X)
	case *ast.ParenExpr:
		return "(" + exprText(e.X) + ")"
	}
	return "…"
}

// fieldValues collects the values the examples give field of struct typ:
// every composite literal of typ in the test bodies. ok is false when a
// literal gives the field a value that is not a constant integer, since the
// examples' values are then not all known.
func fieldValues(tests []testBody, typ, field string, m *packageModel) ([]int64, bool) {
	order := m.fields[typ]
	index := -1
	for i, f := range order {
		if f == field {
			index = i
		}
	}
	if index < 0 {
		return nil, false
	}
	var values []int64
	known := true
	visit := func(lit *ast.CompositeLit) {
		if len(lit.Elts) == 0 {
			values = append(values, 0)
			return
		}
		if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); keyed {
			for _, e := range lit.Elts {
				kv := e.(*ast.KeyValueExpr)
				if k, ok := kv.Key.(*ast.Ident); ok && k.Name == field {
					v, ok := intValue(kv.Value, m.ints)
					if !ok {
						known = false
						return
					}
					values = append(values, v)
					return
				}
			}
			values = append(values, 0)
			return
		}
		if index >= len(lit.Elts) {
			known = false
			return
		}
		v, ok := intValue(lit.Elts[index], m.ints)
		if !ok {
			known = false
			return
		}
		values = append(values, v)
	}
	for _, tb := range tests {
		forEachLiteralOf(tb.body, typ, visit)
	}
	return values, known
}

// forEachLiteralOf calls visit for each composite literal of type typ in body,
// including those whose type is elided inside a slice, array or map literal.
func forEachLiteralOf(body ast.Node, typ string, visit func(*ast.CompositeLit)) {
	var walk func(n ast.Node, elided bool)
	walk = func(n ast.Node, elided bool) {
		ast.Inspect(n, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if (lit.Type == nil && elided) || typeIs(lit.Type, typ) {
				visit(lit)
			}
			inner := elementTypeIs(lit.Type, typ)
			for _, e := range lit.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					walk(kv.Key, false)
					e = kv.Value
				}
				if child, ok := e.(*ast.CompositeLit); ok {
					walk(child, inner)
					continue
				}
				walk(e, false)
			}
			return false
		})
	}
	walk(body, false)
}

func typeIs(expr ast.Expr, typ string) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name == typ
	case *ast.SelectorExpr:
		return e.Sel.Name == typ
	}
	return false
}

func elementTypeIs(expr ast.Expr, typ string) bool {
	switch e := expr.(type) {
	case *ast.ArrayType:
		return typeIs(e.Elt, typ) || isPointerTo(e.Elt, typ)
	case *ast.MapType:
		return typeIs(e.Value, typ) || isPointerTo(e.Value, typ)
	}
	return false
}

func isPointerTo(expr ast.Expr, typ string) bool {
	star, ok := expr.(*ast.StarExpr)
	return ok && typeIs(star.X, typ)
}

// boundaryHints asks for the examples on both sides of each threshold.
func boundaryHints(a *atomReq, m *packageModel, tests []testBody) []Hint {
	typ := receiverTypeName(a.atom.Decl)
	var hints []Hint
	for _, th := range thresholds(a, m) {
		values, known := fieldValues(tests, typ, th.field, m)
		if !known || len(values) == 0 {
			continue
		}
		have := map[int64]bool{}
		for _, v := range values {
			have[v] = true
		}
		var missing []string
		switch th.op {
		case token.EQL, token.NEQ:
			if !have[th.value] {
				missing = append(missing, strconv.FormatInt(th.value, 10))
			}
			if len(have) == 1 && have[th.value] {
				missing = append(missing, "a value other than "+strconv.FormatInt(th.value, 10))
			}
		default:
			lo, hi := th.value, th.value+1
			if th.op == token.LSS || th.op == token.GEQ {
				lo, hi = th.value-1, th.value
			}
			for _, v := range []int64{lo, hi} {
				if !have[v] {
					missing = append(missing, strconv.FormatInt(v, 10))
				}
			}
		}
		if len(missing) == 0 {
			continue
		}
		hints = append(hints, Hint{Code: CodeBoundary, Text: fmt.Sprintf("%s: the examples give %s %s; none at %s",
			th.shown, th.field, joinValues(values), strings.Join(missing, ", "))})
	}
	return hints
}

func joinValues(values []int64) string {
	uniq := map[int64]bool{}
	var sorted []int64
	for _, v := range values {
		if !uniq[v] {
			uniq[v] = true
			sorted = append(sorted, v)
		}
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	parts := make([]string, len(sorted))
	for i, v := range sorted {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ", ")
}

// enumHints names the values of an enumeration that no example uses. An
// enumeration counts when the atom (or a helper) reads its constants and it is
// either the atom's result type or the type of a field of the atom's receiver:
// the atom then decides between its values, and each is a case to show.
func enumHints(a *atomReq, m *packageModel, tests []testBody, passing []artifact) []Hint {
	read := map[string][]string{} // enum type -> constants the atom reads
	seenConst := map[string]bool{}
	seenGlobal := map[string]bool{}
	var inspect func(n ast.Node)
	inspect = func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			if t := m.enumOf[id.Name]; t != "" && !seenConst[id.Name] {
				seenConst[id.Name] = true
				read[t] = append(read[t], id.Name)
			}
			if init := m.globals[id.Name]; init != nil && !seenGlobal[id.Name] {
				seenGlobal[id.Name] = true
				inspect(init)
			}
			return true
		})
	}
	for _, fn := range readBodies(a) {
		inspect(fn.Body)
	}
	inputs := m.fieldTypes[receiverTypeName(a.atom.Decl)]
	result := resultTypeName(a.atom.Decl)
	var types []string
	for t := range m.enums {
		if len(read[t]) > 0 && (t == result || inputs[t]) {
			types = append(types, t)
		}
	}
	if len(types) == 0 {
		return nil
	}
	sort.Strings(types)
	mentioned := map[string]bool{}
	literals := map[string]bool{}
	for _, tb := range tests {
		ast.Inspect(tb.body, func(n ast.Node) bool {
			switch e := n.(type) {
			case *ast.Ident:
				mentioned[e.Name] = true
			case *ast.BasicLit:
				if e.Kind == token.STRING {
					if s, err := strconv.Unquote(e.Value); err == nil {
						literals[s] = true
					}
				}
			}
			return true
		})
	}
	for _, art := range passing {
		if v := art.actual(); v != nil && v.Text != nil {
			literals[*v.Text] = true
		}
		for _, st := range art.Steps {
			literals[st.Value] = true
		}
	}
	var hints []Hint
	for _, t := range types {
		var unseen []string
		for _, it := range m.enums[t] {
			if mentioned[it.name] || (it.literal != "" && literals[it.literal]) || literals[it.name] {
				continue
			}
			unseen = append(unseen, it.name)
		}
		if len(unseen) == 0 {
			continue
		}
		why := "the atom answers with " + t
		if t != result {
			why = fmt.Sprintf("the atom reads %s (%s)", t, strings.Join(read[t], ", "))
		}
		hints = append(hints, Hint{Code: CodeEnumUnseen, Text: fmt.Sprintf("%s, but no example uses %s", why, strings.Join(unseen, ", "))})
	}
	return hints
}
