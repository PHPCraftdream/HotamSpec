package main

// Test-level selection: inside each selected package, run only the tests
// that can reach what changed.
//
// The module's Go files are read with go/parser alone (no type checking), so
// the reach is by name and errs toward more:
//   - every top-level declaration is a node: a function, a method, a type, a
//     var or a const, its doc comment included;
//   - a node refers to every name it mentions: a plain name means the
//     declaration of that name in its own package, `pkg.Name` the declaration
//     in that imported package of the module, and `x.Name` any method called
//     Name in the module (the receiver's type is not known without types);
//   - a method the standard library calls through an interface (implicit) has
//     no call to follow, so reaching it reaches its receiver type;
//   - a node that names "./cmd/hotam" (a test that builds and runs the hotam
//     binary) refers to that binary's main;
//   - an init function or a `var _ = ...` registration that is reached also
//     reaches the vars it touches, since it changes them while the package
//     starts.
//
// A test is selected when it can reach a changed declaration: one whose lines,
// in the current file or in the base file, a diff touches. A diff outside any
// declaration (imports, the package clause) touches every declaration of its
// file. A changed data file (anything that is not a Go file of a listed
// package, a fixture module under testdata included) is reached by the
// test-file declarations that name it in a string literal: its path, its
// path relative to the package, a directory above it, or its base name; a
// literal relative to the package directory ("../../domains/x/graph.json")
// and a run of literals joined by filepath.Join ("domains", "x") count as the
// path they spell.
//
// Not modelled, on purpose: a test that executes other tests in a subprocess
// (a diagnosis running verified_by tests) is not taken to reach what those
// tests reach. Those tests are selected by their own reach, so a change that
// breaks one shows there first; the full run at the end of the sprint runs
// everything.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
)

type symKey struct {
	pkg, name string
	method    bool
}

// anyMethod is the key a call `x.Name` refers to: every method called Name.
func anyMethod(name string) symKey { return symKey{pkg: "*", name: name, method: true} }

// implicit are the method names the standard library calls without the
// module spelling the call: fmt, errors, encoding, sort, heap, io, fs, flag,
// database/sql, net/http.
var implicit = map[string]bool{
	"String": true, "GoString": true, "Format": true, "Error": true, "Unwrap": true, "Is": true, "As": true,
	"MarshalJSON": true, "UnmarshalJSON": true, "MarshalText": true, "UnmarshalText": true,
	"MarshalBinary": true, "UnmarshalBinary": true, "MarshalXML": true, "UnmarshalXML": true,
	"MarshalXMLAttr": true, "UnmarshalXMLAttr": true, "GobEncode": true, "GobDecode": true, "IsZero": true,
	"Len": true, "Less": true, "Swap": true, "Push": true, "Pop": true,
	"Read": true, "Write": true, "Close": true, "Seek": true, "ReadFrom": true, "WriteTo": true,
	"Open": true, "Stat": true, "ReadDir": true, "ReadFile": true,
	"Set": true, "IsBoolFlag": true, "Scan": true, "Value": true, "ServeHTTP": true,
}

// keys are what reaching this declaration reaches.
func (n *node) keys() []symKey {
	out := []symKey{n.key}
	if n.key.method {
		out = append(out, anyMethod(n.key.name))
		if implicit[n.key.name] && n.recv != "" {
			out = append(out, symKey{pkg: n.key.pkg, name: n.recv})
		}
	}
	return out
}

type node struct {
	key      symKey
	recv     string // receiver type of a method
	file     string
	from, to int
	testFile bool
	entry    bool // a Test/Fuzz/Example function or TestMain in a test file
	initSide bool // an init function or a blank var
	isVar    bool
	refs     []symKey
	literals []string // repo-relative paths and bare names it spells
	embeds   []string // repo-relative //go:embed patterns
	reached  bool
}

// goFile is one Go file of the module as the selection reads it.
type goFile struct {
	pkg      string // module-relative package directory ("cmd/hotam", ".")
	file     string // repo-relative path
	testFile bool
	text     []byte
}

type moduleIndex struct {
	nodes     []*node
	byFile    map[string][]*node
	byKey     map[symKey][]*node
	referrers map[symKey][]*node
	files     map[string]bool
}

// pkgNames maps a module-relative package directory to its package name, so
// an import without an alias is known by the name its package declares.
func buildIndex(files []goFile, pkgNames map[string]string) *moduleIndex {
	idx := &moduleIndex{
		byFile:    map[string][]*node{},
		byKey:     map[symKey][]*node{},
		referrers: map[symKey][]*node{},
		files:     map[string]bool{},
	}
	for _, f := range files {
		idx.files[f.file] = true
		for _, n := range parseNodes(f, pkgNames) {
			idx.nodes = append(idx.nodes, n)
			idx.byFile[f.file] = append(idx.byFile[f.file], n)
			idx.byKey[n.key] = append(idx.byKey[n.key], n)
			for _, r := range n.refs {
				idx.referrers[r] = append(idx.referrers[r], n)
			}
		}
	}
	return idx
}

func parseNodes(f goFile, pkgNames map[string]string) []*node {
	fset := token.NewFileSet()
	parsed, err := parser.ParseFile(fset, f.file, f.text, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil || parsed == nil {
		return nil
	}
	imports := map[string]string{} // local name -> module-relative package, "" if outside the module
	var dotImports []string
	for _, spec := range parsed.Imports {
		importPath, _ := strconv.Unquote(spec.Path.Value)
		target := ""
		if importPath == modulePath {
			target = "."
		} else if strings.HasPrefix(importPath, modulePath+"/") {
			target = strings.TrimPrefix(importPath, modulePath+"/")
		}
		name := path.Base(importPath)
		if target != "" && pkgNames[target] != "" {
			name = pkgNames[target]
		}
		if spec.Name != nil {
			name = spec.Name.Name
		}
		if name == "." {
			if target != "" {
				dotImports = append(dotImports, target)
			}
			continue
		}
		imports[name] = target
	}
	line := func(p token.Pos) int { return fset.Position(p).Line }
	var out []*node
	add := func(key symKey, from, to int, body ast.Node, doc *ast.CommentGroup, isVar bool) *node {
		n := &node{key: key, file: f.file, from: from, to: to, testFile: f.testFile, isVar: isVar}
		n.refs, n.literals = collect(body, f.pkg, imports, dotImports)
		n.embeds = embedPatterns(doc, f.pkg)
		out = append(out, n)
		return n
	}
	for _, decl := range parsed.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			from := line(d.Pos())
			if d.Doc != nil {
				from = line(d.Doc.Pos())
			}
			key := symKey{pkg: f.pkg, name: d.Name.Name, method: d.Recv != nil}
			n := add(key, from, line(d.End()), d, d.Doc, false)
			if d.Recv != nil && len(d.Recv.List) > 0 {
				n.recv = typeName(d.Recv.List[0].Type)
			}
			if d.Recv == nil {
				n.initSide = d.Name.Name == "init"
				n.entry = f.testFile && isEntry(d.Name.Name)
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			var constType ast.Expr // carried down an iota block
			for _, spec := range d.Specs {
				from, to, doc := line(spec.Pos()), line(spec.End()), docOf(spec)
				if !d.Lparen.IsValid() {
					from, to = line(d.Pos()), line(d.End())
					if d.Doc != nil {
						from, doc = line(d.Doc.Pos()), d.Doc
					}
				} else if doc != nil {
					from = line(doc.Pos())
				}
				switch s := spec.(type) {
				case *ast.TypeSpec:
					add(symKey{pkg: f.pkg, name: s.Name.Name}, from, to, s, doc, false)
				case *ast.ValueSpec:
					if s.Type != nil || len(s.Values) > 0 {
						constType = s.Type
					}
					for _, name := range s.Names {
						n := add(symKey{pkg: f.pkg, name: name.Name}, from, to, s, doc, d.Tok == token.VAR)
						if d.Tok == token.CONST && s.Type == nil && len(s.Values) == 0 && typeName(constType) != "" {
							n.refs = append(n.refs, symKey{pkg: f.pkg, name: typeName(constType)})
						}
						n.initSide = name.Name == "_"
					}
				}
			}
		}
	}
	return out
}

// typeName is the local name of a receiver or constant type: T, *T, T[K].
func typeName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return typeName(t.X)
	case *ast.IndexExpr:
		return typeName(t.X)
	case *ast.IndexListExpr:
		return typeName(t.X)
	}
	return ""
}

func docOf(spec ast.Spec) *ast.CommentGroup {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return s.Doc
	case *ast.ValueSpec:
		return s.Doc
	}
	return nil
}

func isEntry(name string) bool {
	if name == "TestMain" {
		return true
	}
	for _, prefix := range []string{"Test", "Fuzz", "Example"} {
		if name == prefix {
			return true
		}
		if strings.HasPrefix(name, prefix) {
			r := name[len(prefix)]
			if !(r >= 'a' && r <= 'z') {
				return true
			}
		}
	}
	return false
}

// collect gathers the names a declaration refers to and the paths it spells.
func collect(body ast.Node, pkg string, imports map[string]string, dotImports []string) ([]symKey, []string) {
	refs := map[symKey]bool{}
	var literals []string
	addLiteral := func(value string) {
		literals = append(literals, literalPaths(value, pkg)...)
	}
	var visit func(ast.Node) bool
	visit = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				if target, imported := imports[id.Name]; imported {
					if target != "" {
						refs[symKey{pkg: target, name: x.Sel.Name}] = true
					}
					return false
				}
			}
			refs[anyMethod(x.Sel.Name)] = true
			ast.Inspect(x.X, visit)
			return false
		case *ast.Ident:
			refs[symKey{pkg: pkg, name: x.Name}] = true
			for _, target := range dotImports {
				refs[symKey{pkg: target, name: x.Name}] = true
			}
		case *ast.BasicLit:
			if x.Kind == token.STRING {
				if value, err := strconv.Unquote(x.Value); err == nil {
					addLiteral(value)
					if strings.TrimPrefix(path.Clean(value), "./") == "cmd/hotam" {
						refs[symKey{pkg: "cmd/hotam", name: "main"}] = true
					}
				}
			}
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Join" {
				var run []string
				flush := func() {
					if len(run) > 1 {
						addLiteral(strings.Join(run, "/"))
					}
					run = run[:0]
				}
				for _, arg := range x.Args {
					if lit, ok := arg.(*ast.BasicLit); ok && lit.Kind == token.STRING {
						if value, err := strconv.Unquote(lit.Value); err == nil {
							run = append(run, value)
							continue
						}
					}
					flush()
				}
				flush()
			}
		}
		return true
	}
	if body != nil {
		ast.Inspect(body, visit)
	}
	out := make([]symKey, 0, len(refs))
	for r := range refs {
		out = append(out, r)
	}
	return out, literals
}

// literalPaths reads a string literal as the paths it may name: as written
// (repo-relative) and, when it climbs or names a file, relative to the
// package directory. A bare name is kept as it is.
func literalPaths(value, pkg string) []string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "\\", "/"))
	if value == "" || strings.ContainsAny(value, "\n\t*%{}<>|") || len(value) > 200 {
		return nil
	}
	if !strings.Contains(value, "/") {
		return []string{value}
	}
	var out []string
	if clean := path.Clean(value); !strings.HasPrefix(clean, "../") && !path.IsAbs(clean) {
		out = append(out, strings.TrimPrefix(clean, "./"))
	}
	if pkg != "" {
		if joined := path.Clean(path.Join(pkg, value)); !strings.HasPrefix(joined, "../") {
			out = append(out, joined)
		}
	}
	return out
}

func embedPatterns(doc *ast.CommentGroup, pkg string) []string {
	if doc == nil {
		return nil
	}
	var out []string
	for _, c := range doc.List {
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		if !strings.HasPrefix(text, "go:embed ") {
			continue
		}
		for _, pattern := range strings.Fields(strings.TrimPrefix(text, "go:embed ")) {
			out = append(out, path.Clean(path.Join(pkg, pattern)))
		}
	}
	return out
}

// namesData reports whether a literal (a repo-relative path or a bare name)
// names the data file. A bare name names a file by its base name anywhere,
// or by any part of its path below the node's own package directory.
func namesData(literal, file, pkg string) bool {
	if !strings.Contains(literal, "/") {
		if path.Base(file) == literal {
			return true
		}
		prefix := pkg + "/"
		if pkg == "." {
			prefix = ""
		}
		if pkg != "" && strings.HasPrefix(file, prefix) {
			for _, part := range strings.Split(strings.TrimPrefix(file, prefix), "/") {
				if part == literal {
					return true
				}
			}
		}
		return false
	}
	return file == literal || strings.HasPrefix(file, literal+"/") || strings.HasSuffix(file, "/"+literal)
}

func embedMatches(pattern, file string) bool {
	if matched, err := path.Match(pattern, file); err == nil && matched {
		return true
	}
	return file == pattern || strings.HasPrefix(file, pattern+"/")
}

// lineRange is an inclusive run of lines; an empty run (to < from) marks the
// place of a pure deletion, between lines to and from.
type lineRange struct{ from, to int }

func (r lineRange) touches(n *node) bool {
	if r.to < r.from {
		return n.from <= r.from && r.to <= n.to
	}
	return r.from <= n.to && n.from <= r.to
}

// fileChange is what a diff says about one file.
type fileChange struct {
	file     string
	current  []lineRange // in the working tree; nil with whole marks every line
	base     []lineRange // in the base version
	whole    bool        // added, removed or untracked: every declaration
	baseText []byte      // the base version, if the file existed there
}

// selection is the outcome for the packages the package-level rule chose.
type selection struct {
	tests map[string][]string // package -> selected test names
	whole map[string]bool     // packages whose TestMain is reached
}

// selectTests seeds the changed declarations and data files, walks the reach
// backwards, and names, per package, the tests that can reach a seed.
// isGoSource tells a Go file of a listed package from data (a fixture module
// under testdata is data); pkgOf names the package of a Go source file.
func selectTests(idx *moduleIndex, changes []fileChange, isGoSource func(file string) bool, pkgOf func(file string) string, pkgNames map[string]string) selection {
	var queue []symKey
	reach := func(n *node) {
		if n.reached {
			return
		}
		n.reached = true
		queue = append(queue, n.keys()...)
		if n.initSide {
			for _, r := range n.refs {
				for _, target := range idx.byKey[r] {
					if target.isVar {
						queue = append(queue, target.key)
					}
				}
			}
		}
	}
	for _, change := range changes {
		// A Go file may be embedded too: who reads its text is reached by any change in it.
		source := isGoSource(change.file)
		for _, n := range idx.nodes {
			if source && embedsFile(n, change.file) || !source && namesFile(n, change.file) {
				reach(n)
			}
		}
		if !source {
			continue
		}
		current := idx.byFile[change.file]
		seedLines(change.whole, change.current, current, reach)
		if change.baseText != nil {
			pkg := pkgOf(change.file)
			old := parseNodes(goFile{pkg: pkg, file: change.file, testFile: strings.HasSuffix(change.file, "_test.go"), text: change.baseText}, pkgNames)
			seedLines(change.whole, change.base, old, func(n *node) {
				queue = append(queue, n.keys()...)
				for _, same := range idx.byKey[n.key] {
					reach(same)
				}
			})
		}
	}
	seen := map[symKey]bool{}
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		if seen[k] {
			continue
		}
		seen[k] = true
		for _, n := range idx.referrers[k] {
			reach(n)
		}
	}
	out := selection{tests: map[string][]string{}, whole: map[string]bool{}}
	for _, n := range idx.nodes {
		if !n.reached || !n.entry {
			continue
		}
		if n.key.name == "TestMain" {
			out.whole[n.key.pkg] = true
			continue
		}
		out.tests[n.key.pkg] = append(out.tests[n.key.pkg], n.key.name)
	}
	for pkg, names := range out.tests {
		sort.Strings(names)
		out.tests[pkg] = dedupe(names)
	}
	return out
}

func embedsFile(n *node, file string) bool {
	return slices.ContainsFunc(n.embeds, func(pattern string) bool { return embedMatches(pattern, file) })
}

// namesFile: test-file declarations name the data they read; any declaration
// names what it embeds.
func namesFile(n *node, file string) bool {
	if embedsFile(n, file) {
		return true
	}
	if !n.testFile {
		return false
	}
	for _, literal := range n.literals {
		if namesData(literal, file, n.key.pkg) {
			return true
		}
	}
	return false
}

// establishedPackages are the packages with a test that reaches a declaration
// naming the data file by path or embedding it. A bare base name is too weak
// to count: many tests spell "graph.json" for a file of their own.
func establishedPackages(idx *moduleIndex, file string) map[string]bool {
	out := map[string]bool{}
	seen := map[*node]bool{}
	var queue []*node
	visit := func(n *node) {
		if !seen[n] {
			seen[n] = true
			queue = append(queue, n)
		}
	}
	for _, n := range idx.nodes {
		if pathNamesFile(n, file) {
			visit(n)
		}
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if n.entry {
			out[n.key.pkg] = true
		}
		for _, k := range n.keys() {
			for _, up := range idx.referrers[k] {
				visit(up)
			}
		}
	}
	return out
}

func pathNamesFile(n *node, file string) bool {
	for _, pattern := range n.embeds {
		if embedMatches(pattern, file) {
			return true
		}
	}
	if !n.testFile {
		return false
	}
	for _, literal := range n.literals {
		if strings.Contains(literal, "/") && namesData(literal, file, n.key.pkg) {
			return true
		}
	}
	return false
}

// seedLines reaches the nodes the line runs touch; a run outside every node
// (imports, the package clause) touches the whole file.
func seedLines(whole bool, runs []lineRange, nodes []*node, reach func(*node)) {
	if whole {
		for _, n := range nodes {
			reach(n)
		}
		return
	}
	for _, r := range runs {
		hit := false
		for _, n := range nodes {
			if r.touches(n) {
				reach(n)
				hit = true
			}
		}
		if !hit && r.to >= r.from {
			for _, n := range nodes {
				reach(n)
			}
		}
	}
}

func dedupe(sorted []string) []string {
	out := sorted[:0]
	for i, s := range sorted {
		if i == 0 || s != sorted[i-1] {
			out = append(out, s)
		}
	}
	return out
}

// parseHunks reads `git diff -U0` output for one file into line runs.
func parseHunks(diff string) (current, base []lineRange) {
	for _, l := range strings.Split(diff, "\n") {
		if !strings.HasPrefix(l, "@@ ") {
			continue
		}
		fields := strings.Fields(l)
		if len(fields) < 3 {
			continue
		}
		if r, ok := hunkRange(fields[1], "-"); ok {
			base = append(base, r)
		}
		if r, ok := hunkRange(fields[2], "+"); ok {
			current = append(current, r)
		}
	}
	return current, base
}

// hunkRange reads "-12,3" or "+7" (count 1) or "+7,0" (a deletion after 7).
func hunkRange(field, sign string) (lineRange, bool) {
	if !strings.HasPrefix(field, sign) {
		return lineRange{}, false
	}
	start, count := strings.TrimPrefix(field, sign), "1"
	if i := strings.IndexByte(start, ','); i >= 0 {
		start, count = start[:i], start[i+1:]
	}
	s, err1 := strconv.Atoi(start)
	c, err2 := strconv.Atoi(count)
	if err1 != nil || err2 != nil {
		return lineRange{}, false
	}
	if c == 0 {
		return lineRange{from: s + 1, to: s}, true
	}
	return lineRange{from: s, to: s + c - 1}, true
}
