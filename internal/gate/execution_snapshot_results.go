package gate

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// LinkedCoverage tells, for a linked test's file, the code its package is
// measured over: every implemented_by file the graph links to a test of that
// package. The shared snapshot and a single run then use the same binary. A file
// that does not exist is left out: it is its own violation, not its neighbours'.
func LinkedCoverage(g *ontology.Graph) func(testFile string) []string {
	root := SpecRootForGraph(g)
	directory := func(file string) string { return filepath.ToSlash(filepath.Dir(filepath.FromSlash(file))) }
	byPackage := make(map[string]map[string]bool)
	for _, requirement := range g.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		var targets []string
		for _, implemented := range requirement.ImplementedBy {
			file, _, ok := ParseFileColonSymbol(strings.TrimSpace(implemented))
			if !ok {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(file))); err == nil {
				targets = append(targets, file)
			}
		}
		for _, reference := range specTestReferences(requirement) {
			file, _, ok := ParseFileColonSymbol(strings.TrimSpace(reference))
			if !ok {
				continue
			}
			dir := directory(file)
			if byPackage[dir] == nil {
				byPackage[dir] = make(map[string]bool)
			}
			for _, target := range targets {
				byPackage[dir][target] = true
			}
		}
	}
	files := make(map[string][]string, len(byPackage))
	for dir, targets := range byPackage {
		files[dir] = slices.Sorted(maps.Keys(targets))
	}
	return func(testFile string) []string {
		own := files[directory(testFile)]
		if len(own) == 0 && g.SelfExecutingAtoms {
			// An atom the graph does not know yet lives in its test's package:
			// the binary is then the one the synced graph will ask for.
			return []string{testFile}
		}
		return own
	}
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
