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
	ownPages    = "its mixed pages are read by engine developers, who cite requirement ids (R-atom-rule-page-reads-for-analyst)"
	carriesFlag = "copies the flag from the manifest or into a cache key"
)

// selfHostingReaders lists every function that reads the flag, or takes it as a
// parameter named selfHosting, and how many times it does. One more reading in
// a listed function is a new difference and is reviewed like a new function.
var selfHostingReaders = map[string]struct {
	reads int
	why   string
}{
	"cmd/hotam.atomOverrides":                                {1, ownRegistry},
	"cmd/hotam.checkDomainRequirementsSynced":                {1, ownRegistry},
	"cmd/hotam.syncCommand":                                  {1, ownRegistry},
	"cmd/hotam.syncDomain":                                   {1, ownRegistry},
	"cmd/hotam.syncSelf":                                     {1, ownRegistry},
	"internal/generator.RenderMediationLoopBlock":            {3, ownRegistry},
	"internal/generator.renderMediationLoopText":             {2, ownRegistry},
	"internal/generator.renderMediationLoopTextForLanguage":  {2, ownRegistry},
	"internal/invariants.checkSelfRequirementsMatchRegistry": {1, ownRegistry},
	"internal/proposal.applyToGraphFrom":                     {1, ownRegistry},

	"internal/gate.EntryInScopeOf":       {1, sourceRoot},
	"internal/gate.EntryWithinSpecScope": {2, sourceRoot},
	"internal/gate.ScanAuthoredModels":   {1, sourceRoot},
	"internal/gate.SpecRoot":             {2, sourceRoot},
	"internal/gate.SpecRootForGraph":     {1, sourceRoot},
	"internal/generator.BuildModels":     {1, sourceRoot},
	"internal/source.ResolvePath":        {1, sourceRoot},

	"internal/invariants.checkConstitutingNotInUnresolvedConflict": {1, ownRules},
	"internal/invariants.runViolations":                            {1, ownRules},
	"internal/rules.Jurisdiction.IsInForce":                        {1, ownRules},

	"internal/diagnose.ReflectFeatureBlockedDebt": {1, ownAnchors},
	"internal/generator.BuildUnenforced":          {1, ownAnchors},

	"internal/gate.analystView": {1, ownPages},

	"internal/gate.ExecutionSession.CollectAtomExecutionSnapshotForPackages": {1, carriesFlag},
	"internal/loader.loadGraph":       {2, carriesFlag},
	"internal/selfspec.discoverAtoms": {1, carriesFlag},
}

func TestSelfHostingBranchesHaveAReason(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	found := map[string]int{}
	for _, file := range collectGoFiles(t, []string{"cmd", "internal"}, false, false) {
		dir, err := filepath.Rel(root, filepath.Dir(file.path))
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.ast.Decls {
			name := "(package level)"
			if fn, ok := decl.(*ast.FuncDecl); ok {
				name = fn.Name.Name
				if fn.Recv != nil {
					name = receiverType(fn.Recv.List[0].Type) + "." + name
				}
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.SelectorExpr:
					if n.Sel.Name == "SelfHosting" {
						found[filepath.ToSlash(dir)+"."+name]++
					}
				case *ast.Ident:
					if n.Name == "selfHosting" {
						found[filepath.ToSlash(dir)+"."+name]++
					}
				}
				return true
			})
		}
	}
	for reader, reads := range found {
		switch known, listed := selfHostingReaders[reader]; {
		case !listed || strings.TrimSpace(known.why) == "":
			t.Errorf("%s reads SelfHosting %d time(s) and is not listed: give a consumer the same path, or list it here with its reason (R-self-hosting-takes-the-consumer-path)", reader, reads)
		case known.reads != reads:
			t.Errorf("%s reads SelfHosting %d time(s), the list says %d: check that every reading still has the reason %q", reader, reads, known.reads, known.why)
		}
	}
	for reader := range selfHostingReaders {
		if found[reader] == 0 {
			t.Errorf("%s no longer reads SelfHosting: remove it from the list", reader)
		}
	}
}

func receiverType(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if id, ok := expr.(*ast.Ident); ok {
		return id.Name
	}
	return "?"
}
