package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// TestAcceptanceBatchBindsWordsToThePair proves what an acceptance records and
// what it refuses: a SIGNED entry at the acceptance stage per requirement, with
// the person's words verbatim, their stakeholder id, a run named after the date
// and the current pair hash as evidence; and a refusal for someone who is not a
// stakeholder, for empty words, for an unknown or REJECTED requirement, for a
// missing shown hash, and for one the pair has moved away from.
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
	s := hotamspec.NewScenario(t, "R-acceptance-recorded-against-the-pair", "An analyst accepts exactly the rule they were shown")
	s.In("ru", "Аналитик принимает ровно то правило, которое ему показали")
	s.Given("a rule in code and an analyst who is a stakeholder of the domain")
	s.In("ru", "правило в коде и аналитик — заинтересованная сторона домена")
	words := "Yes, that is right."
	ok := acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15"}

	heavy, _, err := mirrorPair(g, g.Requirements[0])
	if err != nil {
		t.Fatal(err)
	}
	ok.PairHash = heavy
	batch, err := acceptanceBatch(g, "R-heavy", ok)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Entries) != 1 {
		t.Fatalf("want one entry, got %+v", batch.Entries)
	}
	e := batch.Entries[0]
	s.When("the analyst accepts the rule in their own words")
	s.In("ru", "аналитик принимает правило своими словами")
	s.Then("the acceptance is signed by the analyst", e.State == ontology.GateSignoffStateSigned && e.DecidedBy == "analyst")
	s.In("ru", "приёмка подписана аналитиком")
	s.Eq("the words are kept as said:", e.Verbatim, words)
	s.In("ru", "слова сохранены дословно:")
	s.Then("it names the very phrase, code and test that were shown", len(e.Evidence) == 1 && e.Evidence[0] == mirror.PairEvidencePrefix+heavy)
	s.In("ru", "она называет именно те фразу, код и тест, которые показали")
	if e.RequirementID != "R-heavy" || e.Stage != ontology.GateStageAcceptance || e.State != ontology.GateSignoffStateSigned ||
		e.DecidedBy != "analyst" || e.Verbatim != words || e.Instrument != "personal" || e.Date != "2026-12-15" ||
		e.PipelineRun != "acceptance-2026-12-15" || len(e.Evidence) != 1 || e.Evidence[0] != mirror.PairEvidencePrefix+heavy {
		t.Errorf("entry %+v, want R-heavy SIGNED at acceptance by analyst with the words and pair %s", e, heavy)
	}

	refused := map[string]struct {
		id string
		a  acceptance
	}{
		"not a stakeholder":          {"R-heavy", acceptance{By: "nobody", Words: words, Instrument: "personal", Date: "2026-12-15"}},
		"--words is required":        {"R-heavy", acceptance{By: "analyst", Words: " ", Instrument: "personal", Date: "2026-12-15"}},
		"not found":                  {"R-missing", ok},
		"is REJECTED":                {"R-old", ok},
		"--pair-hash is required":    {"R-heavy", acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15"}},
		"changed since it was shown": {"R-heavy", acceptance{By: "analyst", Words: words, Instrument: "personal", Date: "2026-12-15", PairHash: strings.Repeat("0", 64)}},
	}
	for want, c := range refused {
		if _, err := acceptanceBatch(g, c.id, c.a); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want a refusal containing %q, got %v", want, err)
		}
	}
	refusal := func(want string) bool {
		_, err := acceptanceBatch(g, refused[want].id, refused[want].a)
		return err != nil && strings.Contains(err.Error(), want)
	}
	s.When("the acceptance comes from someone else, without words or after the rule changed")
	s.In("ru", "приёмку даёт посторонний, без слов или после изменения правила")
	s.Then("a person who is not a stakeholder is refused", refusal("not a stakeholder"))
	s.In("ru", "того, кто не является заинтересованной стороной, отвергают")
	s.Then("an acceptance without words is refused", refusal("--words is required"))
	s.In("ru", "приёмку без слов отвергают")
	s.Then("an acceptance of a rule that changed since it was shown is refused", refusal("changed since it was shown"))
	s.In("ru", "приёмку правила, изменившегося после показа, отвергают")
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
