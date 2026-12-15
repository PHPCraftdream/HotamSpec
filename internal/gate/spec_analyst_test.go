package gate

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// analystFixture is a two-object domain: Transfer is declared after Account
// in the source, and its rules are declared first.
func analystFixture(t *testing.T) *ontology.Graph {
	root := writeAtomPipelineFixture(t, map[string]string{
		"manifest.json": `{"self_hosting":false}`,
		"spec/model/model.go": `package model

// Account is a customer's money holder.
type Account struct {
	// Cents is the balance in cents.
	Cents int
	Closed bool
	audit string
}

// Transfer moves money between two accounts.
type Transfer struct {
	To     int
	From   int
	Amount int
}
`,
	})
	return &ontology.Graph{DomainDir: root, SelfExecutingAtoms: true, Languages: []string{"en"}, DefaultLanguage: "en"}
}

func analystRow(id, claim, link string, order int, artifacts ...specArtifact) (ontology.Requirement, SpecRow) {
	req := ontology.Requirement{ID: id, Claim: claim, Status: ontology.StatusSETTLED, DeclOrder: order,
		ImplementedBy: []string{link}, VerifiedBy: []string{"spec/model/model_test.go:TestAll"}}
	var passed, failed []specArtifact
	for _, artifact := range artifacts {
		if artifact.Verdict == "pass" {
			passed = append(passed, artifact)
		} else {
			failed = append(failed, artifact)
		}
	}
	return req, SpecRow{req: req, outcomes: []specTestOutcome{{entry: req.VerifiedBy[0], artifacts: passed, failedArtifacts: failed}}}
}

func analystObject(fields map[string]string) *ontology.ObservedValue {
	value := &ontology.ObservedValue{Kind: "object", Fields: map[string]ontology.ObservedValue{}}
	for name, number := range fields {
		value.Fields[name] = ontology.ObservedValue{Kind: "integer", Integer: number}
	}
	return value
}

func analystFact(input *ontology.ObservedValue, expected, actual string) specArtifact {
	verdict := "pass"
	if expected != actual {
		verdict = "fail"
	}
	return specArtifact{Mode: "fact", Verdict: verdict, value: actual,
		own: &specObservation{Passed: verdict == "pass", Expected: expected, Actual: actual, RawInput: input}}
}

func TestAnalystPageGroupsRulesByObjectWithExamples(t *testing.T) {
	g := analystFixture(t)
	transferAllowed, transferRow := analystRow("R-transfer-allowed", "A transfer is allowed when the amount is positive", "spec/model/model.go:Transfer.Allowed", 1,
		specArtifact{Mode: "holds", Verdict: "pass", value: "true", own: &specObservation{Passed: true, Expected: "true", Actual: "true",
			RawInput: analystObject(map[string]string{"From": "1", "To": "2", "Amount": "50"})}},
		specArtifact{Mode: "holds", Verdict: "pass", value: "false", own: &specObservation{Passed: true, Expected: "false", Actual: "false",
			RawInput: analystObject(map[string]string{"From": "1", "To": "2", "Amount": "0"})}})
	balance, balanceRow := analystRow("R-account-balance", "Balance after a deposit: the old balance plus the deposit", "spec/model/model.go:Account.BalanceAfter", 2,
		analystFact(nil, "150", "150"),
		analystFact(nil, "<nil>", "<nil>"),
		analystFact(nil, "200", "190"))
	unchecked := ontology.Requirement{ID: "R-account-limit", Claim: "An account never goes below zero", Status: ontology.StatusSETTLED, DeclOrder: 3,
		ImplementedBy: []string{"spec/model/model.go:Account.NonNegative"}}
	g.Requirements = []ontology.Requirement{balance, transferAllowed, unchecked}
	rows := map[string]SpecRow{transferAllowed.ID: transferRow, balance.ID: balanceRow}

	doc, err := BuildSpecFromRowsForLanguage(g, rows, "en")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Domain specification",
		"grouped by the object they belong to",
		"## Transfer\n\nTransfer moves money between two accounts.\n\n**Fields:** To (`int`), From (`int`), Amount (`int`)",
		"### A transfer is allowed when the amount is positive",
		"| To | From | Amount | Result |\n|---|---|---|---|\n| 2 | 1 | 50 | yes |\n| 2 | 1 | 0 | no |",
		"## Account\n\nAccount is a customer's money holder.\n\n**Fields:**\n\n- Cents (`int`) — Cents is the balance in cents.\n- Closed (`bool`)",
		"| Result | Actual |\n|---|---|\n| 150 |  |\n| — |  |\n| 200 | **FAILED** 190 |",
		"**Executed checks:** 2 passed; 1 failed.",
		"## Rules without an executed check\n\nThese rules have no executed check yet; they are not shown as verified.\n\n- An account never goes below zero",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("rule page lacks %q:\n%s", want, doc)
		}
	}
	if strings.Index(doc, "## Transfer") > strings.Index(doc, "## Account") {
		t.Errorf("objects are not in the order of their first declared rule:\n%s", doc)
	}
	// Anchors stay for links; the visible text carries no technical layer.
	var visible []string
	for _, line := range strings.Split(doc, "\n") {
		if !strings.HasPrefix(line, "<a id=") {
			visible = append(visible, line)
		}
	}
	for _, technical := range []string{"R-transfer-allowed", "**Status:**", "model_test.go", "— **held**", "audit"} {
		if strings.Contains(strings.Join(visible, "\n"), technical) {
			t.Errorf("rule page shows technical %q:\n%s", technical, doc)
		}
	}
}

func TestAnalystPageKeepsSectionedSpecificationFlat(t *testing.T) {
	g := analystFixture(t)
	second, secondRow := analystRow("R-second", "§2 The second rule", "spec/model/model.go:Account.Second", 1, analystFact(nil, "2", "2"))
	first, firstRow := analystRow("R-first", "§1 The first rule", "spec/model/model.go:Transfer.First", 2, analystFact(nil, "1", "1"))
	second.AtomKind, first.AtomKind = "rule", "rule"
	secondRow.req, firstRow.req = second, first
	g.Requirements = []ontology.Requirement{second, first}
	g.Conformance = &ontology.ConformanceConfig{RuleCases: true}
	g.SelfExecutingAtoms = false
	doc, err := BuildSpecFromRowsForLanguage(g, map[string]SpecRow{second.ID: secondRow, first.ID: firstRow}, "en")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc, "## Normative rules") || strings.Contains(doc, "## Account") || strings.Contains(doc, "## Transfer") {
		t.Fatalf("a sectioned specification grew object headings:\n%s", doc)
	}
	if !strings.Contains(doc, "## §1 The first rule") || strings.Index(doc, "§1 The first rule") > strings.Index(doc, "§2 The second rule") {
		t.Fatalf("sections are not in section order:\n%s", doc)
	}
	if strings.Contains(doc, "| Result |") || strings.Contains(doc, "grouped by the object") {
		t.Fatalf("a sectioned specification switched to the grouped page's tables:\n%s", doc)
	}
}

func TestAnalystCellReadsValuesInTheReadersTerms(t *testing.T) {
	yes := true
	text, empty := "Delivered", ""
	cases := []struct {
		value *ontology.ObservedValue
		want  string
		ok    bool
	}{
		{nil, "—", true},
		{&ontology.ObservedValue{Kind: "null"}, "—", true},
		{&ontology.ObservedValue{Kind: "bool", Bool: &yes}, "yes", true},
		{&ontology.ObservedValue{Kind: "text", Text: &text}, "Delivered", true},
		{&ontology.ObservedValue{Kind: "text", Text: &empty}, `""`, true},
		{analystObject(map[string]string{"B": "2", "A": "1"}), "A: 1, B: 2", true},
		{&ontology.ObservedValue{Kind: "array", Items: []ontology.ObservedValue{{Kind: "integer", Integer: "1"}, {Kind: "integer", Integer: "2"}}}, "[1, 2]", true},
		{&ontology.ObservedValue{Kind: "bytes", Bytes: "a2V5ID0gMQ=="}, "", false},
	}
	for _, tc := range cases {
		got, ok, err := analystCell(tc.value, "en")
		if err != nil || ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("analystCell(%+v) = %q, %v, %v; want %q, %v", tc.value, got, ok, err, tc.want, tc.ok)
		}
	}
}
