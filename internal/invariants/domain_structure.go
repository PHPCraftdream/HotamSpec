package invariants

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

// checkGraphLockPinsGraphJSON is the runtime (all-violations) half of
// R-no-hand-edit-graph. lock_real_domains_test.go (internal/loader) already
// pins this via a hardcoded realDomains list -- but that list names only
// THIS repo's own graphs, so a hand-edit to
// a CONSUMER domain's graph.json (e.g. an adopting repo's domains/acme or
// domains/globex) that leaves graph.lock untouched is invisible to that
// test and to `hotam all-violations` alike -- exactly @fh's F6 finding: "0
// violations -- graph clean" on a graph.json a human quietly edited by hand.
//
// This check closes that gap FOR ANY DOMAIN, not just this framework's own:
// it runs against whichever graph.json all-violations actually loaded
// (g.DomainDir, populated by loader.LoadGraph for every domain, self-hosting
// or consumer -- see enforcement.go's checkEnforcedByResolvable and
// authored_links.go for the same g.DomainDir pattern already established for
// filesystem-aware checks) and calls loader.VerifyLock on that graph's own
// graph.json/graph.lock pair. loader.WriteGraph (the only writer
// hotam apply-proposal/hotam land ever call) writes graph.lock in the SAME
// call as graph.json, so the legitimate proposal flow always leaves the pair
// in sync; only a hand-edit that bypasses that writer (editing graph.json
// directly, or restoring an old graph.json over a newer lock) can desync
// them, which is exactly the signal this check exists to surface.
func checkGraphLockPinsGraphJSON(g *ontology.Graph) []Violation {
	if g.DomainDir == "" {
		// No on-disk domain to check against (e.g. an in-memory fixture graph
		// built without ever going through loader.LoadGraph) -- honest no-op,
		// not a false positive against a path that was never loaded from disk.
		return nil
	}
	graphPath := graphPathForDomainDir(g.DomainDir)
	if _, statErr := os.Stat(graphPath); statErr != nil {
		// No graph.json actually sitting at g.DomainDir -- e.g. a synthetic
		// fixture graph built in-memory (ontology.Graph{DomainDir: someTempDir,
		// ...}) whose temp dir carries authored spec/ files for a DIFFERENT
		// check (authored_links_test.go's writeAuthoredSpecFixture) but was
		// never itself written by loader.LoadGraph/WriteGraph. A domain that
		// really went through LoadGraph always has a graph.json at this exact
		// path (LoadGraph reads it to construct the graph in the first place),
		// so this branch can never mask a real hand-edit on an actually-loaded
		// domain -- only a graph that was never backed by an on-disk pair at
		// all. Honest no-op, not a false positive.
		return nil
	}
	if _, statErr := os.Stat(loader.LockPath(graphPath)); os.IsNotExist(statErr) {
		// Judged on the file, not on g: the gate of a new domain's first write
		// sees nodes in memory that graph.json does not have yet.
		data, err := os.ReadFile(graphPath)
		if err != nil || loader.GraphHasNoNodes(data) {
			return nil
		}
		return []Violation{{
			Check:   "check_graph_lock_pins_graph_json",
			ID:      g.DomainDir,
			Message: fmt.Sprintf("graph.lock is missing for %s: %s", graphPath, loader.MissingLockAdvice(graphPath, data)),
		}}
	}
	ok, err := loader.VerifyLock(graphPath)
	if err != nil {
		return []Violation{{
			Check:   "check_graph_lock_pins_graph_json",
			ID:      g.DomainDir,
			Message: fmt.Sprintf("graph.lock could not be verified for %s: %v -- restore graph.json and graph.lock from version control", graphPath, err),
		}}
	}
	if !ok {
		return []Violation{{
			Check:   "check_graph_lock_pins_graph_json",
			ID:      g.DomainDir,
			Message: fmt.Sprintf("graph.lock sha256 does not match the current %s -- the graph was hand-edited outside `hotam apply-proposal`/`hotam land` (R-no-hand-edit-graph); restore graph.json and graph.lock from version control, then make the change through a proposal (writes are refused while they differ)", graphPath),
		}}
	}
	return nil
}

var _ = All.MustRegister("check_graph_lock_pins_graph_json", Invariant{
	Name:  "check_graph_lock_pins_graph_json",
	Canon: methodology.Domain,
	Claim: "every domain's graph.lock sha256 pin matches its own current graph.json -- for ANY domain, not just this framework's self-hosting ones.",
	Rule: "RULE: for the domain graph actually being checked (g.DomainDir), when a graph.json really sits at that path AND a " +
		"sibling graph.lock also already exists, loader.VerifyLock(graph.json) MUST report a match against the sha256 pinned " +
		"in that graph.lock. loader.WriteGraph (the sole writer hotam apply-proposal / hotam land use) always rewrites " +
		"graph.lock in the same call as graph.json, so a legitimate land leaves the pair in sync; a mismatch on an EXISTING " +
		"lock can only mean graph.json was edited by some OTHER path -- a hand-edit, a restored backup, a manual merge -- " +
		"while graph.lock was left stale (R-no-hand-edit-graph). A missing graph.lock next to a graph.json that holds any node " +
		"is a violation too: deleting the lock would open every one-way door recorded in it. Two cases are honest no-ops: (1) " +
		"no on-disk graph.json at g.DomainDir at all (g.DomainDir empty, or a synthetic fixture graph); (2) graph.json holds " +
		"no node and has no graph.lock -- a new domain before its first write.",
	Why: "R-no-hand-edit-graph's OWN runtime enforcement previously existed only as internal/loader/lock_real_domains_test.go, a " +
		"test whose realDomains list names only this repo's own graphs -- so it protects " +
		"HotamSpec's own graphs but is structurally blind to any domain outside this repo (an adopting consumer's domains/acme, " +
		"domains/globex, or any future domain). Worse, that protection was TEST-ONLY: it never ran as part of `hotam " +
		"all-violations`, the command a consumer actually runs as their gate, so a hand-edited consumer graph.json reported " +
		"\"0 violations -- graph clean\" even though the lock had gone stale (@fh F6). This check moves the SAME VerifyLock " +
		"machinery (internal/loader/lock.go, already used by WriteGraph/WriteLock and by lock_real_domains_test.go) into the " +
		"graph-generic invariant registry, keyed off g.DomainDir the way enforcement.go's checkEnforcedByResolvable and " +
		"authored_links.go already resolve filesystem paths for whichever domain is actually loaded -- so it runs for every " +
		"domain all-violations ever checks, self-hosting or consumer, closing the gap without touching lock.go's proven " +
		"hash logic or WriteGraph/WriteLock's legitimate write path. References: R-no-hand-edit-graph, " +
		"TestNoHandEditGraph_RealDomainLocksPinCurrentGraph.",
	Check: checkGraphLockPinsGraphJSON,
})

// graphPathForDomainDir mirrors cmd/hotam/common.go's graphPathForDomain
// (filepath.Join(domainDir, "graph.json")) without importing package main --
// internal/ packages cannot import cmd/, so the one-line join is duplicated
// here rather than factored into a shared helper across that boundary.
func graphPathForDomainDir(domainDir string) string {
	return filepath.Join(domainDir, "graph.json")
}

// siblingManifests loads the manifest.json of every domain directory beside
// g's own (domains/<name>/ holding a graph.json); nil marks a missing or
// unreadable one. A graph outside a domains/ directory yields nothing.
func siblingManifests(g *ontology.Graph) map[string]*loader.DomainManifest {
	domains := filepath.Dir(g.DomainDir)
	if g.DomainDir == "" || filepath.Base(domains) != "domains" {
		return nil
	}
	entries, err := os.ReadDir(domains)
	if err != nil {
		return nil
	}
	out := map[string]*loader.DomainManifest{}
	for _, entry := range entries {
		graph := filepath.Join(domains, entry.Name(), "graph.json")
		if _, err := os.Stat(graph); err != nil {
			continue
		}
		m, err := loader.LoadManifestIfPresent(loader.ManifestPath(graph))
		if err != nil {
			m = nil
		}
		out[entry.Name()] = m
	}
	return out
}

// manifestViolations reports each domain whose manifest breaks a rule; bad
// receives nil for a missing or unreadable manifest.
func manifestViolations(g *ontology.Graph, check, message string, bad func(*loader.DomainManifest) bool) []Violation {
	var out []Violation
	for name, m := range siblingManifests(g) {
		if bad(m) {
			out = append(out, Violation{Check: check, ID: name, Message: fmt.Sprintf("domains/%s/manifest.json %s (R-domain-has-manifest)", name, message)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func checkDomainManifestExistsAndImportable(g *ontology.Graph) []Violation {
	return manifestViolations(g, "check_domain_manifest_exists_and_importable", "is missing or cannot be loaded",
		func(m *loader.DomainManifest) bool { return m == nil })
}

var _ = All.MustRegister("check_domain_manifest_exists_and_importable", Invariant{
	Name:  "check_domain_manifest_exists_and_importable",
	Canon: methodology.Domain,
	Claim: "every domains/<name>/ directory of the framework repository that holds a graph.json has a manifest.json that loads.",
	Rule: "for every domains/<name>/graph.json beside the self-hosting domain, domains/<name>/manifest.json MUST exist and parse. " +
		"Runs only for the self-hosting graph; a graph loaded from outside a domains/ directory is not judged.",
	Why: "a domain without a manifest is invisible to the DOMAIN-MAP block and has no identity to reconstitute context from " +
		"(R-domain-has-manifest). A consumer project gets no new obligation: the check belongs to the framework's own repository.",
	Check: checkDomainManifestExistsAndImportable,
})

func introductionOf(m *loader.DomainManifest) rules.Introduction {
	return rules.Introduction{Purpose: m.Purpose, Goals: m.Goals, Director: m.Director}
}

func checkDomainManifestDescriptionNonempty(g *ontology.Graph) []Violation {
	return manifestViolations(g, "check_domain_manifest_description_nonempty", "declares no \"purpose\"",
		func(m *loader.DomainManifest) bool { return m != nil && !introductionOf(m).HasPurpose() })
}

var _ = All.MustRegister("check_domain_manifest_description_nonempty", Invariant{
	Name:  "check_domain_manifest_description_nonempty",
	Canon: methodology.Domain,
	Claim: "every domain manifest of the framework repository declares a non-empty purpose.",
	Rule:  "\"purpose\" in each domains/<name>/manifest.json MUST be non-blank. A missing manifest is reported by check_domain_manifest_exists_and_importable alone.",
	Why:   "purpose is the one-line description the DOMAIN-MAP block shows; without it a reader sees only a directory name (R-domain-has-manifest).",
	Check: checkDomainManifestDescriptionNonempty,
})

func checkDomainManifestGoalsNonempty(g *ontology.Graph) []Violation {
	return manifestViolations(g, "check_domain_manifest_goals_nonempty", "declares no \"goals\"",
		func(m *loader.DomainManifest) bool { return m != nil && !introductionOf(m).HasGoal() })
}

var _ = All.MustRegister("check_domain_manifest_goals_nonempty", Invariant{
	Name:  "check_domain_manifest_goals_nonempty",
	Canon: methodology.Domain,
	Claim: "every domain manifest of the framework repository declares at least one goal.",
	Rule:  "\"goals\" in each domains/<name>/manifest.json MUST hold a non-blank entry. A missing manifest is reported by check_domain_manifest_exists_and_importable alone.",
	Why:   "a domain without declared goals has no visible intent (R-domain-has-manifest).",
	Check: checkDomainManifestGoalsNonempty,
})

func checkDomainManifestDirectorNonempty(g *ontology.Graph) []Violation {
	return manifestViolations(g, "check_domain_manifest_director_nonempty", "declares no \"director\"",
		func(m *loader.DomainManifest) bool { return m != nil && !introductionOf(m).HasDirector() })
}

var _ = All.MustRegister("check_domain_manifest_director_nonempty", Invariant{
	Name:  "check_domain_manifest_director_nonempty",
	Canon: methodology.Domain,
	Claim: "every domain manifest of the framework repository names a director.",
	Rule:  "\"director\" in each domains/<name>/manifest.json MUST be non-blank. A missing manifest is reported by check_domain_manifest_exists_and_importable alone.",
	Why:   "the director is the accountable resolver role; without it nobody answers for the domain (R-domain-has-manifest).",
	Check: checkDomainManifestDirectorNonempty,
})

func checkDomainManifestValid(g *ontology.Graph) []Violation {
	var out []Violation
	out = append(out, checkDomainManifestExistsAndImportable(g)...)
	out = append(out, checkDomainManifestDescriptionNonempty(g)...)
	out = append(out, checkDomainManifestGoalsNonempty(g)...)
	out = append(out, checkDomainManifestDirectorNonempty(g)...)
	return out
}

var _ = All.MustRegister("check_domain_manifest_valid", Invariant{
	Name:  "check_domain_manifest_valid",
	Canon: methodology.Domain,
	Claim: "every domain manifest of the framework repository loads and declares purpose, goals and director (thin delegator).",
	Rule: "THIN DELEGATOR: concatenates check_domain_manifest_exists_and_importable, check_domain_manifest_description_nonempty, " +
		"check_domain_manifest_goals_nonempty and check_domain_manifest_director_nonempty.",
	Why:         "one name for the whole manifest contract (R-domain-has-manifest); each rule is registered and reported on its own.",
	Check:       checkDomainManifestValid,
	IsDelegator: true,
})

func checkDomainDirectorExists(g *ontology.Graph) []Violation {
	return nil
}

var _ = All.MustRegister("check_domain_director_exists", Invariant{
	Name:  "check_domain_director_exists",
	Canon: methodology.Domain,
	Claim: "every domains/<name>/agents/<DIRECTOR>/scope must exist (honest no-op).",
	Rule: "RULE: a domain whose declared director agent is missing is headless. " +
		"This invariant is an HONEST NO-OP.",
	Why: "the director is the entry point for all domain-level operator delegation (R-domain-declares-director). " +
		"This invariant checks the FILE SYSTEM STRUCTURE of a domain on disk (does the director agent's scope exist), " +
		"not the shape of the in-memory graph. The Go invariant contract (Check func(*ontology.Graph) []Violation) " +
		"operates on an already-loaded in-memory graph and has no access to the domain's directory path or manifest " +
		"module on disk. Filesystem-coherence checks belong to a separate domain-scaffolding layer (future work outside " +
		"internal/invariants), the same boundary as check_doc_reader_resolves_to_stakeholder and " +
		"check_entities_md_lists_all_types. References: R-domain-declares-director.",
	Check: checkDomainDirectorExists,
	Stub:  true,
})

func checkAgentHasAgentsSubdir(g *ontology.Graph) []Violation {
	return nil
}

var _ = All.MustRegister("check_agent_has_agents_subdir", Invariant{
	Name:  "check_agent_has_agents_subdir",
	Canon: methodology.Agent,
	Claim: "every agent directory must contain an 'agents/' subdirectory (honest no-op).",
	Rule: "RULE: every agent is itself a potential director that can spawn sub-agents; the agents/ " +
		"subdir is the recursion slot (R-agent-is-recursive-director). " +
		"This invariant is an HONEST NO-OP.",
	Why: "without the agents/ subdir the recursive delegation pattern collapses -- create_agent always scaffolds it; " +
		"its absence indicates manual corruption. This invariant checks the FILE SYSTEM STRUCTURE of agent directories " +
		"on disk, not the shape of the in-memory graph. The Go invariant contract (Check func(*ontology.Graph) []Violation) " +
		"operates on an already-loaded in-memory graph and has no access to the agents directory path on disk. " +
		"Filesystem-coherence checks belong to a separate agent-scaffolding layer (future work outside " +
		"internal/invariants), the same boundary as check_doc_reader_resolves_to_stakeholder and " +
		"check_entities_md_lists_all_types. References: R-agent-is-recursive-director.",
	Check: checkAgentHasAgentsSubdir,
	Stub:  true,
})

func checkAgentHasDocsSubdir(g *ontology.Graph) []Violation {
	return nil
}

var _ = All.MustRegister("check_agent_has_docs_subdir", Invariant{
	Name:  "check_agent_has_docs_subdir",
	Canon: methodology.Agent,
	Claim: "every agent directory must contain a 'docs/' subdirectory (honest no-op).",
	Rule: "RULE: every agent carries its own docs/ for generated CLAUDE.md and thinking fragments " +
		"scoped to its domain (R-agent-has-docs-dir). " +
		"This invariant is an HONEST NO-OP.",
	Why: "without docs/ the agent cannot receive generated shared-docs links; create_agent always scaffolds it; its " +
		"absence indicates manual corruption. This invariant checks the FILE SYSTEM STRUCTURE of agent directories on " +
		"disk, not the shape of the in-memory graph. The Go invariant contract (Check func(*ontology.Graph) []Violation) " +
		"operates on an already-loaded in-memory graph and has no access to the agents directory path on disk. " +
		"Filesystem-coherence checks belong to a separate agent-scaffolding layer (future work outside " +
		"internal/invariants), the same boundary as check_doc_reader_resolves_to_stakeholder and " +
		"check_entities_md_lists_all_types. References: R-agent-has-docs-dir.",
	Check: checkAgentHasDocsSubdir,
	Stub:  true,
})

func checkAgentHasToolsSubdir(g *ontology.Graph) []Violation {
	return nil
}

var _ = All.MustRegister("check_agent_has_tools_subdir", Invariant{
	Name:  "check_agent_has_tools_subdir",
	Canon: methodology.Agent,
	Claim: "every agent directory must contain a 'tools/' subdirectory (honest no-op).",
	Rule: "RULE: every agent carries its own tools/ subdir for its private tools " +
		"(R-agent-has-own-tools-dir), separate from the shared spec/tools/ (R-shared-tools-in-spec-tools). " +
		"This invariant is an HONEST NO-OP.",
	Why: "without tools/ the private and shared tool boundary is invisible; create_agent always scaffolds it; its " +
		"absence indicates manual corruption. This invariant checks the FILE SYSTEM STRUCTURE of agent directories on " +
		"disk, not the shape of the in-memory graph. The Go invariant contract (Check func(*ontology.Graph) []Violation) " +
		"operates on an already-loaded in-memory graph and has no access to the agents directory path on disk. " +
		"Filesystem-coherence checks belong to a separate agent-scaffolding layer (future work outside " +
		"internal/invariants), the same boundary as check_doc_reader_resolves_to_stakeholder and " +
		"check_entities_md_lists_all_types. References: R-agent-has-own-tools-dir, R-shared-tools-in-spec-tools.",
	Check: checkAgentHasToolsSubdir,
	Stub:  true,
})
