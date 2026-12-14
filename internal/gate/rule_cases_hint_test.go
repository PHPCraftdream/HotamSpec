package gate

import (
	"strings"
	"testing"
)

// A missing conformance.rule_cases is found only when sync-domain runs; the
// error must name the file and key to edit.
func TestRuleCasesErrorNamesTheManifestKey(t *testing.T) {
	index := &AtomSourceIndex{}
	_, err := index.DeriveClaims(AtomArtifact{ReqID: "R-rule", Mode: "rule", Verdict: "pass", Steps: []AtomStep{{}}})
	if err == nil {
		t.Fatal("a rule atom without conformance.rule_cases must be refused")
	}
	if !strings.Contains(err.Error(), "manifest.json") || !strings.Contains(err.Error(), "rule_cases") {
		t.Fatalf("the refusal must name manifest.json and rule_cases: %v", err)
	}
}
