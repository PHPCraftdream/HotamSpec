package gaps

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

// writtenObject is an object of two or more fields that test files write out
// field by field.
type writtenObject struct {
	text   string
	at     token.Position // the first place
	places []string       // the functions, or "variable x", that write it, in file order
	state  bool           // a state, not an operand of a value or two
}

// writtenObjects lists such objects in file order. An object whose fields come from
// parameters or local variables is left out: the same words mean another object in
// another test. stateField tells a field that
// holds a state enumeration.
func writtenObjects(fset *token.FileSet, files []*ast.File, stateField func(typ, field string) bool) []*writtenObject {
	var out []*writtenObject
	byText := map[string]*writtenObject{}
	add := func(lit *ast.CompositeLit, within ast.Node, place string) {
		typ := objectType(lit.Type)
		if typ == "" || len(lit.Elts) < 2 || usesLocals(lit, within) {
			return
		}
		var text bytes.Buffer
		if printer.Fprint(&text, token.NewFileSet(), lit) != nil {
			return
		}
		object := byText[text.String()]
		if object == nil {
			object = &writtenObject{text: text.String(), at: fset.Position(lit.Pos()), state: isStateObject(lit, typ, stateField)}
			byText[object.text] = object
			out = append(out, object)
		}
		if !slices.Contains(object.places, place) {
			object.places = append(object.places, place)
		}
	}
	addAll := func(root ast.Node, place string) {
		ast.Inspect(root, func(n ast.Node) bool {
			if lit, ok := n.(*ast.CompositeLit); ok {
				add(lit, root, place)
			}
			return true
		})
	}
	for _, file := range files {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				addAll(d, d.Name.Name)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, value := range vs.Values {
						place := "variable " + vs.Names[min(i, len(vs.Names)-1)].Name
						addAll(value, place)
					}
				}
			}
		}
	}
	return out
}

// usesLocals: a value inside n is declared in the function around it.
func usesLocals(n, within ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.KeyValueExpr:
			if _, field := e.Key.(*ast.Ident); field { // a field's name, not a value
				found = found || usesLocals(e.Value, within)
				return false
			}
		case *ast.Ident:
			if e.Obj != nil && e.Obj.Pos() >= within.Pos() && e.Obj.Pos() < within.End() {
				found = true
			}
		}
		return !found
	})
	return found
}

// objectType is the name of a struct-like type; an unnamed type is a table, not
// an object.
func objectType(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

// isStateObject: it holds other objects, sets a state, or has three fields or more.
func isStateObject(lit *ast.CompositeLit, typ string, stateField func(typ, field string) bool) bool {
	if len(lit.Elts) > 2 {
		return true
	}
	for _, elt := range lit.Elts {
		value := elt
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			value = kv.Value
			if key, ok := kv.Key.(*ast.Ident); ok && stateField(typ, key.Name) {
				return true
			}
		}
		if inner, ok := value.(*ast.CompositeLit); ok && len(inner.Elts) > 0 {
			return true
		}
	}
	return false
}

// sharedStateHints flags an object in one state that several tests write out:
// give the state a name and build it in one function.
func sharedStateHints(specRoot string, pkg *gate.PackageFuncs, m *packageModel) ([]Hint, error) {
	fset, files, err := testFiles(pkg)
	if err != nil {
		return nil, err
	}
	var hints []Hint
	for _, object := range writtenObjects(fset, files, func(typ, field string) bool {
		return m.enums[typeText(m.fieldTypeOf[fieldKey{typ, field}])] != nil
	}) {
		if !object.state || len(object.places) < 2 {
			continue
		}
		file, err := filepath.Rel(specRoot, object.at.Filename)
		if err != nil {
			return nil, err
		}
		hints = append(hints, Hint{Code: CodeSharedState, Ref: fmt.Sprintf("%s:%d", filepath.ToSlash(file), object.at.Line),
			Text: fmt.Sprintf("%s is written out in %s: name the state and build it in one function", shortText(object.text), strings.Join(object.places, ", "))})
	}
	return hints, nil
}

func shortText(text string) string {
	const limit = 100
	runes := []rune(strings.Join(strings.Fields(text), " "))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit-1]) + "…"
}
