package repohygiene

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/proposal"
)

var proposalKinds = []string{
	proposal.KindRequirement, proposal.KindConflictTransition, proposal.KindRejection,
	proposal.KindConflict, proposal.KindOperatorBudget, proposal.KindAxis,
	proposal.KindStakeholder, proposal.KindAssumption, proposal.KindAssumptionTransition,
	proposal.KindConflictMemberUpdate, proposal.KindEntityType, proposal.KindReviewMark,
	proposal.KindProcess, proposal.KindGateSignoffBatch, proposal.KindAssumptionRewrite,
	proposal.KindGoal, proposal.KindEntityInstance,
}

// isProposalJSON reports whether data is a proposal object or a list holding one.
func isProposalJSON(data []byte) bool {
	type head struct {
		Kind string `json:"kind"`
	}
	var one head
	if json.Unmarshal(data, &one) == nil {
		return slices.Contains(proposalKinds, one.Kind)
	}
	var many []head
	return json.Unmarshal(data, &many) == nil &&
		slices.ContainsFunc(many, func(h head) bool { return slices.Contains(proposalKinds, h.Kind) })
}

// underProposals reports whether path is in proposals/ or domains/<name>/proposals/.
func underProposals(path string) bool {
	parts := strings.Split(path, "/")
	return (len(parts) > 1 && parts[0] == "proposals") ||
		(len(parts) > 3 && parts[0] == "domains" && parts[2] == "proposals")
}

// Test data and documentation may hold sample proposals.
func proposalSample(path string) bool {
	return strings.HasPrefix(path, "docs/") ||
		slices.ContainsFunc(strings.Split(path, "/"), func(part string) bool { return part == "testdata" || part == "fixtures" })
}

func TestProposalFilesLiveUnderProposals(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	out, err := exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.json").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	found := 0
	for _, name := range bytes.Split(out, []byte{0}) {
		path := string(name)
		if path == "" || proposalSample(path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if os.IsNotExist(err) {
			continue // deleted but not yet staged
		}
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if !isProposalJSON(data) {
			continue
		}
		found++
		if !underProposals(path) {
			t.Errorf("%s: proposal file outside proposals/ (R-presented-pending-decision-type)", path)
		}
	}
	if found == 0 {
		t.Fatal("found no proposal file: the check is vacuous")
	}
}
