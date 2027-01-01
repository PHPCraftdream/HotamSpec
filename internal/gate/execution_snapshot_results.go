package gate

import (
	"fmt"
	"iter"
	"maps"
	"os"
	"os/exec"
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
	if index := recorded.usableIndex(); index != nil {
		return index.verdicts[test].verdict()
	}
	var all outcome
	for _, verdict := range recorded.TestVerdicts {
		if verdict.Test == test || strings.HasPrefix(verdict.Test, test+"/") {
			all.add(verdict, test)
		}
	}
	return all.verdict()
}

// outcome gathers the verdicts of a test and its subtests.
type outcome struct{ own, failed, skipped bool }

func (o *outcome) add(verdict TestVerdict, test string) {
	o.own = o.own || verdict.Test == test
	switch verdict.Verdict {
	case "pass":
	case "skip":
		o.skipped = true
	default:
		o.failed = true
	}
}

func (o outcome) verdict() string {
	switch {
	case o.failed:
		return "fail"
	case o.skipped:
		return "skip"
	case o.own:
		return "pass"
	}
	return ""
}

// resultIndex answers for each test of a run without going through all of them: the
// checks ask about every atom of a package, and a package may hold a thousand.
type resultIndex struct {
	verdicts  map[string]outcome
	artifacts map[string][]int // positions in Artifacts, in order

	// The slices it was made of. A caller may put others into its copy of the result.
	ofVerdicts  *TestVerdict
	ofArtifacts *RecordedArtifact
	nVerdicts   int
	nArtifacts  int
}

// indexed returns the result with an index of what it holds now.
func (recorded RecordingResult) indexed() RecordingResult {
	index := &resultIndex{verdicts: map[string]outcome{}, artifacts: map[string][]int{}}
	index.ofVerdicts, index.nVerdicts, index.ofArtifacts, index.nArtifacts = recorded.identity()
	for _, verdict := range recorded.TestVerdicts {
		for test := range withParents(verdict.Test) {
			all := index.verdicts[test]
			all.add(verdict, test)
			index.verdicts[test] = all
		}
	}
	for i, artifact := range recorded.Artifacts {
		if name, ok := artifact.TestName(); ok {
			for test := range withParents(name) {
				index.artifacts[test] = append(index.artifacts[test], i)
			}
		}
	}
	recorded.index = index
	return recorded
}

func (recorded RecordingResult) identity() (verdict *TestVerdict, verdicts int, artifact *RecordedArtifact, artifacts int) {
	if len(recorded.TestVerdicts) > 0 {
		verdict = &recorded.TestVerdicts[0]
	}
	if len(recorded.Artifacts) > 0 {
		artifact = &recorded.Artifacts[0]
	}
	return verdict, len(recorded.TestVerdicts), artifact, len(recorded.Artifacts)
}

func (recorded RecordingResult) usableIndex() *resultIndex {
	index := recorded.index
	if index == nil {
		return nil
	}
	verdict, verdicts, artifact, artifacts := recorded.identity()
	if index.ofVerdicts != verdict || index.nVerdicts != verdicts || index.ofArtifacts != artifact || index.nArtifacts != artifacts {
		return nil
	}
	return index
}

// withParents yields a/b/c, a/b and a.
func withParents(test string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for yield(test) {
			i := strings.LastIndexByte(test, '/')
			if i < 0 {
				return
			}
			test = test[:i]
		}
	}
}

// packageFailure reports a non-zero exit that no test verdict explains (TestMain, a
// crash outside any test); nil when some test failed and the exit is the one a failed
// test gives: 1, or 2 after a panic.
func packageFailure(exit error, verdicts []TestVerdict, output string) error {
	var status *exec.ExitError
	code := 0
	if isExitError(exit, &status) {
		code = status.ExitCode()
	}
	if slices.ContainsFunc(verdicts, func(verdict TestVerdict) bool { return verdict.Verdict == "fail" }) {
		if code == 1 || code == 2 && (strings.HasPrefix(output, "panic: ") || strings.Contains(output, "\npanic: ")) {
			return nil
		}
		return fmt.Errorf("test package ended otherwise than by its failed tests (TestMain, a crash?): %w", exit)
	}
	return fmt.Errorf("test package failed although no test did (TestMain, a crash?): %w", exit)
}
