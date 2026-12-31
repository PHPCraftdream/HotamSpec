package gate

import (
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// A test of another platform exists for the audit of links and is not selected.
func TestScanTakesOnlyTestsThatRunHere(t *testing.T) {
	t.Parallel()
	other := map[bool]string{true: "linux", false: "windows"}[runtime.GOOS == "windows"]
	const body = "package p\n\nimport \"testing\"\n\n"
	root := t.TempDir()
	rewrite(t, filepath.Join(root, "a_test.go"), body+"func TestHere(t *testing.T) {}\nfunc Testify(t *testing.T) {}\nfunc TestMain(m *testing.M) {}\nfunc TestHelper() {}\n")
	rewrite(t, filepath.Join(root, "a_"+other+"_test.go"), body+"func TestThere(t *testing.T) {}\n")
	rewrite(t, filepath.Join(root, "b_test.go"), "//go:build "+other+"\n\n"+body+"func TestTagged(t *testing.T) {}\n")
	names := func(take func(string) bool) []string {
		set := map[string]struct{}{}
		if err := walkTestFuncs(root, set, sessionForTest(t), take); err != nil {
			t.Fatal(err)
		}
		return keysSorted(set)
	}
	if got, want := names(runsHere), []string{"TestHere"}; !slices.Equal(got, want) {
		t.Errorf("runs here: %v, want %v", got, want)
	}
	if got, want := names(func(string) bool { return true }), []string{"TestHere", "TestTagged", "TestThere"}; !slices.Equal(got, want) {
		t.Errorf("exist: %v, want %v", got, want)
	}
}

func TestSelectTier1_CountsEachTestOnce(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{{ID: "R-one", EnforcedBy: []string{alwaysRun[0]}}}}
	got := SelectTier1("R-one", g)
	want := "to " + strconv.Itoa(len(alwaysRun)) + " Go test function(s), including " + strconv.Itoa(len(alwaysRun)) + " that always run"
	if !got.Confident || len(got.NodeIDs) != len(alwaysRun) || !strings.Contains(got.Reason, want) {
		t.Errorf("%+v, want %q", got, want)
	}
	onWindows := &ontology.Graph{Requirements: []ontology.Requirement{{ID: "R-windows", EnforcedBy: []string{"TestCompileCacheCleanupRetainsLockedDirectoryAndRetries"}}}}
	if got := SelectTier1("R-windows", onWindows); got.Confident != (runtime.GOOS == "windows") {
		t.Errorf("confident on %s: %+v", runtime.GOOS, got)
	}
}
