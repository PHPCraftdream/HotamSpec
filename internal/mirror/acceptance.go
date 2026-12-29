package mirror

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

// PairEvidencePrefix marks the evidence entry of an acceptance that names the
// pair it was given for: "mirror-pair:v2:<sha256>" (see PairVersion).
const PairEvidencePrefix = "mirror-pair:v2:"

// anyPairPrefix also matches the unversioned entries of the first fingerprint.
const anyPairPrefix = "mirror-pair:"

// OldAcceptance reports an acceptance that names a pair of an older
// fingerprint.
func OldAcceptance(gs ontology.GateSignoff) bool {
	if AcceptedPair(gs) != "" {
		return false
	}
	for _, e := range gs.Evidence {
		if strings.HasPrefix(strings.TrimSpace(e), anyPairPrefix) {
			return true
		}
	}
	return false
}

// LatestAcceptance returns the last gate_signoffs entry of r at the
// acceptance stage, or nil when nobody has accepted or declined r.
func LatestAcceptance(r ontology.Requirement) *ontology.GateSignoff {
	for i := len(r.GateSignoffs) - 1; i >= 0; i-- {
		if r.GateSignoffs[i].Stage == ontology.GateStageAcceptance {
			gs := r.GateSignoffs[i]
			return &gs
		}
	}
	return nil
}

// AcceptedPair returns the pair hash an acceptance names in its evidence, or
// "" when it names none: such an acceptance cannot be checked against the
// current pair and reads as changed since.
func AcceptedPair(gs ontology.GateSignoff) string {
	for _, e := range gs.Evidence {
		if hash, ok := strings.CutPrefix(strings.TrimSpace(e), PairEvidencePrefix); ok {
			return hash
		}
	}
	return ""
}

type acceptance = rules.AcceptanceStanding

const (
	acceptanceNone    acceptance = rules.AcceptanceMissing
	acceptanceCurrent acceptance = rules.AcceptanceHeld
	acceptanceChanged acceptance = rules.AcceptanceOutdated
)

// acceptanceOf classifies r's latest acceptance against the current pair.
func acceptanceOf(r ontology.Requirement, currentHash string) acceptance {
	latest := rules.Acceptance{Now: currentHash}
	if gs := LatestAcceptance(r); gs != nil {
		latest.State, latest.Named = gs.State, AcceptedPair(*gs)
	}
	return latest.Standing()
}
