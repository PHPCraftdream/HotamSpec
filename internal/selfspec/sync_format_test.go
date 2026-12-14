package selfspec

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// A history line is written into graph.json for good. It must be a pure
// function of the data: a struct that holds pointers (case inputs and
// expectations) printed with %v embeds heap addresses that differ on every run.
func TestSyncHistorySummaryHasNoHeapAddresses(t *testing.T) {
	text := "35 cents"
	value := &ontology.ObservedValue{Kind: "text", Text: &text}
	old := []ontology.CaseDefinition{{ID: "case-a", Test: "m_test.go:TestA", Input: value, Expected: value}}
	next := []ontology.CaseDefinition{{ID: "case-a", Test: "m_test.go:TestA", Input: value}}

	summary := summarizeSyncFieldDiffs([]FieldDiff{{Field: "Cases", Old: old, New: next}})
	if strings.Contains(summary, "0x") {
		t.Fatalf("history summary leaks a heap address: %s", summary)
	}
	if !strings.Contains(summary, "35 cents") || !strings.Contains(summary, "case-a") {
		t.Fatalf("history summary must still say what changed: %s", summary)
	}
	again := summarizeSyncFieldDiffs([]FieldDiff{{Field: "Cases", Old: old, New: next}})
	if summary != again {
		t.Fatalf("history summary must be deterministic:\n%s\n%s", summary, again)
	}
	if got := FormatSyncValue("plain text"); got != "plain text" {
		t.Fatalf("a string value must stay as written, got %q", got)
	}
}
