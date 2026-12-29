package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The terminal and the crystal init-project writes must name the same steps.
func TestInitProjectNextStepsAgreeWithCrystal(t *testing.T) {
	if testing.Short() {
		t.Skip("scaffolds a project and renders its docs; skipped in -short")
	}
	dir := filepath.Join(t.TempDir(), "proj")
	var runErr error
	out := captureStdout(t, func() { runErr = cmdInitProject([]string{dir}) })
	if runErr != nil {
		t.Fatal(runErr)
	}
	crystal, err := os.ReadFile(filepath.Join(dir, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, how, ok := strings.Cut(string(crystal), "## How to change")
	if !ok {
		t.Fatalf("crystal has no How to change section:\n%s", crystal)
	}
	for _, step := range []string{"spec/requirements.go` for REJECTED", "hotamspec.Fact", "--confirm-hash", "--spec", "all-violations"} {
		if !strings.Contains(how, step) {
			t.Fatalf("crystal How to change lost %q:\n%s", step, how)
		}
	}
	for _, step := range []string{"only REJECTED", "hotamspec.Fact", "--confirm-hash", "gen-spec --domain domains/main --spec", "all-violations"} {
		if !strings.Contains(out, step) {
			t.Errorf("init-project output does not mention %q, which the crystal it wrote requires:\n%s", step, out)
		}
	}
	guide, err := os.ReadFile(filepath.Join(dir, "domains", "main", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []string{"hotamspec.Fact", "spec/requirements.go` keeps only REJECTED", "--confirm-hash", "all-violations"} {
		if !strings.Contains(string(guide), step) {
			t.Errorf("the domain README does not mention %q, which the crystal beside it requires:\n%s", step, guide)
		}
	}
	if strings.Contains(out, "scenario test and the literal") {
		t.Errorf("init-project tells to author requirement literals, the crystal forbids it:\n%s", out)
	}
}

// CONTRIBUTING's requirement example must be one the engine accepts: the
// self-hosting domain takes Go literals only.
func TestContributingRequirementExampleIsAcceptable(t *testing.T) {
	t.Parallel()
	root := repoRootForTest(t)
	raw, err := os.ReadFile(filepath.Join(root, "CONTRIBUTING.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if regexp.MustCompile(`"kind":\s*"(Requirement|Rejection)"`).MatchString(doc) {
		t.Fatal("CONTRIBUTING shows a Requirement/Rejection JSON, which hotam-spec-self always refuses")
	}
	m := regexp.MustCompile("(?s)<!-- contributing:selfspec-requirement -->\n```go\n(.*?)\n```").FindStringSubmatch(doc)
	if m == nil {
		t.Fatal("CONTRIBUTING has no marked selfspec requirement example")
	}
	file, err := parser.ParseFile(token.NewFileSet(), "example.go", "package selfspec\n"+m[1], 0)
	if err != nil {
		t.Fatalf("example does not parse: %v", err)
	}
	fields, claims := map[string]string{}, map[string]string{}
	name := ""
	ast.Inspect(file, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.CallExpr:
			name, _ = strconv.Unquote(v.Args[0].(*ast.BasicLit).Value)
		case *ast.KeyValueExpr:
			key := v.Key.(*ast.Ident).Name
			if _, ok := reflect.TypeOf(ontology.Requirement{}).FieldByName(key); !ok {
				t.Errorf("ontology.Requirement has no field %s", key)
			}
			if key == "ClaimTexts" {
				for _, text := range v.Value.(*ast.CompositeLit).Elts {
					kv := text.(*ast.KeyValueExpr)
					language, _ := strconv.Unquote(kv.Key.(*ast.BasicLit).Value)
					claims[language] = kv.Value.(*ast.BasicLit).Value
				}
				return false
			}
			fields[key], _ = strconv.Unquote(v.Value.(*ast.BasicLit).Value)
		}
		return true
	})
	if fields["ID"] != name || claims["en"] == "" || claims["ru"] == "" || fields["Status"] == "" {
		t.Errorf("example %q is incomplete: %v", name, fields)
	}
	g, err := loader.LoadGraph(filepath.Join(root, "domains", "hotam-spec-self", "graph.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range g.Stakeholders {
		if s.ID == fields["Owner"] {
			return
		}
	}
	t.Errorf("example owner %q is not a stakeholder of hotam-spec-self", fields["Owner"])
}
