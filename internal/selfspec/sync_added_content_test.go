package selfspec

import (
	"encoding/json"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

func addedEntryFor(t *testing.T, claim, status string) SyncReportEntry {
	t.Helper()
	reg := registry.New[ontology.Requirement]()
	reg.MustRegister("R-new-rule", ontology.Requirement{
		ID: "R-new-rule", Claim: claim, Owner: "owner", Status: status, Why: "because",
		CreatedAt: "2026-12-14",
	})
	g := &ontology.Graph{}
	report, err := SyncGraph(g, reg, "2026-12-14")
	if err != nil {
		t.Fatalf("SyncGraph: %v", err)
	}
	if len(report.Entries) != 1 || report.Entries[0].Kind != SyncKindAdded {
		t.Fatalf("want one ADDED entry, got %+v", report.Entries)
	}
	return report.Entries[0]
}

// The owner approves a sync by confirming the hash of what was shown. For a
// requirement that is only being ADDED the report used to carry just its ID, so
// editing its claim or status between the dry run and the confirm left the hash
// unchanged and landed content nobody had read.
func TestSyncReportOfAnAddedRequirementCarriesItsContent(t *testing.T) {
	entry := addedEntryFor(t, "Orders ship only after payment", "SETTLED")
	fields := map[string]any{}
	for _, d := range entry.Initial {
		fields[d.Field] = d.New
	}
	if fields["Claim"] != "Orders ship only after payment" {
		t.Fatalf("an ADDED entry must carry the claim that will land, got %+v", entry.Initial)
	}
	if fields["Status"] != "SETTLED" {
		t.Fatalf("an ADDED entry must carry the status that will land, got %+v", entry.Initial)
	}
	first, _ := json.Marshal(entry)
	other := addedEntryFor(t, "Orders ship before payment", "SETTLED")
	second, _ := json.Marshal(other)
	if string(first) == string(second) {
		t.Fatal("two different claims must serialise (and so hash) differently")
	}
}
