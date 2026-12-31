package main

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

// The preview tells a gate that passed from one that never ran, in text and in JSON.
func TestSyncPreviewSaysWhatEveryGateCameTo(t *testing.T) {
	t.Parallel()
	const formal = "C-sync-gate-formal"
	report := &selfspec.SyncReport{Entries: []selfspec.SyncReportEntry{{
		ID: "R-sync-gate-changing", Kind: selfspec.SyncKindChanged,
		FieldDiffs: []selfspec.FieldDiff{{Field: "Claim", Old: "old", New: "the widget component shall NEVER frobnicate on startup"}},
	}}}
	for name, c := range map[string]struct {
		conflict, broken bool
		ack              landAckOptions
		states           [3]gateState
		text             []string
	}{
		"nothing in the way": {false, false, landAckOptions{}, [3]gateState{gateClear, gateClear, gateClear},
			[]string{"[7 confront] clear", "[8 pre/post-violations] clear", "[9 append-only] clear"}},
		"an open conflict": {true, false, landAckOptions{}, [3]gateState{gateBlocked, gateNotRun, gateNotRun},
			[]string{"[7 confront] BLOCKED", "[8 pre/post-violations] not run", "[9 append-only] not run"}},
		"a decision on it": {true, false, landAckOptions{DecisionRef: "ticket 7"}, [3]gateState{gateAcked, gateClear, gateClear},
			[]string{"[7 confront] acknowledged — --decision-ref ticket 7", "[7 confront] acknowledged: R-", "[9 append-only] clear"}},
		"a decision on another": {true, false, landAckOptions{AckConflict: "C-other"}, [3]gateState{gateBlocked, gateNotRun, gateNotRun},
			[]string{`BLOCKED: --ack-conflict "C-other" does not match any Conflict`}},
		"a new violation": {false, true, landAckOptions{}, [3]gateState{gateClear, gateBlocked, gateNotRun},
			[]string{"[8 pre/post-violations] BLOCKED", "[9 append-only] not run"}},
	} {
		before, after := syncGatesTestGraph(), syncGatesTestGraph()
		if c.conflict {
			carrier := ontology.Conflict{ID: formal, Axis: "startup", Context: "widget startup",
				Members: []string{"R-sync-gate-changing", "R-sync-gate-existing"}, Lifecycle: ontology.ConflictDETECTED}
			before.Conflicts, after.Conflicts = []ontology.Conflict{carrier}, []ontology.Conflict{carrier}
		}
		if c.broken {
			after.Requirements[0].Status = "NONSENSE"
		}
		gates, err := runSyncGates(before, after, report, c.ack)
		if got := [3]gateState{gates.Confront, gates.Violations, gates.AppendOnly}; got != c.states {
			t.Errorf("%s: %v, want %v (%v)", name, got, c.states, err)
		}
		if refused := c.states[0] == gateBlocked || c.states[1] == gateBlocked; refused != (err != nil) {
			t.Errorf("%s: a real run says %v", name, err)
		}
		var out strings.Builder
		(&syncRun{gates: gates, gateErr: err, ack: c.ack, out: &out}).renderGates()
		for _, want := range c.text {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s: no %q in\n%s", name, want, out.String())
			}
		}
		if raw, err := json.Marshal(gates); err != nil || !strings.Contains(string(raw), `"violations":"`+string(c.states[1])+`"`) {
			t.Errorf("%s: %s (%v)", name, raw, err)
		}
	}
}

func TestAcknowledgementOfSpacesIsNone(t *testing.T) {
	t.Parallel()
	for _, given := range [][2]string{{"  ", ""}, {"", "\t "}} {
		if _, err := newLandAckOptions(given[0], given[1]); err == nil || !strings.Contains(err.Error(), "only spaces") {
			t.Errorf("%q: %v", given, err)
		}
	}
	if o, err := newLandAckOptions("", " ticket 7 "); err != nil || o.DecisionRef != "ticket 7" || !o.hasAck() {
		t.Errorf("%+v, %v", o, err)
	}
	if o, err := newLandAckOptions("", ""); err != nil || o.hasAck() {
		t.Errorf("no flags are no decision: %+v, %v", o, err)
	}
	for name, run := range map[string]func([]string) error{"land": cmdLand, "apply-proposal": cmdApplyProposal} {
		if err := run([]string{"--today", "2026-12-31", "--decision-ref", " ", "x.json"}); err == nil || !strings.Contains(err.Error(), "only spaces") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

type closer struct{ err error }

func (c closer) Close() error { return c.err }

func TestLeftoverFilesAreNoFailureOfTheCommand(t *testing.T) {
	t.Parallel()
	busy, refused := errors.New("the file is busy"), errors.New("refused")
	if err := closeSession(nil, closer{busy}); err != nil {
		t.Errorf("a change that landed must not look failed: %v", err)
	}
	if err := closeSession(refused, closer{busy}); !errors.Is(err, refused) || !errors.Is(err, busy) {
		t.Errorf("a failure keeps both: %v", err)
	}
}

// The graph still speaks the old language: that is what the sync is run to change.
func TestSyncFollowsAChangedDefaultLanguage(t *testing.T) {
	if testing.Short() {
		t.Skip("syncs a real domain twice; skipped in -short")
	}
	t.Parallel()
	w := newConsumerWay(t, bothWaysSettings())
	if err := w.confirm(t, extractDiffHash(t, w.show(t))); err != nil {
		t.Fatal(err)
	}
	mergeCorpusManifest(t, filepath.Join(w.domainDir, "manifest.json"), map[string]json.RawMessage{"default_language": json.RawMessage(`"ru"`)})
	if _, err := loadDomainGraph(w.domainDir); err == nil {
		t.Fatal("a strict load must refuse the old claims, or this test shows nothing")
	}
	shown := w.show(t)
	if !strings.Contains(shown, "[CHANGED] R-shipping-price") {
		t.Fatalf("the claim changes its language:\n%s", shown)
	}
	_, _, err := w.run(t, []string{"--domain", w.domainDir, "--today", bothWaysToday, "--confirm-hash", "0000"})
	if err == nil || !strings.Contains(err.Error(), "without --confirm-hash") || strings.Contains(err.Error(), "--dry-run") {
		t.Errorf("the advice must name a flag that exists: %v", err)
	}
	if err := w.confirm(t, extractDiffHash(t, shown)); err != nil {
		t.Fatal(err)
	}
	g, err := loadDomainGraph(w.domainDir)
	if err != nil {
		t.Fatal(err)
	}
	if r, _ := ontology.RequirementByID(g, "R-shipping-price"); !strings.HasPrefix(r.Claim, "Цена отправки") {
		t.Errorf("claim %q", r.Claim)
	}
}
