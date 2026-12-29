package invariants

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// switchReaders names the checks each manifest switch turns on.
var switchReaders = map[string][]string{
	"Discipline": {"checkClaimMatchesScenario", "checkModelComplete", "checkScenarioExecutesImpl",
		"checkSettledRequiresScenario", "checkSpecMDCurrent", "disciplineRatchet"},
	"ClaimAuthorityScenario":       {"checkClaimMatchesScenario", "claimAuthorityRatchet"},
	"PublicSurfaceAuthorityLinked": {"checkPublicSurfaceLinkedOrMarked", "publicSurfaceAuthorityRatchet"},
	"ScenarioAuthorityQuality":     {"checkScenarioQuality", "scenarioAuthorityRatchet"},
	"AtomShapeStrict":              {"atomShapeRatchet", "checkAtomShapeStrict"},
	"SelfExecutingAtoms": {"atomDerived", "checkAtomShapeStrict", "checkClaimMatchesScenario", "checkFactMethodAtomic",
		"checkFactMethodHasPhrase", "checkOneSubjectPerFact", "checkScenarioExecutesImpl", "checkScenarioQuality",
		"checkSpecMDCurrent", "compareSpecDocuments", "runVerifiedByTestJobs"},
	"Languages":                 {"checkLanguageBundleComplete", "checkSpecMDCurrent"},
	"Conformance":               {"checkConformanceAudit", "checkNormativeDocumentValid", "sharedCaseProof"},
	"Topics":                    {"checkRequirementTopicListed"},
	"ReviewSkipsGuarded":        nil,
	"RequirementsAuthorityCode": nil,
}

func TestSwitchIsReadOnlyByItsOwnChecks(t *testing.T) {
	got := readersOfSwitches(t)
	for name, want := range switchReaders {
		if !slices.Equal(got[name], want) {
			t.Errorf("%s is read by %v, want %v: a new class of obligation needs a switch of its own "+
				"(R-opt-in-trigger-owns-its-own-obligations); a fix within what the switch already asks is added to this list",
				name, got[name], want)
		}
	}
}

func readersOfSwitches(t *testing.T) map[string][]string {
	t.Helper()
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	readers := map[string][]string{}
	note := func(reader string, body ast.Node) {
		ast.Inspect(body, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "loader" {
				return true // a constant of the same name
			}
			name := sel.Sel.Name
			if _, tracked := switchReaders[name]; tracked && !slices.Contains(readers[name], reader) {
				readers[name] = append(readers[name], reader)
			}
			return true
		})
	}
	for _, entry := range files {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				note(d.Name.Name, d)
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					if value, ok := spec.(*ast.ValueSpec); ok {
						note(value.Names[0].Name, value)
					}
				}
			}
		}
	}
	for _, names := range readers {
		slices.Sort(names)
	}
	return readers
}

// With every other switch on, the check stays silent.
func TestCheckIsSilentUntilItsOwnSwitchIsOn(t *testing.T) {
	turnOn := map[string]func(*ontology.Graph){
		"discipline":               func(g *ontology.Graph) { g.Discipline = loader.DisciplineFull },
		"claim_authority":          func(g *ontology.Graph) { g.ClaimAuthorityScenario = true },
		"public_surface_authority": func(g *ontology.Graph) { g.PublicSurfaceAuthorityLinked = true },
		"scenario_authority":       func(g *ontology.Graph) { g.ScenarioAuthorityQuality = true },
		"atom_shape":               func(g *ontology.Graph) { g.AtomShapeStrict = true },
		"self_executing_atoms":     func(g *ontology.Graph) { g.SelfExecutingAtoms = true },
		"languages":                func(g *ontology.Graph) { g.Languages, g.DefaultLanguage = []string{"en", "ru"}, "en" },
		"conformance":              func(g *ontology.Graph) { g.Conformance = &ontology.ConformanceConfig{RuleCases: true} },
		"topics":                   func(g *ontology.Graph) { g.Topics = []ontology.Topic{{ID: "sales", Title: "Sales"}} },
		"review_skips_guarded":     func(g *ontology.Graph) { g.ReviewSkipsGuarded = true },
		"requirements_authority":   func(g *ontology.Graph) { g.RequirementsAuthorityCode = true },
	}
	for check, own := range map[string][]string{
		"check_settled_requires_scenario":       {"discipline"},
		"check_model_complete":                  {"discipline"},
		"check_claim_matches_scenario":          {"claim_authority", "self_executing_atoms"},
		"check_public_surface_linked_or_marked": {"public_surface_authority"},
		"check_scenario_quality":                {"scenario_authority"},
		"check_atom_shape_strict":               {"atom_shape"},
		"check_language_bundle_complete":        {"languages"},
		"check_conformance_audit":               {"conformance"},
		"check_requirement_topic_listed":        {"topics"},
	} {
		t.Run(check, func(t *testing.T) {
			t.Parallel()
			dir := writePublicSurfaceFixture(t, publicSurfaceModelSrc, "", "", "")
			g := publicSurfaceGraph(t, dir, []ontology.Requirement{settledReq("R-1", "sa")})
			for name, on := range turnOn {
				if !slices.Contains(own, name) {
					on(g)
				}
			}
			if got := runCheck(t, check, g); len(got) != 0 {
				t.Errorf("%s answers to a switch that is not %v: %v", check, own, got)
			}
		})
	}
}
