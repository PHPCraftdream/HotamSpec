package gate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// PackageFunc is one function or method declared in an authored package.
type PackageFunc struct {
	// Ref is "file:symbol" relative to the spec root, in implemented_by form
	// ("spec/model/order.go:Order.TotalCents", "spec/model/order.go:discountOf").
	Ref  string
	Decl *ast.FuncDecl
	File *ast.File
	// Atom reports a method that can stand as an atom on its own: it has a doc
	// phrase, no parameters and one result. Every other function or method is a
	// helper whose logic belongs to the atoms that call it.
	Atom bool
}

// PackageFuncs indexes the non-test functions and methods of one authored
// package directory. It is a static, syntactic view: no type checking.
type PackageFuncs struct {
	Fset  *token.FileSet
	funcs map[string]*PackageFunc   // "name" (function) or "Type.name" (method)
	named map[string][]*PackageFunc // method name -> every method with that name
	types map[string]bool           // declared type names, filled on first use
}

// LoadPackageFuncs parses every non-test .go file of the package directory
// dir (absolute) and indexes its functions; refs are made relative to specRoot.
func LoadPackageFuncs(specRoot, dir string) (*PackageFuncs, error) {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	p := &PackageFuncs{Fset: token.NewFileSet(), funcs: map[string]*PackageFunc{}, named: map[string][]*PackageFunc{}}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(p.Fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		rel, err := filepath.Rel(specRoot, path)
		if err != nil {
			return nil, err
		}
		rel = filepath.ToSlash(rel)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			symbol := fn.Name.Name
			if fn.Recv != nil {
				symbol = receiverBaseTypeName(fn.Recv) + "." + fn.Name.Name
			}
			pf := &PackageFunc{Ref: rel + ":" + symbol, Decl: fn, File: file, Atom: isAtomShapedMethod(fn)}
			p.funcs[symbol] = pf
			if fn.Recv != nil {
				p.named[fn.Name.Name] = append(p.named[fn.Name.Name], pf)
			}
		}
	}
	return p, nil
}

// isAtomShapedMethod: a documented method with no parameters and one result.
func isAtomShapedMethod(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || fn.Doc == nil || strings.TrimSpace(fn.Doc.Text()) == "" {
		return false
	}
	if fn.Type.Params != nil && len(fn.Type.Params.List) != 0 {
		return false
	}
	return fn.Type.Results != nil && len(fn.Type.Results.List) == 1 && len(fn.Type.Results.List[0].Names) <= 1
}

// Lookup returns the function or method declared as symbol ("name" or
// "Type.name"), or nil.
func (p *PackageFuncs) Lookup(symbol string) *PackageFunc { return p.funcs[symbol] }

// Callees returns the functions and methods of this package that fn calls
// directly, in call order. A bare call resolves to a package function of that
// name; a selector call x.m(...) resolves to every method named m declared in
// the package (without type information the receiver is unknown, so every
// candidate counts). A call that resolves to nothing here (a builtin, a
// conversion, another package, a method of a type declared elsewhere) is not
// a callee.
func (p *PackageFuncs) Callees(from *PackageFunc) []*PackageFunc {
	fn := from.Decl
	imported := importNames(from.File)
	var out []*PackageFunc
	seen := map[*PackageFunc]bool{}
	add := func(pf *PackageFunc) {
		if pf != nil && pf.Decl != fn && !seen[pf] {
			seen[pf] = true
			out = append(out, pf)
		}
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			if pf := p.funcs[fun.Name]; pf != nil && pf.Decl.Recv == nil {
				add(pf)
			}
		case *ast.SelectorExpr:
			if pkg, ok := fun.X.(*ast.Ident); ok && imported[pkg.Name] {
				return true
			}
			for _, pf := range p.named[fun.Sel.Name] {
				add(pf)
			}
		}
		return true
	})
	return out
}

// Helpers returns the helpers reachable from start: the package functions and
// non-atom methods that start calls, and the helpers those call in turn. It
// never descends into an atom: an atom has its own phrase and its own pair.
func (p *PackageFuncs) Helpers(start *PackageFunc) []*PackageFunc {
	var out []*PackageFunc
	seen := map[*PackageFunc]bool{start: true}
	queue := []*PackageFunc{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, callee := range p.Callees(current) {
			if seen[callee] || callee.Atom {
				continue
			}
			seen[callee] = true
			out = append(out, callee)
			queue = append(queue, callee)
		}
	}
	return out
}

// HelperRefs returns, for the atom-shaped implemented_by refs of one
// requirement, the "file:symbol" refs of every helper their code calls (see
// Helpers), in discovery order, without the refs already given.
func HelperRefs(specRoot string, implementedBy []string) ([]string, error) {
	given := map[string]bool{}
	for _, ref := range implementedBy {
		given[ref] = true
	}
	packages := map[string]*PackageFuncs{}
	var out []string
	for _, ref := range implementedBy {
		file, symbol, ok := ParseFileColonSymbol(ref)
		if !ok || !strings.HasSuffix(file, ".go") {
			continue
		}
		dir := filepath.Dir(filepath.Join(specRoot, filepath.FromSlash(file)))
		pkg, cached := packages[dir]
		if !cached {
			if _, err := os.Stat(dir); err != nil {
				return nil, err
			}
			loaded, err := LoadPackageFuncs(specRoot, dir)
			if err != nil {
				return nil, err
			}
			pkg = loaded
			packages[dir] = pkg
		}
		start := pkg.Lookup(symbol)
		if start == nil || !start.Atom {
			continue // helpers belong to atoms; a plain function's call tree is not one phrase
		}
		for _, helper := range pkg.Helpers(start) {
			if !given[helper.Ref] {
				given[helper.Ref] = true
				out = append(out, helper.Ref)
			}
		}
	}
	return out, nil
}

// importNames returns the names under which file refers to its imports.
func importNames(file *ast.File) map[string]bool {
	names := map[string]bool{}
	for _, imp := range file.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		name := filepath.Base(path)
		if major := strings.TrimPrefix(name, "v"); major != name && major != "" && strings.Trim(major, "0123456789") == "" {
			name = filepath.Base(filepath.Dir(path)) // math/rand/v2 is rand
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		names[name] = true
	}
	return names
}
