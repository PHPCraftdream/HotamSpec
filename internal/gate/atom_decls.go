package gate

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ReachedDecl is a declaration of the domain module that an atom's code
// depends on: a const, var, type, function, method or init.
type ReachedDecl struct {
	Ref   string // "file:name", for the reader
	Key   string // "package dir:name": survives a move between files
	Text  string // source as written, without the doc comment
	Canon string // tokens only: no comments, no layout
	Test  bool   // reached only from a verified_by test
}

// pkgDecl is one package-level const, var or type name.
type pkgDecl struct {
	file *ast.File
	tok  token.Token // token.CONST, token.VAR or token.TYPE

	typ   *ast.TypeSpec // types
	vtype ast.Expr      // effective type of a const or var
	value ast.Expr      // effective value expression
	iota  int           // -1 when the value does not use iota
}

type declID struct {
	node ast.Node
	name string
}

type walkNode struct {
	pkg   *PackageFuncs
	dir   string
	file  *ast.File
	roots []ast.Node
	local ast.Node // the function whose locals are not package names
}

type declWalker struct {
	specRoot, modRoot, modPath string
	atomRefs, listed           map[string]bool
	cache                      map[string]*PackageFuncs
	seen                       map[declID]bool
	closures                   map[*PackageFuncs][]string
	views                      map[string]*PackageFuncs // "dir\x00package" -> test view
	overlay                    map[string]*PackageFuncs // dir -> view of the test being walked
	inTests                    bool
	queue                      []walkNode
	out                        []ReachedDecl
	err                        error
}

// ReachedDecls returns what the implemented_by functions and the bodies of the
// verified_by tests reach transitively inside their module: the former first,
// each group sorted by Key. Like Helpers it is syntactic, errs toward more and
// never enters another atom. Functions named in listed are walked but not
// returned. Vendored and generated files and the recorder are skipped.
func ReachedDecls(specRoot string, implementedBy, verifiedBy []string, atomRefs, listed map[string]bool, packages map[string]*PackageFuncs) ([]ReachedDecl, error) {
	w := &declWalker{specRoot: specRoot, atomRefs: atomRefs, listed: listed, cache: packages,
		seen: map[declID]bool{}, closures: map[*PackageFuncs][]string{}, views: map[string]*PackageFuncs{}}
	for _, ref := range implementedBy {
		file, symbol, ok := ParseFileColonSymbol(ref)
		if !ok || !strings.HasSuffix(file, ".go") {
			continue
		}
		dir := filepath.Dir(filepath.Join(specRoot, filepath.FromSlash(file)))
		pkg := w.load(dir)
		if w.err != nil {
			return nil, w.err
		}
		w.start(pkg, dir, symbol)
	}
	w.drain()
	w.inTests = true
	for _, ref := range verifiedBy {
		if w.err != nil {
			break
		}
		w.test(ref)
	}
	if w.err != nil {
		return nil, w.err
	}
	slices.SortFunc(w.out, func(a, b ReachedDecl) int {
		if a.Test != b.Test {
			if a.Test {
				return 1
			}
			return -1
		}
		if c := strings.Compare(a.Key, b.Key); c != 0 {
			return c
		}
		return strings.Compare(a.Canon, b.Canon)
	})
	return w.out, nil
}

// start queues the function called symbol in pkg as a root of the walk.
func (w *declWalker) start(pkg *PackageFuncs, dir, symbol string) {
	fn := pkg.Lookup(symbol)
	if fn == nil || w.seen[declID{node: fn.Decl}] || pkg.vendored(fn.File) {
		return
	}
	if w.modPath == "" {
		w.modRoot, w.modPath = moduleOf(w.specRoot, dir)
	}
	w.seen[declID{node: fn.Decl}] = true
	w.queue = append(w.queue, walkNode{pkg: pkg, dir: dir, file: fn.File, roots: []ast.Node{fn.Decl}, local: fn.Decl})
}

func (w *declWalker) drain() {
	for len(w.queue) > 0 && w.err == nil {
		n := w.queue[0]
		w.queue = w.queue[1:]
		w.walk(n)
	}
}

// test walks what one verified_by test reaches. Its package is seen with its
// _test.go files, also when the external test package imports it.
func (w *declWalker) test(ref string) {
	file, symbol, ok := ParseFileColonSymbol(ref)
	if !ok || !strings.HasSuffix(file, ".go") {
		return
	}
	path := filepath.Join(w.specRoot, filepath.FromSlash(file))
	dir := filepath.Dir(path)
	head, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.PackageClauseOnly)
	if err != nil {
		w.err = err
		return
	}
	w.overlay = nil
	base := w.load(dir)
	if w.err != nil {
		return
	}
	name := head.Name.Name
	own := name
	if files := base.Files(); len(files) > 0 && strings.HasSuffix(name, "_test") {
		own = files[0].Name.Name
	}
	tested := w.view(base, dir, own)
	pkg := tested
	if own != name {
		pkg = w.view(base, dir, name)
	}
	if w.err != nil {
		return
	}
	w.overlay = map[string]*PackageFuncs{dir: tested}
	clear(w.closures)
	w.start(pkg, dir, symbol)
	w.drain()
}

func (w *declWalker) view(base *PackageFuncs, dir, name string) *PackageFuncs {
	key := dir + "\x00" + name
	if v, ok := w.views[key]; ok {
		return v
	}
	v, err := base.testView(w.specRoot, dir, name)
	if err != nil {
		w.err = err
		return &PackageFuncs{}
	}
	w.views[key] = v
	return v
}

// moduleOf finds the go.mod governing dir, looking no higher than specRoot.
func moduleOf(specRoot, dir string) (root, path string) {
	for d := dir; ; d = filepath.Dir(d) {
		if data, err := os.ReadFile(filepath.Join(d, "go.mod")); err == nil {
			for _, line := range strings.Split(string(data), "\n") {
				if fields := strings.Fields(line); len(fields) == 2 && fields[0] == "module" {
					return d, strings.Trim(fields[1], `"`)
				}
			}
			return "", ""
		}
		if rel, err := filepath.Rel(specRoot, d); err != nil || rel == "." || filepath.Dir(d) == d {
			return "", ""
		}
	}
}

func (w *declWalker) load(dir string) *PackageFuncs {
	if view, ok := w.overlay[dir]; ok {
		return view
	}
	pkg, err := CachedPackageFuncs(w.specRoot, dir, w.atomRefs, w.cache)
	if err != nil {
		w.err = err
		return &PackageFuncs{}
	}
	return pkg
}

// imports maps the names file imports to module package dirs ("" when outside
// the module) and lists the dot-imported module dirs.
func (w *declWalker) imports(file *ast.File) (map[string]string, []string) {
	names := map[string]string{}
	var dots []string
	for _, spec := range file.Imports {
		path, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		dir := ""
		// The recorder is vendored in a domain; in the engine it is a source.
		recorder := strings.HasSuffix(path, "/internal/recorder/canon")
		if !recorder && w.modPath != "" && (path == w.modPath || strings.HasPrefix(path, w.modPath+"/")) {
			dir = filepath.Join(w.modRoot, filepath.FromSlash(strings.TrimPrefix(path, w.modPath)))
			if info, err := os.Stat(dir); err != nil || !info.IsDir() {
				dir = ""
			}
		}
		name := path[strings.LastIndex(path, "/")+1:]
		if dir != "" {
			if files := w.load(dir).Files(); len(files) > 0 {
				name = files[0].Name.Name
			}
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		switch {
		case name != ".":
			names[name] = dir
		case dir != "":
			dots = append(dots, dir)
		}
	}
	return names, dots
}

// closure is dir, seen as pkg, and every module package they import, directly
// or not: where the method behind x.m may be declared.
func (w *declWalker) closure(pkg *PackageFuncs, dir string) []string {
	if c, ok := w.closures[pkg]; ok {
		return c
	}
	out := []string{dir}
	seen := map[string]bool{dir: true}
	for i := 0; i < len(out); i++ {
		files := w.load(out[i]).Files()
		if i == 0 && pkg != w.load(dir) { // an external test package
			files = append(slices.Clip(files), pkg.Files()...)
		}
		for _, file := range files {
			names, dots := w.imports(file)
			for _, next := range names {
				dots = append(dots, next)
			}
			slices.Sort(dots)
			for _, next := range dots {
				if next != "" && !seen[next] {
					seen[next] = true
					out = append(out, next)
				}
			}
		}
	}
	w.closures[pkg] = out
	return out
}

func (w *declWalker) walk(n walkNode) {
	imports, dots := w.imports(n.file)
	skip := map[*ast.Ident]bool{}
	var visit func(ast.Node) bool
	visit = func(node ast.Node) bool {
		switch x := node.(type) {
		case *ast.FuncDecl:
			skip[x.Name] = true
		case *ast.TypeSpec:
			skip[x.Name] = true
		case *ast.Field:
			for _, name := range x.Names {
				skip[name] = true
			}
		case *ast.ValueSpec:
			for _, name := range x.Names {
				skip[name] = true
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Obj == nil {
				if dir, imported := imports[id.Name]; imported {
					if dir != "" {
						w.name(w.load(dir), dir, x.Sel.Name)
					}
					return false
				}
			}
			for _, dir := range w.closure(n.pkg, n.dir) {
				w.methods(w.load(dir), dir, x.Sel.Name)
			}
			if n.pkg != w.load(n.dir) {
				w.methods(n.pkg, n.dir, x.Sel.Name)
			}
			ast.Inspect(x.X, visit)
			return false
		case *ast.Ident:
			local := n.local != nil && x.Obj != nil && x.Obj.Pos() >= n.local.Pos() && x.Obj.Pos() < n.local.End()
			if !skip[x] && !local {
				w.name(n.pkg, n.dir, x.Name)
				for _, dir := range dots {
					w.name(w.load(dir), dir, x.Name)
				}
			}
		}
		return true
	}
	for _, root := range n.roots {
		if root != nil {
			ast.Inspect(root, visit)
		}
	}
}

// name reaches the package-level declarations called name in pkg.
func (w *declWalker) name(pkg *PackageFuncs, dir, name string) {
	if fn := pkg.Lookup(name); fn != nil && fn.Decl.Recv == nil && name != "init" {
		w.function(pkg, dir, fn)
	}
	for _, d := range pkg.declarations()[name] {
		w.declaration(pkg, dir, name, d)
	}
}

func (w *declWalker) methods(pkg *PackageFuncs, dir, name string) {
	for _, fn := range pkg.named[name] {
		if !pkg.standsAsAtom(fn) {
			w.function(pkg, dir, fn)
		}
	}
}

func (w *declWalker) function(pkg *PackageFuncs, dir string, fn *PackageFunc) {
	id := declID{node: fn.Decl}
	if w.seen[id] || pkg.vendored(fn.File) {
		return
	}
	w.seen[id] = true
	w.queue = append(w.queue, walkNode{pkg: pkg, dir: dir, file: fn.File, roots: []ast.Node{fn.Decl}, local: fn.Decl})
	if !w.listed[fn.Ref] {
		symbol := fn.Ref[strings.LastIndex(fn.Ref, ":")+1:]
		w.emit(pkg, dir, fn.File, symbol, pkg.source(fn.Decl), "")
	}
}

func (w *declWalker) declaration(pkg *PackageFuncs, dir, name string, d *pkgDecl) {
	var node ast.Node = d.typ
	if d.tok != token.TYPE {
		node = d.value
		if d.value == nil {
			node = d.vtype
		}
	}
	id := declID{node: node, name: name}
	if w.seen[id] || pkg.vendored(d.file) {
		return
	}
	w.seen[id] = true
	next := walkNode{pkg: pkg, dir: dir, file: d.file}
	var text, suffix string
	if d.tok == token.TYPE {
		next.roots = []ast.Node{d.typ}
		text = "type " + pkg.source(d.typ)
	} else {
		text = d.tok.String() + " " + name
		if d.vtype != nil {
			next.roots = append(next.roots, d.vtype)
			text += " " + pkg.source(d.vtype)
		}
		if d.value != nil {
			next.roots = append(next.roots, d.value)
			text += " = " + pkg.source(d.value)
		}
		if d.iota >= 0 {
			// The position is part of the value; a comment is not a token.
			suffix = " iota " + strconv.Itoa(d.iota)
			text += "  // iota = " + strconv.Itoa(d.iota)
		}
	}
	w.queue = append(w.queue, next)
	w.emit(pkg, dir, d.file, name, text, suffix)
	w.inits(pkg, dir, name, d)
}

// inits reaches the init functions that touch a var: a table filled there.
func (w *declWalker) inits(pkg *PackageFuncs, dir, name string, d *pkgDecl) {
	if d.tok != token.VAR {
		return
	}
	for _, file := range pkg.Files() {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Name.Name != "init" || fn.Body == nil {
				continue
			}
			touches := false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				touches = touches || ok && id.Name == name
				return !touches
			})
			if !touches || w.seen[declID{node: fn}] || pkg.vendored(file) {
				continue
			}
			w.seen[declID{node: fn}] = true
			w.queue = append(w.queue, walkNode{pkg: pkg, dir: dir, file: file, roots: []ast.Node{fn}, local: fn})
			w.emit(pkg, dir, file, "init", pkg.source(fn), "")
		}
	}
}

func (w *declWalker) emit(pkg *PackageFuncs, dir string, file *ast.File, name, text, canonSuffix string) {
	rel := func(path string) string {
		if r, err := filepath.Rel(w.specRoot, path); err == nil {
			path = r
		}
		return filepath.ToSlash(path)
	}
	w.out = append(w.out, ReachedDecl{
		Ref:  rel(pkg.Fset.Position(file.Pos()).Filename) + ":" + name,
		Key:  rel(dir) + ":" + name,
		Text: text, Canon: CanonicalTokens(text) + canonSuffix, Test: w.inTests,
	})
}

// declarations indexes the package-level consts, vars and types by name.
func (p *PackageFuncs) declarations() map[string][]*pkgDecl {
	if p.decls != nil {
		return p.decls
	}
	p.decls = map[string][]*pkgDecl{}
	add := func(name string, d *pkgDecl) {
		if name != "_" {
			p.decls[name] = append(p.decls[name], d)
		}
	}
	for _, file := range p.files {
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			// A const spec without values repeats the previous one.
			var last *ast.ValueSpec
			for i, spec := range gd.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(s.Name.Name, &pkgDecl{file: file, tok: token.TYPE, typ: s, iota: -1})
				case *ast.ValueSpec:
					from := s
					if gd.Tok == token.CONST {
						if len(s.Values) > 0 {
							last = s
						} else if last != nil {
							from = last
						}
					}
					for j, name := range s.Names {
						d := &pkgDecl{file: file, tok: gd.Tok, vtype: from.Type, iota: -1}
						if j < len(from.Values) {
							d.value = from.Values[j]
						} else if len(from.Values) > 0 {
							d.value = from.Values[0]
						}
						if gd.Tok == token.CONST && d.value != nil && usesIota(d.value) {
							d.iota = i
						}
						add(name.Name, d)
					}
				}
			}
		}
	}
	return p.decls
}

func usesIota(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && id.Name == "iota"
		return !found
	})
	return found
}

// vendored reports whether file is an engine-written copy, not domain code.
func (p *PackageFuncs) vendored(file *ast.File) bool {
	return IsGeneratedOrVendoredFile(p.Fset.Position(file.Pos()).Filename)
}

// source is node's text as written; empty if the file can no longer be read.
func (p *PackageFuncs) source(node ast.Node) string {
	from := p.Fset.PositionFor(node.Pos(), false)
	to := p.Fset.PositionFor(node.End(), false)
	data, ok := p.sources[from.Filename]
	if !ok {
		data, _ = os.ReadFile(from.Filename)
		if p.sources == nil {
			p.sources = map[string][]byte{}
		}
		p.sources[from.Filename] = data
	}
	if from.Offset > to.Offset || to.Offset > len(data) {
		return ""
	}
	return strings.ReplaceAll(string(data[from.Offset:to.Offset]), "\r\n", "\n")
}

// CanonicalTokens reduces Go source to its tokens, so that comments, layout
// and line endings do not change it.
func CanonicalTokens(src string) string {
	data := []byte(strings.ReplaceAll(src, "\r", ""))
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", fset.Base(), len(data)), data, nil, 0)
	var out []string
	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		switch {
		case tok == token.SEMICOLON:
			lit = ";"
		case lit == "":
			lit = tok.String()
		}
		// A separator before a closing bracket only records the line layout.
		if tok == token.RPAREN || tok == token.RBRACE || tok == token.RBRACK {
			for len(out) > 0 && (out[len(out)-1] == ";" || out[len(out)-1] == ",") {
				out = out[:len(out)-1]
			}
		}
		out = append(out, lit)
	}
	for len(out) > 0 && out[len(out)-1] == ";" {
		out = out[:len(out)-1]
	}
	return strings.Join(out, " ")
}
