package gate

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Coverage instrumentation is the union of the authored implementation targets
// applicable to each recorded test package, from the same fresh execution.
func snapshotCoverageFiles(g *ontology.Graph) map[string][]string {
	byPackage := make(map[string]map[string]bool)
	for _, requirement := range g.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, reference := range specTestReferences(requirement) {
			file, _, ok := ParseFileColonSymbol(strings.TrimSpace(reference))
			if !ok {
				continue
			}
			dir := filepath.ToSlash(filepath.Dir(filepath.FromSlash(file)))
			if byPackage[dir] == nil {
				byPackage[dir] = make(map[string]bool)
			}
			for _, implemented := range requirement.ImplementedBy {
				file, _, ok := ParseFileColonSymbol(strings.TrimSpace(implemented))
				if ok {
					byPackage[dir][file] = true
				}
			}
		}
	}
	files := make(map[string][]string, len(byPackage))
	for dir, targets := range byPackage {
		for file := range targets {
			files[dir] = append(files[dir], file)
		}
		sort.Strings(files[dir])
	}
	return files
}

// ForTest projects an individual terminal test/subtest verdict. Package-level
// failure must not erase passing siblings or invent a result for an absent test.
func (recorded RecordingResult) ForTest(test string) TestRunResult {
	result := recorded.TestRunResult
	result.Err = recorded.PackageErr()
	if result.Err != nil || result.CompileFailed || result.Skipped {
		return result
	}
	verdict := recorded.Verdict(test)
	result.Passed = verdict == "pass"
	if verdict == "" {
		result.Err = fmt.Errorf("test %q has no terminal verdict in the executed package", test)
	}
	return result
}

// PackageErr is the run's error without the aggregate of verdict gaps: that one
// describes the tests that have them, each judged by its own verdict.
func (recorded RecordingResult) PackageErr() error {
	if recorded.VerdictGaps != nil && recorded.Err == recorded.VerdictGaps {
		return nil
	}
	return recorded.Err
}

// reportedVerdicts drops a "fail" the testing framework never printed: after a
// crash test2json may pin it on whichever test happened to be running.
func reportedVerdicts(verdicts []TestVerdict, output string) []TestVerdict {
	kept := verdicts[:0]
	for _, verdict := range verdicts {
		if verdict.Verdict != "fail" || strings.Contains(output, "--- FAIL: "+verdict.Test+" (") {
			kept = append(kept, verdict)
		}
	}
	return kept
}

// Verdict is test's own outcome: "fail" or "skip" if it or a subtest did,
// "pass" only when test itself passed, "" when it has no verdict.
func (recorded RecordingResult) Verdict(test string) string {
	own, failed, skipped := false, false, false
	for _, verdict := range recorded.TestVerdicts {
		if verdict.Test != test && !strings.HasPrefix(verdict.Test, test+"/") {
			continue
		}
		own = own || verdict.Test == test
		switch verdict.Verdict {
		case "pass":
		case "skip":
			skipped = true
		default:
			failed = true
		}
	}
	switch {
	case failed:
		return "fail"
	case skipped:
		return "skip"
	case own:
		return "pass"
	}
	return ""
}

// packageFailure reports a non-zero exit that no test verdict explains
// (TestMain, a crash outside any test); nil when some test failed.
func packageFailure(exit error, verdicts []TestVerdict) error {
	for _, verdict := range verdicts {
		if verdict.Verdict == "fail" {
			return nil
		}
	}
	return fmt.Errorf("test package failed although no test did (TestMain, a crash?): %w", exit)
}
