package selfspec

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

func TestSyncGraphTreatsAShiftedDeclOrderAsAMoveNotAChange(t *testing.T) {
	rule := func(id string, order int) ontology.Requirement {
		return ontology.Requirement{ID: id, Claim: id, Status: ontology.StatusSETTLED, DeclOrder: order}
	}
	g := &ontology.Graph{Requirements: []ontology.Requirement{rule("R-b", 1), rule("R-c", 2)}}
	reg := registry.New[ontology.Requirement]()
	for _, r := range []ontology.Requirement{rule("R-a", 1), rule("R-b", 2), rule("R-c", 3)} {
		reg.MustRegister(r.ID, r)
	}

	report, err := SyncGraph(g, reg, "2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Entries) != 1 || report.Entries[0].ID != "R-a" || report.Entries[0].Kind != SyncKindAdded {
		t.Fatalf("entries = %+v, want only R-a added", report.Entries)
	}
	for i, want := range []int{2, 3} {
		r := g.Requirements[i]
		if r.DeclOrder != want || len(r.History) != 0 {
			t.Errorf("%s: DeclOrder %d, history %v; want order %d and no history", r.ID, r.DeclOrder, r.History, want)
		}
	}
	want := []SyncReorder{{ID: "R-b", From: 1, To: 2}, {ID: "R-c", From: 2, To: 3}}
	if len(report.Reordered) != 2 || report.Reordered[0] != want[0] || report.Reordered[1] != want[1] {
		t.Errorf("Reordered = %v, want %v", report.Reordered, want)
	}

	again, err := SyncGraph(g, reg, "2026-12-24")
	if err != nil || !again.Empty() {
		t.Fatalf("second sync: %+v, %v; want nothing", again, err)
	}
}
