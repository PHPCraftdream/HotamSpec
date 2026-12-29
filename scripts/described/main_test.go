package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const sample = "**2 of 3 requirements with a linked test record a scenario or examples; 1 do not.**\n" +
	"| id | implemented_by | verified_by | claim |\n" +
	"| `R-atom` | `a.go:A.B` — resolves | `a_test.go:TestA` — resolves · scenario | text |\n" +
	"| `R-story` | `b.go:B` — resolves | `b_test.go:TestB` — resolves · scenario | text |\n" +
	"| `R-plain` | `c.go:C` — resolves | `c_test.go:TestC` — resolves | a scenario in the text |\n"

func TestDescribedReadsOnlyRecordingRows(t *testing.T) {
	if got, err := described(sample); err != nil || !slices.Equal(got, []string{"R-atom", "R-story"}) {
		t.Errorf("described = %v, %v", got, err)
	}
}

func TestDescribedRefusesARowItCannotRead(t *testing.T) {
	for _, line := range []string{
		"| R-bare | `a.go:A` | `a_test.go:T` · scenario | text |",
		"| `R-Upper` | `a.go:A` | `a_test.go:T` · scenario | text |",
		"| `R-uncounted` | `a.go:A` | `a_test.go:T` · scenario | text |",
	} {
		if got, err := described(sample + line + "\n"); err == nil {
			t.Errorf("%s: described = %v, want an error", line, got)
		}
	}
}

func TestLostDescriptions(t *testing.T) {
	was := []string{"R-atom", "R-story"}
	for name, c := range map[string]struct{ is, accepted, want []string }{
		"nothing lost, one gained":        {[]string{"R-atom", "R-story", "R-new"}, nil, nil},
		"one lost while another is found": {[]string{"R-story", "R-new"}, nil, []string{"R-atom"}},
		"rejected or given up":            {[]string{"R-story"}, []string{"R-atom"}, nil},
	} {
		if got := lostDescriptions(was, c.is, c.accepted); !slices.Equal(got, c.want) {
			t.Errorf("%s: lost %v, want %v", name, got, c.want)
		}
	}
}

func TestOnlyANewLineWithAReasonGivesUpADescription(t *testing.T) {
	const line = "- No longer described by executed code: `R-atom` — no code decides it.\n"
	const before = "## [Unreleased]\n- `R-atom` changed.\n"
	for name, c := range map[string]struct {
		before, now string
		want        []string
	}{
		"added by this change":       {before, before + line, []string{"R-atom"}},
		"an older line":              {before + line, before + line, nil},
		"an older line, moved":       {before + line, line + before, nil},
		"an older mention":           {before, before, nil},
		"a new mention, no decision": {before, before + "- `R-atom` reads better.\n", nil},
		"no reason":                  {before, before + "- No longer described by executed code: `R-atom` —\n", nil},
		"a longer id":                {before, before + strings.Replace(line, "R-atom", "R-atom-two", 1), []string{"R-atom-two"}},
	} {
		if got := retired(c.before, c.now); !slices.Equal(got, c.want) {
			t.Errorf("%s: retired %v, want %v", name, got, c.want)
		}
	}
}

// The real documents are in the format the comparison reads.
func TestRealCoverageIsReadable(t *testing.T) {
	text, err := os.ReadFile("../../" + coverage)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := described(string(text)); err != nil || len(got) < 100 {
		t.Errorf("read %d described requirements from %s: %v", len(got), coverage, err)
	}
}
