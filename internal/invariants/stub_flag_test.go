package invariants

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func returnsOnlyNil(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	id, ok := ret.Results[0].(*ast.Ident)
	return ok && id.Name == "nil"
}

func TestEmptyCheckBodiesCarryStubFlag(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	bodies := map[string]*ast.BlockStmt{}
	var literals []*ast.CompositeLit
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.FuncDecl:
				if node.Recv == nil {
					bodies[node.Name.Name] = node.Body
				}
			case *ast.CompositeLit:
				if id, ok := node.Type.(*ast.Ident); ok && id.Name == "Invariant" {
					literals = append(literals, node)
				}
			}
			return true
		})
	}

	seen := 0
	for _, lit := range literals {
		var name string
		var body *ast.BlockStmt
		stub := false
		for _, el := range lit.Elts {
			kv, ok := el.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := kv.Key.(*ast.Ident)
			if !ok {
				continue
			}
			switch key.Name {
			case "Name":
				if v, ok := kv.Value.(*ast.BasicLit); ok {
					name, _ = strconv.Unquote(v.Value)
				}
			case "Check":
				switch v := kv.Value.(type) {
				case *ast.Ident:
					body = bodies[v.Name]
				case *ast.FuncLit:
					body = v.Body
				}
			case "Stub":
				v, ok := kv.Value.(*ast.Ident)
				stub = ok && v.Name == "true"
			}
		}
		if name == "" {
			continue
		}
		seen++
		if returnsOnlyNil(body) && !stub {
			t.Errorf("%s: Check is a bare `return nil` but the registration lacks Stub: true", name)
		}
	}
	if want := len(All.All()); seen != want {
		t.Fatalf("parsed %d registrations, registry holds %d", seen, want)
	}
}

func TestStubCheckIsNotEnforcedEvidence(t *testing.T) {
	t.Parallel()
	const check = "check_enforced_requires_enforcer_or_authored_link"
	stubOnly := &ontology.Graph{Requirements: []ontology.Requirement{reqEnforced("R-1", "sa", "check_domain_director_exists")}}
	if vs := runCheck(t, check, stubOnly); len(vs) != 1 {
		t.Fatalf("a stub alone must not prove ENFORCED, got %v", vs)
	}
	mixed := &ontology.Graph{Requirements: []ontology.Requirement{reqEnforced("R-1", "sa", "check_domain_director_exists", "check_project_parent_declared")}}
	if vs := runCheck(t, check, mixed); len(vs) != 0 {
		t.Fatalf("a real enforcer beside a stub is enough, got %v", vs)
	}
}

func TestStubCheckIsNotAnOrphan(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{reqEnforced("R-1", "sa", "check_typed_anchors")}}
	for _, v := range runCheck(t, "check_bijection_r_to_enforcer", g) {
		if inv, ok := All.Get(v.ID); ok && inv.Stub {
			t.Errorf("stub reported as orphan enforcer: %v", v)
		}
	}
}
