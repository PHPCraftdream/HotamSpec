package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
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
func TestCmdMirrorTodoAndWhatNowBand(t *testing.T) {
	t.Parallel()
	const atom = "R-catalog-supported"
	domainDir := copySelfDomain(t)
	restoreSelfRequirement(t, domainDir, atom)
	output := func(command func([]string, io.Writer) error, args ...string) string {
		t.Helper()
		var out bytes.Buffer
		if err := command(args, &out); err != nil {
			t.Fatalf("%s: %v", strings.Join(args, " "), err)
		}
		return out.String()
	}

	todo := output(mirrorCommand, "todo", "--domain", domainDir)
	if !strings.Contains(todo, "unread") || !strings.Contains(todo, "  "+atom+"\n") || strings.Contains(todo, "R-no-hand-edit-graph") {
		t.Fatalf("todo must list the unread atoms and nothing that is not an atom, got:\n%s", todo)
	}

	band := output(whatNowCommand, "--domain", domainDir, "--today", "2026-12-15")
	if !strings.Contains(band, "[reading] ") || !strings.Contains(band, "atom(s) unread: ") || !strings.Contains(band, atom) || !strings.Contains(band, "outside the diagnosis") {
		t.Fatalf("what-now must show the reading band, got:\n%s", band)
	}

	shown := output(mirrorCommand, "show", atom, "--domain", domainDir)
	m := mirrorHashLine.FindStringSubmatch(shown)
	if m == nil {
		t.Fatalf("show printed no pair hash:\n%s", shown)
	}
	output(mirrorCommand, "record", atom, "--domain", domainDir, "--pair-hash", m[1], "--verdict", "mismatch",
		"--reviewer-kind", "llm", "--reviewer", "agent", "--rationale", "the phrase names a language the code refuses", "--today", "2026-12-15")
	todo = output(mirrorCommand, "todo", "--domain", domainDir)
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

	asJSON := output(mirrorCommand, "todo", "--domain", domainDir, "--json")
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
// into a fixture copy, which strips the atom requirements by default, and
// turns rule cases on: a rule atom loads only with them. The other requirements
// lose their linked tests, which would compile most of the engine for a test
// about something else.
func restoreSelfRequirement(t *testing.T, domainDir, id string) {
	t.Helper()
	mp := filepath.Join(domainDir, "manifest.json")
	raw, err := os.ReadFile(mp)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("decode %s: %v", mp, err)
	}
	manifest["conformance"] = map[string]any{"rule_cases": true}
	if raw, err = json.MarshalIndent(manifest, "", "  "); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mp, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	real, err := loader.LoadGraph(selfDomainGraph)
	if err != nil {
		t.Fatalf("load %s: %v", selfDomainGraph, err)
	}
	gp := filepath.Join(domainDir, "graph.json")
	g, err := loader.LoadGraph(gp)
	if err != nil {
		t.Fatalf("load %s: %v", gp, err)
	}
	g.Requirements = slices.DeleteFunc(g.Requirements, func(r ontology.Requirement) bool { return r.ID == id })
	for i := range g.Requirements {
		g.Requirements[i].VerifiedBy = nil
	}
	found := false
	for _, r := range real.Requirements {
		if r.ID == id {
			r.ClaimTexts = nil // the copy declares no languages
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

// TestReadingLinesInTodoAndBand proves, in process and without a domain,
// what mirror todo and the what-now band say for each kind of owed reading:
// unread and stale atoms, questions for the analyst and pairs that cannot be
// fingerprinted, each named by its id; and that nothing owed shows no band.
func TestReadingLinesInTodoAndBand(t *testing.T) {
	if band := readingBand(mirror.Survey{Atoms: 2, Current: 2}, "domains/d"); band != "" {
		t.Errorf("nothing owed shows no band, got:\n%s", band)
	}
	owed := mirror.Survey{Atoms: 5, Current: 1,
		Unread:     []string{"R-free"},
		Stale:      []string{"R-heavy"},
		Questions:  []mirror.Question{{RequirementID: "R-express", Verdict: "mismatch", Note: "the phrase names a fee the code never adds"}},
		Unreadable: []mirror.Question{{RequirementID: "R-lost", Note: "implemented_by names no symbol"}},
	}
	out := formatMirrorTodo(owed)
	for _, want := range []string{
		"mirror: 5 atom(s); 1 unread, 1 stale, 1 to ask the analyst, 1 read and current\n",
		"unread — read each with `hotam mirror show <id>`, then record what you found with `hotam mirror record`:\n  R-free\n",
		"stale — the phrase, the code or the test changed after the reading; read it again:\n  R-heavy\n",
		"ask the analyst — the reading found the phrase and the code apart; never fix either quietly:\n  R-express  mismatch — the phrase names a fee the code never adds\n",
		"cannot be fingerprinted — fix the link first:\n  R-lost — implemented_by names no symbol\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("todo lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "nothing to read") {
		t.Errorf("todo with owed readings must not say nothing is owed:\n%s", out)
	}
	band := readingBand(owed, "domains/d")
	for _, want := range []string{
		"[reading] 1 of 5 atom(s) unread: R-free",
		"[reading] 1 stale since read: R-heavy",
		"[reading] 1 to ask the analyst: R-express (mismatch)",
		"[reading] 1 cannot be fingerprinted: R-lost",
		"[reading] live, outside the diagnosis — `hotam mirror todo --domain domains/d`",
	} {
		if !strings.Contains(band, want) {
			t.Errorf("band lacks %q:\n%s", want, band)
		}
	}
}
