package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestExternal_MirrorAcceptBindsToThePair walks the analyst's acceptance in a
// clean consumer project built from the corpus's parcels domain: before any
// acceptance the domain is asked for none; a person who is not a stakeholder
// is refused and nothing is written; an acceptance lands with the analyst's
// words and the pair it was given for, the other atoms then read as not
// accepted, and the graph stays clean; after the phrase changes and
// sync-domain re-derives the requirement, the acceptance is still there and
// reads as changed since accepted; accepting again against the hash shown
// before the change is refused, and against the current pair it is current.
func TestExternal_MirrorAcceptBindsToThePair(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs a consumer project; skipped in -short")
	}
	t.Parallel()
	dir := filepath.Join(corpusRoot, "parcels")
	raw, err := os.ReadFile(filepath.Join(dir, "corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c corpusCase
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	h := newForeignProject(t, "parcels", "", corpusSpecFiles(t, filepath.Join(dir, "spec")))
	mergeCorpusManifest(t, filepath.Join(h.domain, "manifest.json"), c.Manifest)
	h.land()
	const atom = "R-parcel-too-heavy"
	todo := func() string { return h.hotam(h.proj, "mirror", "todo", "--domain", h.domain) }
	whatNow := func() string { return h.hotam(h.proj, "what-now", "--domain", h.domain) }
	pairHash := func() string {
		out := h.hotam(h.proj, "mirror", "show", atom, "--domain", h.domain)
		m := regexp.MustCompile(`pair hash: ([0-9a-f]{64})`).FindStringSubmatch(out)
		if m == nil {
			t.Fatalf("mirror show prints no pair hash:\n%s", out)
		}
		return m[1]
	}
	accept := func(hash string) (string, error) {
		return h.runIn(h.proj, h.bin, "mirror", "accept", atom, "--by", "analyst", "--words", "Yes, that is right: nothing over 30 kg ships.",
			"--domain", h.domain, "--today", "2026-12-14", "--pair-hash", hash)
	}

	if out := todo(); !strings.Contains(out, "acceptance: none recorded yet") {
		t.Fatalf("before any acceptance the domain is asked for none:\n%s", out)
	}
	if out := whatNow(); strings.Contains(out, "[acceptance]") {
		t.Fatalf("what-now shows acceptance lines before anyone accepted:\n%s", out)
	}

	graphBefore, err := os.ReadFile(filepath.Join(h.domain, "graph.json"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := h.runIn(h.proj, h.bin, "mirror", "accept", atom, "--by", "nobody", "--words", "ok", "--domain", h.domain, "--today", "2026-12-15"); err == nil || !strings.Contains(out, "not a stakeholder") {
		t.Fatalf("accepting as someone undeclared must be refused: %v\n%s", err, out)
	}
	if graphAfter, _ := os.ReadFile(filepath.Join(h.domain, "graph.json")); string(graphAfter) != string(graphBefore) {
		t.Fatal("a refused acceptance changed graph.json")
	}

	if out, err := accept(""); err == nil || !strings.Contains(out, "--pair-hash is required") {
		t.Fatalf("an acceptance without the shown hash must be refused: %v\n%s", err, out)
	}
	out, err := accept(pairHash())
	if err != nil || !strings.Contains(out, "accepted: "+atom+" by analyst on 2026-12-14") || !strings.Contains(out, "landed:") {
		t.Fatalf("the acceptance must land: %v\n%s", err, out)
	}
	shown := regexp.MustCompile(`mirror-pair:v2:([0-9a-f]{64})`).FindStringSubmatch(out)
	if shown == nil {
		t.Fatalf("the acceptance names no pair:\n%s", out)
	}
	graph, _ := os.ReadFile(filepath.Join(h.domain, "graph.json"))
	for _, want := range []string{`"stage": "acceptance"`, "mirror-pair:v2:" + shown[1], "nothing over 30 kg ships"} {
		if !strings.Contains(string(graph), want) {
			t.Errorf("graph.json lacks %q after the acceptance", want)
		}
	}
	if out := todo(); !strings.Contains(out, "acceptance: 1 accepted and current, 2 not accepted, 0 changed since accepted") {
		t.Errorf("after one acceptance:\n%s", out)
	}
	if out := whatNow(); !strings.Contains(out, "[acceptance] 2 of 3 atom(s) not accepted by the analyst: R-parcel-delivery-cents, R-parcel-free-delivery") {
		t.Errorf("what-now after one acceptance:\n%s", out)
	}
	if out := h.hotam(h.proj, "all-violations", "--domain", h.domain); !strings.Contains(out, "0 violations") {
		t.Errorf("an acceptance must leave the graph clean:\n%s", out)
	}

	// The analyst's rule is reworded: sync-domain re-derives the requirement,
	// the acceptance stays in the graph and no longer matches the pair.
	model := filepath.Join(h.domain, "spec", "model", "parcel.go")
	src, err := os.ReadFile(model)
	if err != nil {
		t.Fatal(err)
	}
	reworded := strings.Replace(string(src), "// A parcel heavier than 30 kilograms cannot be shipped", "// A parcel heavier than 30 kilograms is refused", 1)
	if reworded == string(src) {
		t.Fatal("the phrase to reword is not in parcel.go")
	}
	if err := os.WriteFile(model, []byte(reworded), 0o644); err != nil {
		t.Fatal(err)
	}
	h.land()
	if graph, _ := os.ReadFile(filepath.Join(h.domain, "graph.json")); !strings.Contains(string(graph), "mirror-pair:v2:"+shown[1]) {
		t.Fatal("sync-domain dropped the acceptance")
	}
	if out := todo(); !strings.Contains(out, "1 changed since accepted") || !strings.Contains(out, "changed since accepted — the phrase, the code or the examples changed") {
		t.Errorf("after the rewording the acceptance must read changed since:\n%s", out)
	}
	if out := whatNow(); !strings.Contains(out, "[acceptance] 1 changed since accepted — show again: "+atom) {
		t.Errorf("what-now after the rewording:\n%s", out)
	}

	if out, err := accept(shown[1]); err == nil || !strings.Contains(out, "changed since it was shown") {
		t.Fatalf("accepting against the pair shown before the change must be refused: %v\n%s", err, out)
	}
	if out, err := accept(pairHash()); err != nil {
		t.Fatalf("accepting the reworded rule: %v\n%s", err, out)
	}
	if out := todo(); !strings.Contains(out, "acceptance: 1 accepted and current, 2 not accepted, 0 changed since accepted") {
		t.Errorf("after accepting again:\n%s", out)
	}
}
