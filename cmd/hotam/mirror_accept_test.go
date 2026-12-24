package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// TestAcceptanceBatchBindsWordsToThePair proves what an acceptance records and
// what it refuses: a SIGNED entry at the acceptance stage per requirement, with
// the person's words verbatim, their stakeholder id, a run named after the date
// and the current pair hash as evidence; and a refusal for someone who is not a
// stakeholder, for empty words, for an unknown or REJECTED requirement, for one
// shown hash given for two requirements, and for a shown hash the pair has
// moved away from.
func TestAcceptanceBatchBindsWordsToThePair(t *testing.T) {
	root := t.TempDir()
	src := "package p\n\ntype Parcel struct{ Grams int }\n\n// A parcel heavier than 30 kilograms cannot be shipped\nfunc (p Parcel) TooHeavy() bool { return p.Grams > 30000 }\n\n// A parcel is light under one kilogram\nfunc (p Parcel) Light() bool { return p.Grams < 1000 }\n"
	if err := os.WriteFile(filepath.Join(root, "p.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	req := func(id, ref, status string) ontology.Requirement {
		return ontology.Requirement{ID: id, Claim: id + " claim", Status: status, ImplementedBy: []string{ref}}
	}
	g := &ontology.Graph{DomainDir: root,
		Stakeholders: []ontology.Stakeholder{{ID: "owner"}, {ID: "analyst"}},
		Requirements: []ontology.Requirement{
			req("R-heavy", "p.go:Parcel.TooHeavy", "SETTLED"),
			req("R-light", "p.go:Parcel.Light", "SETTLED"),
			req("R-old", "p.go:Parcel.Light", "REJECTED"),
		}}
	words := "Yes, that is right."
	ok := acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15"}

	batch, err := acceptanceBatch(g, []string{"R-heavy", "R-light"}, ok)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Entries) != 2 {
		t.Fatalf("want one entry per requirement, got %+v", batch.Entries)
	}
	heavy, _, err := mirrorPair(g, g.Requirements[0])
	if err != nil {
		t.Fatal(err)
	}
	e := batch.Entries[0]
	if e.RequirementID != "R-heavy" || e.Stage != ontology.GateStageAcceptance || e.State != ontology.GateSignoffStateSigned ||
		e.DecidedBy != "analyst" || e.Verbatim != words || e.Instrument != "personal" || e.Date != "2026-12-15" ||
		e.PipelineRun != "acceptance-2026-12-15" || len(e.Evidence) != 2 || e.Evidence[0] != mirror.PairEvidencePrefix+heavy || e.Evidence[1] != pairNotShownEvidence {
		t.Errorf("entry %+v, want R-heavy SIGNED at acceptance by analyst with the words and pair %s", e, heavy)
	}

	refused := map[string]struct {
		ids []string
		a   acceptance
	}{
		"not a stakeholder":          {[]string{"R-heavy"}, acceptance{By: "nobody", Words: words, Instrument: "personal", Date: "2026-12-15"}},
		"--words is required":        {[]string{"R-heavy"}, acceptance{By: "analyst", Words: " ", Instrument: "personal", Date: "2026-12-15"}},
		"not found":                  {[]string{"R-missing"}, ok},
		"is REJECTED":                {[]string{"R-old"}, ok},
		"names one pair":             {[]string{"R-heavy", "R-light"}, acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15", PairHash: heavy}},
		"changed since it was shown": {[]string{"R-heavy"}, acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15", PairHash: strings.Repeat("0", 64)}},
	}
	for want, c := range refused {
		if _, err := acceptanceBatch(g, c.ids, c.a); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal containing %q, got %v", want, err)
		}
	}

	// The hash shown before is accepted while the pair has not moved.
	// With the hash, the entry carries no "unconfirmed" mark.
	confirmed, err := acceptanceBatch(g, []string{"R-heavy"}, acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15", PairHash: heavy})
	if err != nil {
		t.Fatalf("the current shown hash must be accepted: %v", err)
	}
	if got := confirmed.Entries[0].Evidence; len(got) != 1 {
		t.Errorf("evidence with a shown hash = %v, want the pair only", got)
	}
}

// TestAcceptanceLinesInTodoAndBand proves how acceptance reads: a domain with
// no acceptance gets one hint in mirror todo and nothing in the what-now band;
// once it is accepting, both name the atoms not accepted and the acceptances
// changed since, each with what to do next.
func TestAcceptanceLinesInTodoAndBand(t *testing.T) {
	none := mirror.Survey{Atoms: 2, Current: 2, Unread: []string{}, Stale: []string{}}
	if out := formatMirrorTodo(none); !strings.Contains(out, "acceptance: none recorded yet") || strings.Contains(out, "not accepted —") {
		t.Errorf("todo with no acceptance:\n%s", out)
	}
	if band := readingBand(none, "domains/d"); band != "" {
		t.Errorf("a domain with nothing owed and no acceptance shows no band, got:\n%s", band)
	}

	accepting := mirror.Survey{Atoms: 3, Current: 3, Accepting: true, Accepted: 1,
		Unaccepted: []string{"R-free"}, AcceptedChanged: []string{"R-heavy"}}
	out := formatMirrorTodo(accepting)
	for _, want := range []string{
		"acceptance: 1 accepted and current, 1 not accepted, 1 changed since accepted",
		"not accepted — show the analyst the rule (its phrase with its examples) and record their answer with `hotam mirror accept",
		"\n  R-free\n",
		"changed since accepted — the phrase, the code or the examples changed after the analyst accepted; show the rule again:\n  R-heavy\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("todo lacks %q:\n%s", want, out)
		}
	}
	band := readingBand(accepting, "domains/d")
	for _, want := range []string{
		"[acceptance] 1 of 3 atom(s) not accepted by the analyst: R-free",
		"[acceptance] 1 changed since accepted — show again: R-heavy",
		"`hotam mirror todo --domain domains/d`",
	} {
		if !strings.Contains(band, want) {
			t.Errorf("band lacks %q:\n%s", want, band)
		}
	}
}
