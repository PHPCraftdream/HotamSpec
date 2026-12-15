package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
)

var mirrorHashLine = regexp.MustCompile(`pair hash: ([0-9a-f]{64})`)

// Not parallel: captureStdout mutates process-global os.Stdout.
func TestCmdMirror_RecordsReadingAndGoesStaleWhenClaimChanges(t *testing.T) {
	const id = "R-no-hand-edit-graph"
	domainDir := copySelfDomain(t)

	shown := captureStdout(t, func() {
		if err := cmdMirror([]string{"show", id, "--domain", domainDir}); err != nil {
			t.Fatalf("mirror show: %v", err)
		}
	})
	m := mirrorHashLine.FindStringSubmatch(shown)
	if m == nil || !strings.Contains(shown, "IMPLEMENTED_BY") || !strings.Contains(shown, "reading:   NONE") {
		t.Fatalf("show must print the pair, its hash and state NONE, got:\n%s", shown)
	}
	hash := m[1]

	record := func(h, kind string) error {
		return cmdMirror([]string{"record", id, "--domain", domainDir, "--pair-hash", h, "--verdict", "matches",
			"--reviewer-kind", kind, "--reviewer", "tester", "--rationale", "read the pair", "--today", "2026-12-14"})
	}
	if err := record(strings.Repeat("0", 64), "human"); err == nil || !strings.Contains(err.Error(), "changed since it was shown") {
		t.Fatalf("a hash that is not the shown pair must be refused, got %v", err)
	}
	if err := record(hash, "engine"); err == nil {
		t.Fatal("the engine must not be accepted as a reviewer")
	}
	if err := record(hash, "human"); err != nil {
		t.Fatalf("record: %v", err)
	}

	if out := captureStdout(t, func() { _ = cmdMirror([]string{"stale", "--domain", domainDir}) }); !strings.Contains(out, "none stale") {
		t.Fatalf("a fresh reading must not be stale, got:\n%s", out)
	}

	graphPath := filepath.Join(domainDir, "graph.json")
	data, err := os.ReadFile(graphPath)
	if err != nil {
		t.Fatal(err)
	}
	claim := `"claim": "`
	i := strings.Index(string(data), `"id": "`+id+`"`)
	j := strings.Index(string(data)[i:], claim)
	if i < 0 || j < 0 {
		t.Fatalf("could not locate the claim of %s in the copied graph", id)
	}
	at := i + j + len(claim)
	edited := string(data)[:at] + "(edited) " + string(data)[at:]
	if err := os.WriteFile(graphPath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := captureStdout(t, func() { _ = cmdMirror([]string{"stale", "--domain", domainDir}) }); !strings.Contains(out, id) || !strings.Contains(out, "STALE") {
		t.Fatalf("changing the claim must make the reading STALE, got:\n%s", out)
	}
}

// TestCmdMirrorTodoAndWhatNowBand proves that the agent sees where reading is
// owed without asking: `mirror todo` lists the self domain's atoms nobody has
// read, what-now repeats them in a band outside the diagnosis, and a reading
// that found the phrase and the code apart becomes a question for the analyst.
// Not parallel: captureStdout mutates process-global os.Stdout.
func TestCmdMirrorTodoAndWhatNowBand(t *testing.T) {
	const atom = "R-catalog-supported"
	domainDir := copySelfDomain(t)
	restoreSelfRequirement(t, domainDir, atom)

	todo := captureStdout(t, func() {
		if err := cmdMirror([]string{"todo", "--domain", domainDir}); err != nil {
			t.Fatalf("mirror todo: %v", err)
		}
	})
	if !strings.Contains(todo, "unread") || !strings.Contains(todo, "  "+atom+"\n") || strings.Contains(todo, "R-no-hand-edit-graph") {
		t.Fatalf("todo must list the unread atoms and nothing that is not an atom, got:\n%s", todo)
	}

	band := captureStdout(t, func() {
		if err := cmdWhatNow([]string{"--domain", domainDir, "--today", "2026-12-15"}); err != nil {
			t.Fatalf("what-now: %v", err)
		}
	})
	if !strings.Contains(band, "[reading] ") || !strings.Contains(band, "atom(s) unread: ") || !strings.Contains(band, atom) || !strings.Contains(band, "outside the diagnosis") {
		t.Fatalf("what-now must show the reading band, got:\n%s", band)
	}

	shown := captureStdout(t, func() {
		if err := cmdMirror([]string{"show", atom, "--domain", domainDir}); err != nil {
			t.Fatalf("mirror show: %v", err)
		}
	})
	m := mirrorHashLine.FindStringSubmatch(shown)
	if m == nil {
		t.Fatalf("show printed no pair hash:\n%s", shown)
	}
	if err := cmdMirror([]string{"record", atom, "--domain", domainDir, "--pair-hash", m[1], "--verdict", "mismatch",
		"--reviewer-kind", "llm", "--reviewer", "agent", "--rationale", "the phrase names a language the code refuses", "--today", "2026-12-15"}); err != nil {
		t.Fatalf("record: %v", err)
	}
	todo = captureStdout(t, func() { _ = cmdMirror([]string{"todo", "--domain", domainDir}) })
	if !strings.Contains(todo, "ask the analyst") || !strings.Contains(todo, atom+"  mismatch — the phrase names a language the code refuses") || strings.Contains(todo, "  "+atom+"\n") {
		t.Fatalf("a mismatch reading must move the atom from unread to the analyst's questions, got:\n%s", todo)
	}
	owed, err := surveyReadings(domainDir)
	if err != nil {
		t.Fatalf("survey: %v", err)
	}
	if band = readingBand(owed, domainDir); !strings.Contains(band, "to ask the analyst: "+atom+" (mismatch)") {
		t.Fatalf("what-now must name the question, got:\n%s", band)
	}

	asJSON := captureStdout(t, func() { _ = cmdMirror([]string{"todo", "--domain", domainDir, "--json"}) })
	var survey struct {
		Atoms     int `json:"atoms"`
		Questions []struct {
			RequirementID string `json:"requirement_id"`
		} `json:"questions"`
	}
	if err := json.Unmarshal([]byte(asJSON), &survey); err != nil || survey.Atoms < 1 || len(survey.Questions) != 1 || survey.Questions[0].RequirementID != atom {
		t.Fatalf("todo --json must carry the survey (err=%v):\n%s", err, asJSON)
	}
}

// restoreSelfRequirement puts one requirement of the real self domain back
// into a fixture copy, which strips the atom requirements by default.
func restoreSelfRequirement(t *testing.T, domainDir, id string) {
	t.Helper()
	real, err := loader.LoadGraph(selfDomainGraph)
	if err != nil {
		t.Fatalf("load %s: %v", selfDomainGraph, err)
	}
	gp := filepath.Join(domainDir, "graph.json")
	g, err := loader.LoadGraph(gp)
	if err != nil {
		t.Fatalf("load %s: %v", gp, err)
	}
	found := false
	for _, r := range real.Requirements {
		if r.ID == id {
			g.Requirements = append(g.Requirements, r)
			found = true
		}
	}
	if !found {
		t.Fatalf("%s is not in the self domain", id)
	}
	if err := loader.WriteGraph(gp, g); err != nil {
		t.Fatalf("write %s: %v", gp, err)
	}
}
