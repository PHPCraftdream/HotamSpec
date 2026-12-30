package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

func TestToolRegistryMatchesCommandTable(t *testing.T) {
	t.Parallel()
	dispatched := map[string]bool{}
	for _, c := range commands {
		name := strings.ReplaceAll(c.name, "-", "_")
		if dispatched[name] {
			t.Errorf("command %q is listed twice", c.name)
		}
		dispatched[name] = true
		if !strings.HasPrefix(c.help, "        ") || !strings.HasSuffix(c.help, "\n") {
			t.Errorf("command %q: help must be an indented `hotam -h` description", c.name)
		}
		if usage := c.usage(); usage != c.name && !strings.HasPrefix(usage, c.name+" ") {
			t.Errorf("command %q: registry Usage %q must start with the command", c.name, usage)
		}
	}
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
			t.Errorf("command %q is in main.go's command table but is not an Implemented tool in the registry", name)
		}
	}
	for name := range implemented {
		if !dispatched[name] {
			t.Errorf("tool %q is Implemented but main.go's command table does not list it", name)
		}
	}
}

// declaredFlags maps each newFlagSet name to the flags declared in the same
// function. Commands may share one that takes the name as its first argument.
func declaredFlags(t *testing.T) map[string][]string {
	t.Helper()
	pkgs, err := parser.ParseDir(token.NewFileSet(), ".", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	shared := map[string][]string{} // function -> its flags
	named := map[string][]string{}  // function -> the first arguments it is called with
	for path, file := range pkgs["main"].Files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			var set string
			var takesName bool
			var flags []string
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || len(call.Args) == 0 {
					return true
				}
				callee, _ := call.Fun.(*ast.Ident)
				first, ok := call.Args[0].(*ast.BasicLit)
				if !ok || first.Kind != token.STRING {
					takesName = takesName || callee != nil && callee.Name == "newFlagSet"
					return true
				}
				name, _ := strconv.Unquote(first.Value)
				switch f := call.Fun.(type) {
				case *ast.Ident:
					if f.Name == "newFlagSet" {
						set = name
					} else {
						named[f.Name] = append(named[f.Name], name)
					}
				case *ast.SelectorExpr:
					if x, ok := f.X.(*ast.Ident); ok && x.Name == "fs" {
						switch f.Sel.Name {
						case "String", "Bool", "Int":
							flags = append(flags, name)
						}
					}
				}
				return true
			})
			if set != "" {
				out[set] = flags
			}
			if takesName {
				shared[fn.Name.Name] = flags
			}
		}
	}
	for fn, flags := range shared {
		for _, set := range named[fn] {
			out[set] = flags
		}
	}
	return out
}

func TestHelpNamesEveryFlag(t *testing.T) {
	t.Parallel()
	subHelp := map[string]string{"mirror": mirrorUsage, "req": reqUsage, "findings": findingsUsage}
	sets := declaredFlags(t)
	for _, c := range commands {
		if _, ok := sets[c.name]; ok {
			continue
		}
		if c.name != "propose" && subHelp[c.name] == "" {
			t.Errorf("command %q: no flag set found, this test no longer sees its flags", c.name)
		}
	}
	for set, flags := range sets {
		name, sub, _ := strings.Cut(set, " ")
		if name == "propose" {
			continue // `hotam propose <kind> -h` prints its flag set
		}
		var text string
		if sub == "" {
			for _, c := range commands {
				if c.name == name {
					text = c.usage()
				}
			}
		} else {
			// The block of this subcommand: up to the next one.
			_, text, _ = strings.Cut(subHelp[name], "hotam "+set+" ")
			text, _, _ = strings.Cut(text, "\n  hotam ")
		}
		for _, flag := range flags {
			if !regexp.MustCompile(`--` + regexp.QuoteMeta(flag) + `\b`).MatchString(text) {
				t.Errorf("help of `hotam %s` does not name --%s", set, flag)
			}
		}
	}
}
