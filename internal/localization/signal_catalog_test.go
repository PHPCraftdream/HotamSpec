package localization

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

var formatVerb = regexp.MustCompile(`%[a-z]`)

// Signals reach translated documents, so every message template of
// internal/diagnose has a translation with the same arguments.
func TestSignalMessagesAreTranslated(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "diagnose", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "saying" {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				t.Errorf("%s: a message template must be a literal", path)
				return true
			}
			template, _ := strconv.Unquote(lit.Value)
			found++
			for _, language := range []string{"ru", "zh"} {
				translated, err := Lookup(language, template)
				if err != nil {
					t.Errorf("%v", err)
				} else if !slices.Equal(formatVerb.FindAllString(translated, -1), formatVerb.FindAllString(template, -1)) {
					t.Errorf("%s: %q takes other arguments than %q", language, translated, template)
				}
			}
			return true
		})
	}
	if found == 0 {
		t.Fatal("no signal templates found, this test no longer sees them")
	}
}
