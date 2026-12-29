package main

import (
	"os"
	"slices"
	"testing"
)

const sample = "| id | implemented_by | verified_by | claim |\n" +
	"| `R-atom` | `a.go:A.B` — resolves | `a_test.go:TestA` — resolves · scenario | text |\n" +
	"| `R-story` | `b.go:B` — resolves | `b_test.go:TestB` — resolves · scenario | text |\n" +
	"| `R-plain` | `c.go:C` — resolves | `c_test.go:TestC` — resolves | a scenario in the text |\n"

func TestDescribedReadsOnlyRecordingRows(t *testing.T) {
	if got := described(sample); !slices.Equal(got, []string{"R-atom", "R-story"}) {
		t.Errorf("described = %v", got)
	}
}

func TestLostDescriptions(t *testing.T) {
	was := []string{"R-atom", "R-story"}
	for name, c := range map[string]struct {
		is, rejected []string
		notes        string
		want         []string
	}{
		"nothing lost, one gained":        {[]string{"R-atom", "R-story", "R-new"}, nil, "", nil},
		"one lost while another is found": {[]string{"R-story", "R-new"}, nil, "", []string{"R-atom"}},
		"rejected":                        {[]string{"R-story"}, []string{"R-atom"}, "", nil},
		"named in the changelog":          {[]string{"R-story"}, nil, "- `R-atom` is prose again: no code decides it.", nil},
		"only a longer id is named":       {[]string{"R-story"}, nil, "- `R-atom-two` changed.", []string{"R-atom"}},
	} {
		if got := lostDescriptions(was, c.is, c.rejected, c.notes); !slices.Equal(got, c.want) {
			t.Errorf("%s: lost %v, want %v", name, got, c.want)
		}
	}
}

func TestUnreleasedEndsAtTheNextVersion(t *testing.T) {
	if got := unreleased("# Changelog\n\n## [Unreleased]\n- R-a\n## [0.1.0]\n- R-b\n"); got != "\n- R-a" {
		t.Errorf("unreleased = %q", got)
	}
}

// The real documents are in the format the comparison reads.
func TestRealCoverageIsReadable(t *testing.T) {
	text, err := os.ReadFile("../../" + coverage)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(described(string(text))); got < 100 {
		t.Errorf("read %d described requirements from %s", got, coverage)
	}
}
