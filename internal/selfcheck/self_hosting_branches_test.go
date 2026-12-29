package selfcheck

import (
	"go/ast"
	"path/filepath"
	"strings"
	"testing"
)

// Why the engine's own domain may be treated differently from a consumer's.
const (
	sourceRoot  = "its code is the engine's root module, a consumer's is spec/"
	ownRegistry = "its registry is compiled in and written by sync-self; a consumer's is read from spec/ and written by sync-domain"
	ownRules    = "rules about the engine itself; no consumer has what they check"
	ownAnchors  = "the text names engine requirements and paths that mean nothing to a consumer"
	ownPages    = "its pages and index are read by engine developers, who cite requirement ids (R-atom-rule-page-reads-for-analyst)"
	carriesFlag = "copies the flag from the manifest or into a cache key"
)

// selfHostingReaders lists every function that reads the flag. A new reader
// needs one of the reasons above, or it is a privilege no consumer has.
var selfHostingReaders = map[string]string{
	"cmd/hotam.atomOverrides":                                ownRegistry,
	"cmd/hotam.checkDomainRequirementsSynced":                ownRegistry,
	"cmd/hotam.syncCommand":                                  ownRegistry,
	"cmd/hotam.syncDomain":                                   ownRegistry,
	"cmd/hotam.syncSelf":                                     ownRegistry,
	"internal/invariants.checkSelfRequirementsMatchRegistry": ownRegistry,
	"internal/proposal.applyToGraphFrom":                     ownRegistry,
	"internal/generator.RenderMediationLoopBlock":            ownRegistry,

	"internal/gate.ScanAuthoredModels":                       sourceRoot,
	"internal/gate.SpecRootForGraph":                         sourceRoot,
	"internal/generator.BuildModels":                         sourceRoot,
	"internal/invariants.InvocationScenarioClaim":            sourceRoot,
	"internal/invariants.checkClaimMatchesScenario":          sourceRoot,
	"internal/invariants.checkEntityTypeModelSymbolResolves": sourceRoot,
	"internal/invariants.checkImplementedBySymbolResolvable": sourceRoot,
	"internal/invariants.checkScenarioExecutesImpl":          sourceRoot,
	"internal/invariants.checkScenarioQuality":               sourceRoot,
	"internal/invariants.checkSettledRequiresScenario":       sourceRoot,
	"internal/invariants.checkVerifiedByTestHasTeeth":        sourceRoot,
	"internal/invariants.checkVerifiedByTestNoSkip":          sourceRoot,
	"internal/invariants.checkVerifiedByTestResolvable":      sourceRoot,
	"internal/invariants.collectCitedSymbols":                sourceRoot,
	"internal/invariants.collectVerifiedByTestJobs":          sourceRoot,
	"internal/query.ShowRequirement":                         sourceRoot,
	"internal/query.buildEvidence":                           sourceRoot,
	"internal/query.buildScenarioEvidence":                   sourceRoot,
	"internal/source.ResolvePath":                            sourceRoot,

	"internal/invariants.checkConstitutingNotInUnresolvedConflict": ownRules,
	"internal/invariants.runViolations":                            ownRules,
	"internal/rules.IsInForce":                                     ownRules,

	"internal/diagnose.ReflectFeatureBlockedDebt": ownAnchors,
	"internal/generator.BuildUnenforced":          ownAnchors,

	"internal/gate.analystView":           ownPages,
	"internal/gate.renderSpecDocuments":   ownPages,
	"internal/ontology.PublishesEvidence": ownPages,

	"internal/gate.CollectAtomExecutionSnapshotForPackages": carriesFlag,
	"internal/loader.loadGraph":                             carriesFlag,
	"internal/selfspec.discoverAtoms":                       carriesFlag,
}

func TestSelfHostingBranchesHaveAReason(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	found := map[string]bool{}
	for _, file := range collectGoFiles(t, []string{"cmd", "internal"}, false, false) {
		dir, err := filepath.Rel(root, filepath.Dir(file.path))
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.ast.Decls {
			name := "(package level)"
			if fn, ok := decl.(*ast.FuncDecl); ok {
				name = fn.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "SelfHosting" {
					found[filepath.ToSlash(dir)+"."+name] = true
				}
				return true
			})
		}
	}
	for reader := range found {
		if strings.TrimSpace(selfHostingReaders[reader]) == "" {
			t.Errorf("%s treats the engine's own domain differently: give a consumer the same path, or list it here with its reason (R-self-hosting-takes-the-consumer-path)", reader)
		}
	}
	for reader := range selfHostingReaders {
		if !found[reader] {
			t.Errorf("%s no longer reads SelfHosting: remove it from the list", reader)
		}
	}
}
