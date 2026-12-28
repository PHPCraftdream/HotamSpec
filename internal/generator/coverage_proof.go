package generator

import (
	"strconv"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The ways an accepted requirement is proven, or why it is not. Each
// requirement has exactly one, the most telling first.
const (
	provenByAtom     = "a self-executing atom: the text comes from the method, the test runs it on examples"
	provenByScenario = "a test that records a scenario or examples"
	provenByTest     = "a linked test that records nothing"
	provenByCheck    = "an engine check (`check_*`)"
	provenByEngine   = "a named engine test (`Test*`)"
	unprovenWaiting  = "nothing yet: it waits for a feature named in `blocked_on`"
	unprovenOpen     = "nothing yet: a check could be written now"
	unprovenConduct  = "nothing: only a person can judge it"
)

var proofWays = []string{provenByAtom, provenByScenario, provenByTest, provenByCheck, provenByEngine,
	unprovenWaiting, unprovenOpen, unprovenConduct}

func proofWay(g *ontology.Graph, specRoot string, r ontology.Requirement) string {
	if r.Enforcement != ontology.EnforcementENFORCED {
		switch {
		case r.Enforceability == ontology.EnforceabilityINHERENTLY_PROSE:
			return unprovenConduct
		case invariants.IsAcceptedButBlocked(r):
			return unprovenWaiting
		}
		return unprovenOpen
	}
	if r.AtomDiscovered {
		return provenByAtom
	}
	if authoredLinksAllResolve(g, specRoot, r) {
		if recordsScenario(g, specRoot, r) {
			return provenByScenario
		}
		return provenByTest
	}
	for _, name := range r.EnforcedBy {
		if strings.HasPrefix(name, "check_") {
			return provenByCheck
		}
	}
	if len(r.EnforcedBy) > 0 {
		return provenByEngine
	}
	return unprovenOpen // a link that no longer resolves
}

func recordsScenario(g *ontology.Graph, specRoot string, r ontology.Requirement) bool {
	for _, l := range resolveTraceabilityLinks(g, specRoot, r.VerifiedBy, false) {
		if l.hasScenario {
			return true
		}
	}
	return false
}

// renderProofWays is the COVERAGE.md section that sorts every accepted
// requirement by how it is proven; the counts add up to the accepted ones.
func renderProofWays(g *ontology.Graph, specRoot string, settled []ontology.Requirement) []string {
	counts := map[string]int{}
	linked, checked, derived := 0, 0, 0
	for _, r := range settled {
		counts[proofWay(g, specRoot, r)]++
		if len(r.ImplementedBy) > 0 {
			linked++
		}
		if r.Enforcement == ontology.EnforcementENFORCED {
			checked++
		}
		if r.AtomDiscovered {
			derived++
		}
	}
	lines := []string{serviceText(g, "## How each accepted requirement is proven"), "",
		serviceText(g, "| proven by | requirements |"), "|---|---:|"}
	for _, way := range proofWays {
		if counts[way] > 0 {
			lines = append(lines, "| "+serviceText(g, way)+" | "+strconv.Itoa(counts[way])+" |")
		}
	}
	return append(lines, "",
		serviceText(g, "**Linked to code: %d. Checked: %d. Text taken from the code: %d.** Who read a rule against its code is shown by `hotam mirror todo`.", linked, checked, derived), "")
}
