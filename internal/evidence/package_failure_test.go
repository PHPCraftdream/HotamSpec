package evidence

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// A red TestMain leaves every test "pass"; the report must not repeat that.
func TestRedTestMainLeavesNoPass(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := t.TempDir()
	for name, content := range map[string]string{
		"spec/go.mod": "module example.com/redmain\n\ngo 1.22\n",
		"spec/model/a_test.go": `package model

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	m.Run()
	os.Exit(3)
}

func TestOK(t *testing.T) {}
`,
	} {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	report, err := Collect(&ontology.Graph{DomainDir: root, Requirements: []ontology.Requirement{{
		ID: "R-x", Status: ontology.StatusSETTLED, VerifiedBy: []string{"spec/model/a_test.go:TestOK"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	tests := report.Requirements[0].Tests
	if len(tests) != 1 || tests[0].Verdict != VerdictUnverified || tests[0].Problem == "" {
		t.Fatalf("tests = %+v, want unverified with the package failure", tests)
	}
	for _, finding := range report.Findings {
		if finding.Kind == FindingExecutionUnavailable {
			return
		}
	}
	t.Fatalf("findings = %+v, want execution_unavailable", report.Findings)
}
