package invariants

import (
	"fmt"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// checkMirrorMarkShape judges only the SHAPE of recorded mirror marks:
// whether a rationale means what the code does is a reader's judgment,
// never the engine's (R-structural-floor-vs-mirror-audit).
func checkMirrorMarkShape(g *ontology.Graph) []Violation {
	if g == nil || g.DomainDir == "" {
		return nil
	}
	marks, err := mirror.Load(g.DomainDir)
	if err != nil {
		return []Violation{{Check: "check_mirror_mark_shape", ID: g.DomainDir, Message: err.Error()}}
	}
	known := make(map[string]struct{}, len(g.Requirements))
	for _, r := range g.Requirements {
		known[r.ID] = struct{}{}
	}
	var out []Violation
	for _, p := range mirror.Validate(marks) {
		out = append(out, Violation{Check: "check_mirror_mark_shape", ID: p.RequirementID, Message: p.Message})
	}
	for _, m := range marks {
		if _, ok := known[m.RequirementID]; !ok && m.RequirementID != "" {
			out = append(out, Violation{Check: "check_mirror_mark_shape", ID: m.RequirementID,
				Message: fmt.Sprintf("mirror mark names requirement %q that does not exist in this domain", m.RequirementID)})
		}
	}
	return out
}

var _ = All.MustRegister("check_mirror_mark_shape", Invariant{
	Name:  "check_mirror_mark_shape",
	Canon: methodology.Domain,
	Claim: "every recorded mirror mark names a human or an LLM as its reviewer, a verdict from the fixed set, a non-empty rationale and a well-formed pair hash, and refers to an existing requirement",
	Rule:  "IF docs/reviews/mirror-marks.json exists, every mark MUST have reviewer_kind in {human, llm} (never the engine), verdict in {matches, partial, mismatch, cannot_judge}, a non-empty reviewer and rationale, a YYYY-MM-DD date, a 64-hex pair_hash and an existing requirement_id",
	Why:   "a reading is the reader's judgment, so the engine checks only that it is attributable and complete; it never certifies that the text matches the code",
	Check: checkMirrorMarkShape,
})
