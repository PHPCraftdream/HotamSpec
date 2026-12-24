package invariants

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestParkedConflictRequiresDecidedBy(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Conflicts: []ontology.Conflict{{ID: "C-1", Lifecycle: "REVISIT_WHEN(later)"}}}
	if vs := checkDecidedHasDecidedBy(g); len(vs) != 1 {
		t.Fatalf("parked conflict without decided_by: want 1 violation, got %v", vs)
	}
}
