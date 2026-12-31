package gate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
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

// PackageFuncs indexes the functions and methods of one authored package
// directory, without its tests (but see testView). It is a static, syntactic
// view: no type checking.
type PackageFuncs struct {
	Fset  *token.FileSet
	funcs map[string]*PackageFunc   // "name" (function) or "Type.name" (method)
	named map[string][]*PackageFunc // method name -> every method with that name
	types map[string]bool           // declared type names, filled on first use
	files []*ast.File               // parsed non-test files, in path order
	// atomRefs, when set, are the refs that stand as atoms (see LimitAtomsTo).
	atomRefs map[string]bool
	decls    map[string][]*pkgDecl // filled by declarations
	sources  map[string][]byte     // file contents, filled by source
}

// LimitAtomsTo makes only the methods whose refs are in refs stand as atoms
// for Helpers and StrictShape. Atom-shaped means documented, no parameters and
// one result, which an ordinary documented method can also be; once the caller
// knows which methods requirements actually name (implemented_by, or the
// subjects recorded by tests), an atom-shaped method that none names is a
// helper like any other: its code joins the atom's pair and shape. Without a
// limit, every atom-shaped method stands as an atom.
func (p *PackageFuncs) LimitAtomsTo(refs map[string]bool) { p.atomRefs = refs }

// standsAsAtom reports whether pf is an atom for the helper walk.
func (p *PackageFuncs) standsAsAtom(pf *PackageFunc) bool {
	return pf.Atom && (p.atomRefs == nil || p.atomRefs[pf.Ref])
}

// Files returns the parsed non-test files of the package, in path order.
func (p *PackageFuncs) Files() []*ast.File { return p.files }

// Funcs returns every indexed function and method, in declaration order.
func (p *PackageFuncs) Funcs() []*PackageFunc {
	var out []*PackageFunc
	for _, file := range p.files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			symbol := fn.Name.Name
			if fn.Recv != nil {
				symbol = receiverBaseTypeName(fn.Recv) + "." + fn.Name.Name
			}
			if pf := p.funcs[symbol]; pf != nil && pf.Decl == fn {
				out = append(out, pf)
			}
		}
	}
	return out
}

// LoadPackageFuncs parses every non-test .go file of the package directory
// dir (absolute) and indexes its functions; refs are made relative to specRoot.
func LoadPackageFuncs(specRoot, dir string) (*PackageFuncs, error) {
	paths, err := fsio.Files(dir, "", ".go")
	if err != nil {
		return nil, err
	}
	p := &PackageFuncs{Fset: token.NewFileSet(), funcs: map[string]*PackageFunc{}, named: map[string][]*PackageFunc{}}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(p.Fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		if err := p.addFile(specRoot, path, file); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// addFile indexes the functions of one parsed file.
func (p *PackageFuncs) addFile(specRoot, path string, file *ast.File) error {
	p.files = append(p.files, file)
	rel, err := filepath.Rel(specRoot, path)
	if err != nil {
		return err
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
	return nil
}

// testView is what the tests of package name in dir see: their own _test.go
// files and, unless name is the external test package, the package itself.
// The non-test files of p are shared, not parsed again.
func (p *PackageFuncs) testView(specRoot, dir, name string) (*PackageFuncs, error) {
	v := &PackageFuncs{Fset: p.Fset, funcs: map[string]*PackageFunc{}, named: map[string][]*PackageFunc{}, atomRefs: p.atomRefs}
	external := strings.HasSuffix(name, "_test") && (len(p.files) == 0 || p.files[0].Name.Name != name)
	if !external {
		v.files = slices.Clone(p.files)
		maps.Copy(v.funcs, p.funcs)
		for method, fns := range p.named {
			v.named[method] = slices.Clone(fns)
		}
	}
	paths, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	for _, path := range paths {
		file, err := parser.ParseFile(v.Fset, path, nil, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		if file.Name.Name != name {
			continue
		}
		if err := v.addFile(specRoot, path, file); err != nil {
			return nil, err
		}
	}
	return v, nil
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
			if seen[callee] || p.standsAsAtom(callee) {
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
// Helpers), in discovery order, without the refs already given. atomRefs, when
// not nil, limits which methods stand as atoms (see LimitAtomsTo): pass every
// ref the domain's requirements implement.
//
// packages caches the loaded packages across calls (CachedPackageFuncs): a
// caller that walks many atoms of the same packages passes one map to every
// call; a single walk passes a fresh one.
func HelperRefs(specRoot string, implementedBy []string, atomRefs map[string]bool, packages map[string]*PackageFuncs) ([]string, error) {
	given := map[string]bool{}
	for _, ref := range implementedBy {
		given[ref] = true
	}
	var out []string
	for _, ref := range implementedBy {
		file, symbol, ok := ParseFileColonSymbol(ref)
		if !ok || !strings.HasSuffix(file, ".go") {
			continue
		}
		dir := filepath.Dir(filepath.Join(specRoot, filepath.FromSlash(file)))
		pkg, err := CachedPackageFuncs(specRoot, dir, atomRefs, packages)
		if err != nil {
			return nil, err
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

// CachedPackageFuncs returns the package in dir from cache, loading it on
// first use with its atoms limited to atomRefs. A missing directory is an
// error and is not cached.
func CachedPackageFuncs(specRoot, dir string, atomRefs map[string]bool, cache map[string]*PackageFuncs) (*PackageFuncs, error) {
	if pkg, ok := cache[dir]; ok {
		return pkg, nil
	}
	if _, err := os.Stat(dir); err != nil {
		return nil, err
	}
	pkg, err := LoadPackageFuncs(specRoot, dir)
	if err != nil {
		return nil, err
	}
	pkg.LimitAtomsTo(atomRefs)
	cache[dir] = pkg
	return pkg, nil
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
