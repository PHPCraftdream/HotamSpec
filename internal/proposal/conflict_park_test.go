package proposal

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestApply_ConflictTransition_ParkRequiresHumanSignoff(t *testing.T) {
	t.Parallel()
	cid := ontology.ConflictIdentity("cost-vs-flexibility", "shared scenario")
	path := writeTempGraph(t, baseGraph())
	p := ProposedConflictTransition{ConflictID: cid, NewLifecycle: "REVISIT_WHEN(next review)"}
	assertApplyFails(t, path, p, "decided_by")

	p.DecidedBy = "outsider"
	p.Verbatim = "park it"
	if err := Apply(path, today, p); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	c, ok := findConflict(reload(t, path), cid)
	if !ok || c.Signoff == nil || c.Signoff.DecidedBy != "outsider" || c.DecidedAt != today {
		t.Fatalf("parked conflict carries no signoff: %+v", c)
	}
}
