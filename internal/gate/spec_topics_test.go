package gate

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestTopicPagesReadOnTheirOwn(t *testing.T) {
	g := analystFixture(t)
	allowed, allowedRow := analystRow("R-transfer-allowed", "A transfer is allowed when the amount is positive", "spec/model/model.go:Transfer.Allowed", 1,
		specArtifact{Mode: "holds", Verdict: "pass", value: "true", own: &specObservation{Passed: true, Expected: "true", Actual: "true",
			RawInput: analystObject(map[string]string{"From": "1", "To": "2", "Amount": "50"})}})
	allowed.AtomDiscovered, allowed.Topic, allowed.Why = true, "transfers", "An empty transfer hides a mistake."
	allowed.Enforcement = ontology.EnforcementENFORCED
	allowedRow.req = allowed
	journal := ontology.Requirement{ID: "R-journal", Claim: "Every transfer is kept in the journal", Status: ontology.StatusSETTLED, Topic: "transfers",
		Enforcement: ontology.EnforcementPROSE, Enforceability: ontology.EnforceabilityENFORCEABLE, BlockedOn: "the journal",
		Relations: []ontology.Relation{{Kind: "refines", Target: "R-transfer-allowed"}, {Kind: "depends_on", Target: "R-polite"}, {Kind: "replaces", Target: "R-gone"}}}
	polite := ontology.Requirement{ID: "R-polite", Claim: "Clerks explain a refusal", Status: "DRAFT", Topic: "people",
		Enforceability: ontology.EnforceabilityINHERENTLY_PROSE}
	gone := ontology.Requirement{ID: "R-gone", Claim: "Transfers are free", Status: ontology.StatusREJECTED, Topic: "transfers"}
	g.Requirements = []ontology.Requirement{polite, journal, gone, allowed}
	g.Topics = []ontology.Topic{{ID: "transfers", Title: "Transfers"}, {ID: "people", Title: "People"}, {ID: "unused", Title: "Unused"}}

	docs, err := BuildSpecDocumentsFromRows(g, map[string]SpecRow{allowed.ID: allowedRow})
	if err != nil {
		t.Fatal(err)
	}
	for key, wants := range map[string][]string{
		"SPEC.md": {"# SPEC.md — contents", "| [Transfers](spec/topic/transfers.md) | 1 | 1 |\n| [People](spec/topic/people.md) | 0 | 1 |", "## By package"},
		"spec/topic/transfers.md": {
			"# Transfers\n\n[Contents](../../SPEC.md)",
			"## Transfer\n\nTransfer moves money between two accounts.",
			"### A transfer is allowed when the amount is positive",
			"| 2 | 1 | 50 | yes |",
			"`R-transfer-allowed`\n\n**Why:** An empty transfer hides a mistake.",
			"**Code:** [`Transfer.Allowed`](../../../../spec/model/model.go) · **Proven by:** [`TestAll`](../../../../spec/model/model_test.go)",
			"## Requirements",
			"### `R-journal`\n\nEvery transfer is kept in the journal",
			"**Not proven yet, waits for:** the journal · **Builds on:** [`R-transfer-allowed`](#rule-R-transfer-allowed), [`R-polite`](people.md#rule-R-polite)",
		},
		"spec/topic/people.md": {"_Not accepted yet: DRAFT._", "**Judged by a person**"},
	} {
		for _, want := range wants {
			if !strings.Contains(docs[key], want) {
				t.Errorf("%s lacks %q:\n%s", key, want, docs[key])
			}
		}
	}
	for key, doc := range docs {
		if strings.Contains(doc, "R-gone") || strings.Contains(key, "unused") || key == "spec/root.md" {
			t.Errorf("%s: rejected requirements, empty topics and the root page have no place here", key)
		}
	}
}
