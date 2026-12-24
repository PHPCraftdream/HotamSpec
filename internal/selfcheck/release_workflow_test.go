package selfcheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestReleaseWorkflowGatedByCI: a tag publishes only after every CI job passed
// on the same commit, and third-party actions are pinned to a commit.
func TestReleaseWorkflowGatedByCI(t *testing.T) {
	t.Parallel()
	read := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		return strings.ReplaceAll(string(data), "\r\n", "\n")
	}
	release := read(".github/workflows/release.yml")
	for _, want := range []string{
		"\n  ci:\n    uses: ./.github/workflows/ci.yml\n",
		"\n  release:\n    needs: ci\n",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("release.yml misses %q", want)
		}
	}
	if !strings.Contains(read(ciWorkflowPath), "\n  workflow_call:") {
		t.Errorf("%s cannot be called by release.yml", ciWorkflowPath)
	}
	pinned := regexp.MustCompile(`@[0-9a-f]{40}$`)
	for _, m := range regexp.MustCompile(`uses:\s*(\S+)`).FindAllStringSubmatch(release, -1) {
		action := m[1]
		if strings.HasPrefix(action, "./") || strings.HasPrefix(action, "actions/") {
			continue
		}
		if !pinned.MatchString(action) {
			t.Errorf("third-party action %q is not pinned to a commit SHA", action)
		}
	}
}
