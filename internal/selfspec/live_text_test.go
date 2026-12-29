package selfspec

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

// Text decoded with the wrong code page: "â€”" for a dash, "Ã©" for "é".
var mojibake = regexp.MustCompile("\u00e2\u20ac|\u00c3[\u0080-\u00bf]")

// A concrete repository file; patterns with <name>, * or {a,b} are not matched.
var claimPath = regexp.MustCompile(`(?:^|[^\w/<>.*{}-])((?:docs|internal|cmd|framework|proposals|scripts)/[\w./-]+\.(?:md|go|json|py))\b`)

// Names of the Python prototype that no longer exist anywhere.
var retiredNames = []string{"build_graph", "TensionGraph", "spec/content", "what_now", "gen_spec", "Python expression"}

func staleClaimText(claim string, exists func(string) bool) []string {
	var out []string
	if m := mojibake.FindString(claim); m != "" {
		out = append(out, "broken encoding "+m)
	}
	for _, name := range retiredNames {
		if strings.Contains(claim, name) {
			out = append(out, "retired name "+name)
		}
	}
	for _, m := range claimPath.FindAllStringSubmatch(claim, -1) {
		if !exists(m[1]) {
			out = append(out, "missing file "+m[1])
		}
	}
	return out
}

func TestLiveClaimsDescribeThisRepository(t *testing.T) {
	root, ok := paths.ProjectRoot()
	if !ok {
		t.Fatal("project root not found")
	}
	exists := func(p string) bool {
		for _, base := range []string{root, filepath.Join(root, "domains", "hotam-spec-self")} {
			if _, err := os.Stat(filepath.Join(base, filepath.FromSlash(p))); err == nil {
				return true
			}
		}
		return false
	}
	for _, r := range Requirements.All() {
		if r.Status == ontology.StatusREJECTED {
			continue
		}
		texts := map[string]string{"": r.Claim}
		if len(r.ClaimTexts) > 0 {
			texts = r.ClaimTexts
		}
		for language, text := range texts {
			for _, problem := range staleClaimText(text, exists) {
				t.Errorf("%s %s: %s", r.ID, language, problem)
			}
		}
		if m := mojibake.FindString(r.Why); m != "" {
			t.Errorf("%s: why has broken encoding %q", r.ID, m)
		}
	}
}

func TestStaleClaimTextFindsEachProblem(t *testing.T) {
	none := func(string) bool { return false }
	for _, claim := range []string{
		"well-formed \u00e2\u20ac\u201d always",
		"declared in build_graph()",
		"written to docs/gen/GLOSSARY.md",
	} {
		if got := staleClaimText(claim, none); len(got) != 1 {
			t.Errorf("staleClaimText(%q) = %v, want one problem", claim, got)
		}
	}
	if got := staleClaimText("each docs/gen/<name>.md is generated", none); len(got) != 0 {
		t.Errorf("a path pattern was reported: %v", got)
	}
}
