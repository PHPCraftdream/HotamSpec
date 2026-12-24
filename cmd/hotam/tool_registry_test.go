package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

// dispatchedCommands reads the command names of runCLI's switch.
func dispatchedCommands(t *testing.T) map[string]bool {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		sw, ok := n.(*ast.SwitchStmt)
		if !ok {
			return true
		}
		if tag, ok := sw.Tag.(*ast.Ident); !ok || tag.Name != "cmd" {
			return true
		}
		for _, stmt := range sw.Body.List {
			for _, expr := range stmt.(*ast.CaseClause).List {
				lit, ok := expr.(*ast.BasicLit)
				if !ok {
					continue
				}
				name, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				// flag spellings and help are not tools
				if strings.HasPrefix(name, "-") || name == "help" {
					continue
				}
				names[strings.ReplaceAll(name, "-", "_")] = true
			}
		}
		return false
	})
	if len(names) == 0 {
		t.Fatal("no commands found in main.go's dispatch switch")
	}
	return names
}

func TestToolRegistryMatchesCommandTable(t *testing.T) {
	t.Parallel()
	dispatched := dispatchedCommands(t)
	implemented := map[string]bool{}
	for _, tool := range methodology.Tools.All() {
		if tool.Status != methodology.Implemented {
			continue
		}
		implemented[tool.Command] = true
		if tool.Run == nil {
			t.Errorf("tool %q is Implemented but has no Run wired", tool.Command)
		}
	}
	for name := range dispatched {
		if !implemented[name] {
			t.Errorf("command %q is dispatched by main.go but is not an Implemented tool in the registry", name)
		}
	}
	for name := range implemented {
		if !dispatched[name] {
			t.Errorf("tool %q is Implemented but main.go does not dispatch it", name)
		}
	}
}
