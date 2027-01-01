package gate

import (
	"path"
	"regexp"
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

// A topic and a package may ask for one page: neither may take it from the other.
func TestTopicAndPackageOfOneNameAreRefused(t *testing.T) {
	t.Parallel()
	in := func(id, topic, file string) ontology.Requirement {
		return ontology.Requirement{ID: id, Claim: id, Status: ontology.StatusSETTLED, Topic: topic, ImplementedBy: []string{file + ":F"}}
	}
	g := &ontology.Graph{
		Topics:       []ontology.Topic{{ID: "transfers", Title: "Transfers"}, {ID: "people", Title: "People"}},
		Requirements: []ontology.Requirement{in("R-a", "transfers", "spec/model/a.go"), in("R-b", "people", "spec/topic/transfers/b.go")},
	}
	_, err := BuildSpecDocumentsFromRows(g, nil)
	for _, want := range []string{"package spec/topic/transfers", "topic transfers", "docs/gen/spec/topic/transfers.md"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("the refusal must name %q: %v", want, err)
		}
	}
	g.Requirements[1].ImplementedBy = []string{"spec/topics/b.go:F"}
	docs, err := BuildSpecDocumentsFromRows(g, nil)
	if err != nil || docs["spec/topic/transfers.md"] == "" || docs["spec/topics.md"] == "" {
		t.Errorf("two pages, two names: %v", err)
	}
}

// Every evidence link of a page starts at that page, however deep it lies.
func TestEvidenceLinksStartAtTheirPage(t *testing.T) {
	t.Parallel()
	g := analystFixture(t)
	requirement, row := analystRow("R-transfer-allowed", "A transfer is allowed when the amount is positive", "spec/model/model.go:Transfer.Allowed", 1,
		specArtifact{Mode: "holds", Verdict: "pass", value: "true", own: &specObservation{Passed: true, Expected: "true", Actual: "true",
			RawInput: analystObject(map[string]string{"From": "1", "To": "2", "Amount": "50"})}})
	requirement.AtomDiscovered, requirement.Topic, requirement.AtomKind = true, "transfers", "rule"
	row.req = requirement
	g.Requirements, g.Topics = []ontology.Requirement{requirement}, []ontology.Topic{{ID: "transfers", Title: "Transfers"}}
	g.Conformance = &ontology.ConformanceConfig{RuleCases: true}
	docs, err := BuildSpecDocumentsFromRows(g, map[string]SpecRow{requirement.ID: row})
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for page, text := range docs {
		for _, match := range regexp.MustCompile(`\]\(([^)]*evidence/requirements/[^)]*)\)`).FindAllStringSubmatch(text, -1) {
			found++
			if target := path.Join(path.Dir(page), match[1]); !strings.HasPrefix(target, "evidence/requirements/") {
				t.Errorf("%s links to %s, which is %s", page, match[1], target)
			}
		}
	}
	if found < 2 {
		t.Errorf("%d links on the pages %v", found, docs)
	}
}
