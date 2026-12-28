package gate

import (
	"bufio"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

// The strict atom shape (manifest "atom_shape": "strict", decided under
// delegation DG-5, docs/reviews/2026-12-15-analyst-plan-decisions.md): a
// reader must be able to check an atom against its phrase at a glance. The
// rules are structural only; whether the code does what the phrase says stays
// the mirror reading's job.
const (
	// StrictAtomMaxStatements bounds an atom or helper body, nested
	// statements included.
	StrictAtomMaxStatements = rules.BodyMaxStatements
	// StrictAtomMaxBranchDepth bounds nesting of if/switch (an else-if chain
	// is one level).
	StrictAtomMaxBranchDepth = rules.BodyMaxBranchDepth
	// CompositeDirective marks an atom or helper that is composite on purpose:
	// `//hotam:composite <reason>` in its doc comment. It is a Go directive
	// (no space after //), so it never becomes part of the phrase.
	CompositeDirective = "//hotam:composite"
)

// ShapeIssue is one way a function breaks the strict shape.
type ShapeIssue struct {
	Ref    string // file:symbol of the atom or helper that breaks it
	Line   int
	Reason string
}

// ShapeVerdict is the strict-shape reading of one atom and the helpers it
// reaches. Composite atoms carry no issues; their reason is shape debt.
type ShapeVerdict struct {
	Issues []ShapeIssue
	// Composite lists "ref: reason" for the atom or helpers marked
	// //hotam:composite — exempt, and reported as debt.
	Composite []string
}

// CompositeMarker reads the //hotam:composite directive of fn's doc comment.
// misspelled reports a `// hotam:composite` line (with a space), which Go
// keeps in the doc text and which would leak into the phrase.
func CompositeMarker(fn *ast.FuncDecl) (reason string, marked bool, misspelled bool) {
	if fn == nil || fn.Doc == nil {
		return "", false, false
	}
	for _, c := range fn.Doc.List {
		if rest, ok := strings.CutPrefix(c.Text, CompositeDirective); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			return strings.TrimSpace(rest), true, false
		}
		if strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "hotam:composite") {
			misspelled = true
		}
	}
	return "", false, misspelled
}

// StrictShape checks start (an atom) and every helper it reaches against the
// strict shape. module is the spec module path, so imports of the module's own
// packages are not mistaken for the standard library.
func (p *PackageFuncs) StrictShape(start *PackageFunc, module string) ShapeVerdict {
	var v ShapeVerdict
	seen := map[*PackageFunc]bool{}
	var visit func(pf *PackageFunc)
	visit = func(pf *PackageFunc) {
		if seen[pf] {
			return
		}
		seen[pf] = true
		reason, marked, misspelled := CompositeMarker(pf.Decl)
		line := p.Fset.Position(pf.Decl.Pos()).Line
		if misspelled {
			v.Issues = append(v.Issues, ShapeIssue{pf.Ref, line, "write the composite marker as the Go directive `//hotam:composite <reason>` (no space after //), or it becomes part of the phrase"})
		}
		if marked {
			if reason == "" {
				v.Issues = append(v.Issues, ShapeIssue{pf.Ref, line, "`//hotam:composite` needs a reason after it"})
				return
			}
			v.Composite = append(v.Composite, pf.Ref+": "+reason)
			return
		}
		v.Issues = append(v.Issues, p.bodyIssues(pf, module)...)
		for _, callee := range p.Callees(pf) {
			if !p.standsAsAtom(callee) {
				visit(callee)
			}
		}
	}
	visit(start)
	return v
}

func (p *PackageFuncs) bodyIssues(pf *PackageFunc, module string) []ShapeIssue {
	fn := pf.Decl
	var issues []ShapeIssue
	add := func(n ast.Node, format string, args ...any) {
		issues = append(issues, ShapeIssue{pf.Ref, p.Fset.Position(n.Pos()).Line, fmt.Sprintf(format, args...)})
	}
	// Only a pointer receiver can be changed from inside: a value receiver that
	// sets fields on its copy and returns it is a functional update.
	receiver := ""
	if fn.Recv != nil && len(fn.Recv.List) == 1 && len(fn.Recv.List[0].Names) == 1 {
		if _, pointer := fn.Recv.List[0].Type.(*ast.StarExpr); pointer {
			receiver = fn.Recv.List[0].Names[0].Name
		}
	}
	imports := importPaths(pf.File)
	types := p.declaredTypes()

	statements := 0
	var walk func(n ast.Node, depth int)
	walkList := func(list []ast.Stmt, depth int) {
		for _, s := range list {
			walk(s, depth)
		}
	}
	walk = func(n ast.Node, depth int) {
		switch s := n.(type) {
		case nil:
			return
		case *ast.BlockStmt:
			walkList(s.List, depth)
			return
		case *ast.ForStmt, *ast.RangeStmt:
			statements++
			add(s, "has a loop; keep iteration in a helper marked `//hotam:composite <reason>`, or split the rule")
		case *ast.GoStmt:
			statements++
			add(s, "starts a goroutine")
		case *ast.DeferStmt:
			statements++
			add(s, "uses defer")
		case *ast.SelectStmt:
			statements++
			add(s, "uses select")
		case *ast.IfStmt:
			statements++
			if !(rules.Body{Depth: depth + 1}).FitsDepth() {
				add(s, "nests a branch inside a branch (more than %d level)", StrictAtomMaxBranchDepth)
			}
			walk(s.Init, depth)
			walk(s.Body, depth+1)
			if elseIf, ok := s.Else.(*ast.IfStmt); ok {
				statements-- // an else-if chain is one decision, counted once
				walk(elseIf, depth)
			} else {
				walk(s.Else, depth+1)
			}
			return
		case *ast.SwitchStmt:
			statements++
			if !(rules.Body{Depth: depth + 1}).FitsDepth() {
				add(s, "nests a branch inside a branch (more than %d level)", StrictAtomMaxBranchDepth)
			}
			walk(s.Init, depth)
			for _, clause := range s.Body.List {
				walkList(clause.(*ast.CaseClause).Body, depth+1)
			}
			return
		case *ast.TypeSwitchStmt:
			statements++
			if !(rules.Body{Depth: depth + 1}).FitsDepth() {
				add(s, "nests a branch inside a branch (more than %d level)", StrictAtomMaxBranchDepth)
			}
			for _, clause := range s.Body.List {
				walkList(clause.(*ast.CaseClause).Body, depth+1)
			}
			return
		case *ast.LabeledStmt:
			walk(s.Stmt, depth)
			return
		case *ast.AssignStmt:
			statements++
			for _, lhs := range s.Lhs {
				if receiver != "" && rootIdent(lhs) == receiver && lhs != nil {
					if _, plain := lhs.(*ast.Ident); !plain {
						add(s, "assigns to a field of its receiver %s", receiver)
					}
				}
			}
		case *ast.IncDecStmt:
			statements++
			if receiver != "" && rootIdent(s.X) == receiver {
				if _, plain := s.X.(*ast.Ident); !plain {
					add(s, "changes a field of its receiver %s", receiver)
				}
			}
		case ast.Stmt:
			statements++
		}
	}
	walk(fn.Body, 0)
	// A closure's body is part of the atom: its loops and branches count.
	eachClosure(fn.Body, func(lit *ast.FuncLit, depth int) { walk(lit.Body, depth) })
	if !(rules.Body{Statements: statements}).FitsStatements() {
		add(fn, "has %d statements; the strict shape allows %d (nested ones included)", statements, StrictAtomMaxStatements)
	}

	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		callee, instantiated := call.Fun, false
		switch generic := callee.(type) {
		case *ast.IndexExpr:
			callee, instantiated = generic.X, true
		case *ast.IndexListExpr:
			callee, instantiated = generic.X, true
		}
		switch fun := callee.(type) {
		case *ast.Ident:
			// A type parameter or local type converts; a local func value was
			// checked where it is written.
			if obj := fun.Obj; obj != nil && (obj.Kind == ast.Typ || obj.Kind == ast.Var && (instantiated || obj.Pos() >= fn.Pos() && obj.Pos() < fn.End())) {
				return true
			}
			if builtinFuncs[fun.Name] || basicTypes[fun.Name] || types[fun.Name] || p.funcs[fun.Name] != nil {
				return true
			}
			add(call, "calls %s, which is not an atom, a helper of this package or the standard library", fun.Name)
		case *ast.SelectorExpr:
			pkg, isIdent := fun.X.(*ast.Ident)
			if !isIdent {
				return true
			}
			path, imported := imports[pkg.Name]
			if !imported {
				return true // a method call: an atom, a helper (checked through Callees) or a type declared elsewhere
			}
			if !isStandardLibrary(path, module) {
				add(call, "calls %s.%s outside the standard library (%s)", pkg.Name, fun.Sel.Name, path)
			}
		}
		return true
	})
	return issues
}

// eachClosure visits every closure of body with the number of branches around it.
func eachClosure(body *ast.BlockStmt, visit func(lit *ast.FuncLit, depth int)) {
	var around []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			around = around[:len(around)-1]
			return true
		}
		if lit, ok := n.(*ast.FuncLit); ok {
			visit(lit, branchesAround(around))
		}
		around = append(around, n)
		return true
	})
}

// branchesAround counts branch bodies on a path; an else-if chain is one level.
func branchesAround(path []ast.Node) int {
	depth := 0
	for i, n := range path {
		switch n.(type) {
		case *ast.CaseClause:
			depth++
		case *ast.BlockStmt:
			if i > 0 {
				if _, branch := path[i-1].(*ast.IfStmt); branch {
					depth++
				}
			}
		}
	}
	return depth
}

// InvariantDirective marks an atom that states a law: it holds for every
// input and every object. It is a Go directive (no space after //), so it never
// becomes part of the phrase.
const InvariantDirective = "//hotam:invariant"

// InvariantMarker reports whether fn carries the invariant directive, and
// whether it carries a misspelled one that would leak into the phrase.
func InvariantMarker(fn *ast.FuncDecl) (marked, misspelled bool) {
	if fn == nil || fn.Doc == nil {
		return false, false
	}
	for _, c := range fn.Doc.List {
		if rest, ok := strings.CutPrefix(c.Text, InvariantDirective); ok && strings.TrimSpace(rest) == "" {
			marked = true
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "hotam:invariant") {
			misspelled = true
		}
	}
	return marked, misspelled
}

// ExampleAsLaw reports an atom whose answer depends on the object it was
// called on (its body reads a receiver that has state) and that is not declared
// a law. A bare Fact or Holds of it shows one object's answer as a general
// phrase; the caller also checks that no rule case and no narrated Given states
// the condition.
func (p *PackageFuncs) ExampleAsLaw(pf *PackageFunc) bool {
	fn := pf.Decl
	if marked, _ := InvariantMarker(fn); marked || fn.Recv == nil || len(fn.Recv.List) != 1 || len(fn.Recv.List[0].Names) != 1 {
		return false
	}
	name := fn.Recv.List[0].Names[0].Name
	if name == "_" || p.statelessType(receiverBaseTypeName(fn.Recv)) {
		return false
	}
	reads := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == name {
			reads = true
		}
		return !reads
	})
	return reads
}

// statelessType reports a struct type of this package without fields.
func (p *PackageFuncs) statelessType(name string) bool {
	for _, file := range p.files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				if ts := spec.(*ast.TypeSpec); ts.Name.Name == name {
					st, isStruct := ts.Type.(*ast.StructType)
					return isStruct && len(st.Fields.List) == 0
				}
			}
		}
	}
	return false
}

// NarratedCondition returns the requirement whose condition a recorded
// Given/When/Then artifact states: a passing narrative with a Given step.
func NarratedCondition(raw []byte) (string, bool) {
	var a struct {
		ReqID   string `json:"req_id"`
		Mode    string `json:"mode"`
		Verdict string `json:"verdict"`
		Steps   []struct {
			Kind string `json:"kind"`
		} `json:"steps"`
	}
	if json.Unmarshal(raw, &a) != nil || a.Mode != "" || a.Verdict != "pass" {
		return "", false
	}
	for _, step := range a.Steps {
		if step.Kind == "given" {
			return a.ReqID, true
		}
	}
	return "", false
}

// declaredTypes is the set of type names declared in the package (calls to
// them are conversions).
func (p *PackageFuncs) declaredTypes() map[string]bool {
	if p.types != nil {
		return p.types
	}
	p.types = map[string]bool{}
	for _, file := range p.files {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				p.types[spec.(*ast.TypeSpec).Name.Name] = true
			}
		}
	}
	return p.types
}

func rootIdent(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return ""
		}
	}
}

func importPaths(file *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := filepath.Base(path)
		if major := strings.TrimPrefix(name, "v"); major != name && major != "" && strings.Trim(major, "0123456789") == "" {
			name = filepath.Base(filepath.Dir(path))
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		out[name] = path
	}
	return out
}

// isStandardLibrary: the first path element has no dot, and the path is not
// inside the spec module itself (consumer modules are named like "shop-spec").
func isStandardLibrary(path, module string) bool {
	if module != "" && (path == module || strings.HasPrefix(path, module+"/")) {
		return false
	}
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

// ModulePathFor returns the module path of the go.mod that governs dir, or "".
func ModulePathFor(dir string) string {
	for {
		f, err := os.Open(filepath.Join(dir, "go.mod"))
		if err == nil {
			defer f.Close()
			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				if rest, ok := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "module "); ok {
					return strings.Trim(strings.TrimSpace(rest), `"`)
				}
			}
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

var builtinFuncs = map[string]bool{
	"append": true, "cap": true, "clear": true, "close": true, "complex": true, "copy": true, "delete": true,
	"imag": true, "len": true, "make": true, "max": true, "min": true, "new": true, "panic": true,
	"print": true, "println": true, "real": true, "recover": true,
}

var basicTypes = map[string]bool{
	"bool": true, "byte": true, "complex64": true, "complex128": true, "error": true, "float32": true,
	"float64": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true, "rune": true,
	"string": true, "uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"any": true,
}

// AtomShapeDebt lists every atom or helper in the atom packages of a domain
// that declared atom_shape:"strict" and is marked `//hotam:composite <reason>`,
// as "file:symbol: reason", in path order. It reads source only (no test run),
// and is nil for any other domain. The list is debt to show, never a violation.
func AtomShapeDebt(g *ontology.Graph) []string {
	if g == nil || !g.SelfExecutingAtoms || !g.AtomShapeStrict {
		return nil
	}
	specRoot := SpecRootForGraph(g)
	roots := []string{filepath.Join(specRoot, "spec", "model")}
	if len(g.SelfExecutingAtomPackages) > 0 {
		roots = roots[:0]
		for _, pkg := range g.SelfExecutingAtomPackages {
			roots = append(roots, filepath.Join(specRoot, filepath.FromSlash(pkg)))
		}
	}
	var debt []string
	for _, root := range roots {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || !entry.IsDir() {
				return nil
			}
			pkg, loadErr := LoadPackageFuncs(specRoot, path)
			if loadErr != nil {
				return nil
			}
			var refs []string
			for _, pf := range pkg.funcs {
				if reason, marked, _ := CompositeMarker(pf.Decl); marked && reason != "" {
					refs = append(refs, pf.Ref+": "+reason)
				}
			}
			sort.Strings(refs)
			debt = append(debt, refs...)
			return nil
		})
	}
	return debt
}
