// requirement_state.go implements task #370 (RAC3-B, Phase B of the "is a
// Requirement's Claim real?" wave that #369/RAC3-A started): a COMPUTED
// ontology.RequirementProofLifecycle state for a Requirement, derived from
// the same real-`go test`-execution machinery claim_derive.go and
// internal/invariants/claim_scenario_current.go already established --
// rather than every doc generator (TRACEABILITY.md/COVERAGE.md/UNENFORCED.md/
// REQUIREMENTS.md/AGENT-CONTEXT.md) inventing its own "is this requirement
// real/proven/current" predicate over raw Status/Enforcement/carrier-presence
// fields. This is the SAME class of unification #358/#361 already performed
// for "does this generated doc have real content" (the *MDHasContent
// pattern) -- one predicate, many callers, instead of N independent
// reinventions that can silently drift from each other.
//
// RequirementState is deliberately NOT a method on ontology.Requirement
// itself: computing it requires actually running the requirement's
// verified_by test(s) (gate.RunVerifiedByTestRecording), and internal/gate
// already imports internal/ontology -- ontology importing gate back would be
// an import cycle. This mirrors claim_derive.go's own placement choice
// exactly (DeriveClaimsFromScenarios / RequirementInClaimDerivationScope live
// here, in internal/selfspec, for the identical reason), and the resulting
// call shape -- a package-level function taking a Requirement plus its
// graph/spec-root context, returning one of a canonical ontology.Lifecycle's
// state names -- mirrors how ontology.ConflictLifecycle/RequirementStatusLifecycle
// are consumed at their OWN call sites (internal/loader/loader.go,
// internal/invariants/lifecycle_checks.go): a Lifecycle is a value-type
// description of the state space, matched against by callers via
// Lifecycle.Matches(), never a method the node type itself exposes.
package selfspec

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// RequirementState computes r's current ontology.RequirementProofLifecycle
// state -- one of NO_CARRIER / UNVERIFIED / FAILING / STALE / PROVEN (see
// that Lifecycle's own doc comment in internal/ontology/lifecycle.go for the
// full definition of each state) -- by actually re-running every verified_by
// entry, exactly the way DeriveClaimsFromScenarios and
// check_claim_matches_scenario's freshDerivedClaim already do.
//
// specRoot/selfHosting carry the same resolution context those two callers
// already require (gate.SpecRootForGraph(g) for an ordinary domain, the
// engine repository root for a self-hosting one).
//
// sources gives the methods the atoms' text is read from; nil in a domain
// without self-executing atoms. reason says what stands between r and PROVEN.
//
// COST: one real `go test` subprocess execution per verified_by entry; the
// verdict and the text come from that one run. Callers that need this for MANY
// requirements at once (a doc generator rendering a whole roster) pay this
// cost per requirement, the same per-entry price COVERAGE.md's own
// computeScenarioRatchet and SPEC.md's `--spec` rendering already accept --
// this function does not memoize beyond what gate's own compile/run cache
// already provides.
//
// NOTE: unlike RequirementInClaimDerivationScope, this function does NOT
// gate on Enforceability -- an INHERENTLY_PROSE requirement with a
// verified_by entry still has a real, checkable proof state (it simply also
// happens to be exempt from the Claim-derivation and
// check_settled_requires_scenario carrier demands elsewhere); State() answers
// "is the evidence that exists actually current and passing", a strictly
// narrower question than "is this requirement in Claim-derivation scope".
func RequirementState(r ontology.Requirement, specRoot string, sources AtomSources) (state, reason string) {
	if len(r.VerifiedBy) == 0 {
		return "NO_CARRIER", ""
	}
	session := gate.NewExecutionSession()
	defer func() { _ = session.Close() }()
	if err := session.WithSteadyInputs(func(in *gate.ExecutionSession) {
		state, reason = proofState(in, r, specRoot, sources)
	}); err != nil {
		return "UNVERIFIED", err.Error()
	}
	return state, reason
}

// AtomSources reads the atoms' methods in the session of the runs.
type AtomSources func(*gate.ExecutionSession) (*gate.AtomSourceIndex, error)

func proofState(session *gate.ExecutionSession, r ontology.Requirement, specRoot string, sources AtomSources) (state, reason string) {
	results := map[string]gate.RecordingResult{}
	recorded := func(file, test string) gate.RecordingResult { return results[file+":"+test] }

	failing, unverified := "", ""
	for _, entry := range r.VerifiedBy {
		file, testName, ok := gate.ParseFileColonSymbol(strings.TrimSpace(entry))
		if !ok {
			unverified = entry + " is not a file:test link"
			continue
		}
		key := file + ":" + testName
		// Go finds a test by its package: the file has to be asked separately.
		if declared, err := gate.ResolveSpecTest(specRoot, file, testName); err != nil || !declared.Found {
			unverified = key + " is not there"
			continue
		}
		if here, err := gate.BuildsHere(filepath.Join(specRoot, filepath.FromSlash(file))); err != nil || !here {
			unverified = key + " is not built here: another system or a build tag"
			continue
		}
		result, known := results[key]
		if !known {
			result = session.RunLinkedTest(specRoot, file, testName, nil)
			results[key] = result
		}
		switch {
		case result.CompileFailed:
			failing = key + " does not compile"
		case result.Err != nil:
			unverified = fmt.Sprintf("%s: %v", key, result.Err)
		case result.Skipped || result.Verdict(testName) == "skip":
			unverified = key + " was skipped"
		case !result.Passed:
			failing = key + " does not pass"
		}
	}
	// PROVEN and STALE need every entry's own pass.
	if failing != "" {
		return "FAILING", failing
	}
	if unverified != "" {
		return "UNVERIFIED", unverified
	}

	var fresh string
	if sources == nil {
		fresh, _ = ScenarioClaim(recorded, r)
	} else {
		atoms, err := sources(session)
		if err != nil {
			return "UNVERIFIED", fmt.Sprintf("the text of the atoms could not be read: %v", err)
		}
		claim, missing, err := AtomClaim(atoms, r, func(file, test string) []gate.AtomArtifact {
			return passedAtoms(recorded(file, test))
		})
		if err != nil {
			return "UNVERIFIED", fmt.Sprintf("the text of the atom could not be derived: %v", err)
		}
		if missing != "" && r.AtomDiscovered {
			return "UNVERIFIED", missing + " passes and records no example of this atom"
		}
		fresh = claim
	}
	// A passing test that narrates nothing leaves no text to drift from.
	if fresh != "" && fresh != r.Claim {
		return "STALE", fmt.Sprintf("the tests now say %q", fresh)
	}
	return "PROVEN", ""
}

// AtomClaim is the text of the atom r stands for, derived from what its linked
// tests recorded. The card and check_claim_matches_scenario both read it, so they
// cannot disagree. missing is a linked test that recorded no example of the atom.
// Other atoms and scenarios of the same test are not r's text.
func AtomClaim(index *gate.AtomSourceIndex, r ontology.Requirement, recorded func(file, test string) []gate.AtomArtifact) (claim, missing string, err error) {
	for _, entry := range r.VerifiedBy {
		file, test, ok := gate.ParseFileColonSymbol(strings.TrimSpace(entry))
		matched := false
		if ok {
			for _, artifact := range recorded(file, test) {
				if !index.Records(artifact, r) {
					continue
				}
				text, err := index.DeriveClaim(artifact)
				if err != nil {
					return "", "", err
				}
				if claim != "" && text != claim {
					return "", "", fmt.Errorf("atom %s has conflicting executed claims %q and %q across its verified_by carriers", r.ID, claim, text)
				}
				claim, matched = text, true
			}
		}
		if !matched && missing == "" {
			missing = entry
		}
	}
	return claim, missing, nil
}

func passedAtoms(result gate.RecordingResult) []gate.AtomArtifact {
	var atoms []gate.AtomArtifact
	for _, recorded := range result.Artifacts {
		atom, err := gate.DecodeAtomArtifact(recorded.RawJSON)
		if err == nil && atom.Verdict == "pass" && atom.Mode != "" {
			atoms = append(atoms, atom)
		}
	}
	return atoms
}
