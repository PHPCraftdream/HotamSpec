package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// checkDomainRequirementsSyncedUnwired is the pre-wiring placeholder. The real
// check is wired by cmd/hotam (requirements_synced_wiring.go), which owns the
// `go run ./registrydump` bridge into the domain's spec/ module.
func checkDomainRequirementsSyncedUnwired(*ontology.Graph, []Violation) []Violation { return nil }

var _ = All.MustRegister("check_domain_requirements_match_registry", Invariant{
	Name:  "check_domain_requirements_match_registry",
	Canon: methodology.Invariants,
	Claim: "for a consumer domain with requirements_authority \"code\", every requirement its spec/ code declares is projected onto graph.json.",
	Rule: "an honest no-op unless the manifest declares requirements_authority \"code\", the domain is not self-hosting and it has a spec/ directory. " +
		"Otherwise the domain's registry (registrydump, plus its executed atoms) MUST give `hotam sync-domain` no ADDED or CHANGED requirement; " +
		"a registry that cannot be read (spec/ does not compile, registrydump is missing, an atom test fails) is a violation too.",
	Why: "requirements authored in code but never synced are absent from graph.json, so every graph check passes over them and `all-violations` " +
		"called the graph clean. The comparison is the one `hotam sync-domain` itself makes, so its dry run shows the same difference.",
	ComparesOnDiskProjection: true,
	PostProcessCheck:         checkDomainRequirementsSyncedUnwired,
})
