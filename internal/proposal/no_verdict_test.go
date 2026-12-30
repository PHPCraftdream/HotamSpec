package proposal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Tests that write into their own module: one every time, one only once.
const writingTestsSrc = `package model

import (
	"os"
	"testing"
)

func leave(t *testing.T, name string, flags int) {
	f, err := os.OpenFile(name, flags|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("run\n")
	f.Close()
}

func TestWritesEveryTime(t *testing.T) {
	leave(t, "every.txt", os.O_APPEND)
	if _, err := NewRisk(""); err == nil {
		t.Fatal("want an error")
	}
}

func TestWritesOnce(t *testing.T) {
	leave(t, "once.txt", os.O_TRUNC)
	if _, err := NewRisk(""); err == nil {
		t.Fatal("want an error")
	}
}
`

// A proposal is written only when the checks reached a verdict on the graph both
// before and after it. The same refusal on both sides is not old debt.
func TestProposalWithoutAVerdictIsNotWritten(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	t.Parallel()
	const (
		steady  = "spec/model/risk_test.go:TestNewRisk_RejectsMissingOwner"
		restive = "spec/model/writing_test.go:TestWritesEveryTime"
		settles = "spec/model/writing_test.go:TestWritesOnce"
	)
	unrelated := ProposedStakeholder{ID: "newcomer", Name: "Newcomer", Domain: "x", Why: "unrelated to the tests"}
	relink := func(test string) Proposal {
		return ProposedRequirement{ID: "R-1", Claim: "claim R-1", Owner: "sa", Status: ontology.StatusSETTLED, VerifiedBy: []string{test}}
	}
	for name, c := range map[string]struct {
		linked   string
		proposal Proposal
		written  bool
	}{
		"no verdict before and after": {restive, unrelated, false},
		"no verdict before only":      {restive, relink(steady), false},
		"no verdict after only":       {steady, relink(restive), false},
		"changed once, then settled":  {settles, unrelated, true},
		"steady":                      {steady, unrelated, true},
	} {
		for way, apply := range map[string]func(path string) (Baseline, error){
			"one": func(path string) (Baseline, error) { return ApplyWithBaseline(nil, path, today, c.proposal) },
			"batch": func(path string) (Baseline, error) {
				return ApplyBatchWithBaseline(nil, path, today, []Proposal{c.proposal}, nil, nil)
			},
		} {
			t.Run(name+"/"+way, func(t *testing.T) {
				t.Parallel()
				g := baseGraph()
				g.Requirements[0].ImplementedBy = []string{"spec/model/risk.go:NewRisk"}
				g.Requirements[0].VerifiedBy = []string{c.linked}
				path := writeTempGraph(t, g)
				dir := filepath.Dir(path)
				writeAuthoredSpecFixtures(t, dir)
				if err := os.WriteFile(filepath.Join(dir, "spec", "model", "writing_test.go"), []byte(writingTestsSrc), 0o644); err != nil {
					t.Fatal(err)
				}
				graph, lock := readFile(t, path), readFile(t, filepath.Join(dir, "graph.lock"))
				_, err := apply(path)
				if c.written != (err == nil) || err != nil && !strings.Contains(err.Error(), "reached no verdict") {
					t.Errorf("error = %v, want written=%t", err, c.written)
				}
				same := readFile(t, path) == graph && readFile(t, filepath.Join(dir, "graph.lock")) == lock
				if same == c.written {
					t.Errorf("graph.json and graph.lock unchanged = %t, want written=%t", same, c.written)
				}
			})
		}
	}
}
