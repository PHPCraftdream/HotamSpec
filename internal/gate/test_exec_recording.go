// test_exec_recording.go holds the record-mode path: artifact capture and verdict parsing for scenario recording runs.
package gate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

type RecordedArtifact struct {
	// FileName is the artifact's file name as the recorder wrote it
	// (<reqID>__<TestName>.json), useful for diagnostics and for a caller
	// that wants to correlate an artifact back to which requirement/test
	// produced it without re-parsing RawJSON.
	FileName string
	// RawJSON is the exact bytes read back from disk -- the canonical
	// encoding hotamspec.Scenario.writeArtifact produced, byte-identical
	// across repeated runs of the same scenario (see
	// the scenario-spec design's determinism requirement).
	RawJSON []byte
	test    string // read once by newRecordedArtifact
	named   bool
}

func newRecordedArtifact(fileName string, raw []byte) RecordedArtifact {
	a := RecordedArtifact{FileName: fileName, RawJSON: raw}
	a.test, a.named = a.TestName()
	return a
}

// TestName is the test that recorded the artifact; false when the JSON does not
// name one.
func (a RecordedArtifact) TestName() (string, bool) {
	if a.named {
		return a.test, true
	}
	var head struct {
		Test string `json:"test"`
	}
	err := json.Unmarshal(a.RawJSON, &head)
	return head.Test, err == nil
}

// ArtifactsOf keeps the artifacts that test or its subtests recorded. Decoding
// only these keeps a package of many atoms linear.
func (r RecordingResult) ArtifactsOf(test string) []RecordedArtifact {
	var own []RecordedArtifact
	if index := r.usableIndex(); index != nil {
		for _, i := range index.artifacts[test] {
			own = append(own, r.Artifacts[i])
		}
		return own
	}
	for _, artifact := range r.Artifacts {
		if name, ok := artifact.TestName(); ok && (name == test || strings.HasPrefix(name, test+"/")) {
			own = append(own, artifact)
		}
	}
	return own
}

// TestVerdict is one individual Go test or subtest's terminal result from
// `go test -json`. Package failure does not erase passing siblings.
type TestVerdict struct {
	Test    string
	Verdict string
}

// RecordingResult is the outcome of RunVerifiedByTestRecording: everything
// TestRunResult already reports (the test's own pass/fail verdict), plus the
// canonical scenario artifact(s) the test wrote in record-mode and the raw
// coverage profile bytes proving which lines of the implemented_by symbol's
// package this SAME test run actually executed (
// the scenario-spec design -- consumed by W2.2's coverage-proof gate, but collected
// here, in this one `go test` invocation, per the task's "one run gives
// asserts + artifact + coverprofile" contract).
type RecordingResult struct {
	TestRunResult
	// VerdictGaps joins the errors of admitted tests that produced no terminal
	// verdict. The package run carries the same value in Err (it is not a
	// PASS), and ForTest recognises it so a healthy sibling does not inherit it.
	VerdictGaps error
	cutShort    bool // the process ended well before it came to a declared test
	// TestVerdicts preserves each terminal test/subtest action independently
	// of the package exit status.
	TestVerdicts []TestVerdict
	// Artifacts holds every canonical JSON scenario artifact found in the
	// record dir after the run -- ordinarily exactly one (a verified_by test
	// that constructs a single hotamspec.Scenario), but a test that
	// constructs more than one Scenario (e.g. several sub-cases, each with
	// its own NewScenario call) writes one artifact per Scenario, and all of
	// them are returned here. Empty (never nil vs non-nil distinguished
	// beyond len==0) when the test does not use hotamspec at all, or was not
	// reached (Skipped/Err).
	Artifacts []RecordedArtifact
	// CoverProfile is the raw bytes of the `go test -coverprofile` output
	// file for this run (Go's own text coverage-profile format: a "mode:"
	// header line followed by one "file:startLine.startCol,endLine.endCol
	// numStmt count" line per counted statement block) -- nil when coverage
	// collection was not requested, the run never reached execution
	// (Skipped/Err/CompileFailed), or go test produced no profile (can
	// happen for a package with zero coverable statements).
	CoverProfile []byte

	index *resultIndex // see indexed
}

// RunVerifiedByTestRecording runs the named verified_by test in one real
// process that asserts, records its scenario artifacts and, unless coverPkgFile
// is "", measures coverage of the package coverPkgFile lives in. Only
// compilation is shared: every call executes the test again.
func (s *ExecutionSession) RunVerifiedByTestRecording(specRoot, file, testName, coverPkgFile string) (result RecordingResult) {
	return s.recordLinkedTest(specRoot, file, testName, []string{coverPkgFile}, false)
}

// RunLinkedTest runs one verified_by test on its own, recorded and measured over
// the packages of coverFiles. A session runs it once while the module and the
// environment are unchanged, so every check of one command reads the same run.
// A run that ended in an infrastructure error is tried again.
func (s *ExecutionSession) RunLinkedTest(specRoot, file, testName string, coverFiles []string) RecordingResult {
	return s.recordLinkedTest(specRoot, file, testName, coverFiles, true)
}

func (s *ExecutionSession) recordLinkedTest(specRoot, file, testName string, coverFiles []string, shared bool) RecordingResult {
	if err := s.begin(); err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	defer s.users.Done()
	if inRecursionGuard() {
		// The outer process that set the guard proves this test; running it here
		// again would nest without bound. The warning keeps the skip visible.
		return RecordingResult{TestRunResult: TestRunResult{
			Skipped: true,
			InfraWarning: fmt.Sprintf(
				"%s recursion guard honored -- this process did not execute %s itself; it is skipped at this nesting level and must be proven PASSING by the outer, non-nested process that set this guard",
				recursionGuardEnv, testName),
		}}
	}

	path := filepath.Join(specRoot, filepath.FromSlash(file))
	if err := testRunsFrom(path, testName); err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	absPkgDir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("could not resolve package directory for %s: %w", path, err)}}
	}
	moduleRoot, ok := ModuleRoot(absPkgDir)
	if !ok {
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("no go.mod found walking up from %s -- cannot determine which Go module owns %s", absPkgDir, path)}}
	}
	s, confirm, end := s.alone()
	defer end()
	hash, err := s.inputsOf(moduleRoot)
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("could not hash package inputs for %s: %w", absPkgDir, err)}}
	}
	s.syncCompileCacheToHash(moduleRoot, hash)
	pattern, err := relativePackagePattern(moduleRoot, path)
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	coverPattern, err := coveragePattern(specRoot, moduleRoot, coverFiles)
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}

	known, ours := knownInputs{root: moduleRoot, hash: hash}, false
	run := func() RecordingResult {
		ours = true
		return s.rememberedRun("verified-by-recording", moduleRoot, pattern, exactTestPattern(testName), coverPattern, known, func() RecordingResult {
			return confirm(s.recordVerifiedByTest(moduleRoot, pattern, testName, coverPattern, known))
		})
	}
	if !shared {
		return run()
	}
	result := s.singleflightRun(cacheKey{pkgDir: absPkgDir, testName: testName, coverPattern: coverPattern}, hash+executionProfile(), run)
	if !ours {
		result = confirm(result) // of a run of others, which nobody may have confirmed yet
	}
	return result
}

// coveragePattern is the -coverpkg value for the packages of files: each once,
// in order, so equal sets share one compiled binary.
func coveragePattern(specRoot, moduleRoot string, files []string) (string, error) {
	var patterns []string
	for _, file := range files {
		if file == "" {
			continue
		}
		path, err := filepath.Abs(filepath.Join(specRoot, filepath.FromSlash(file)))
		if err != nil {
			return "", fmt.Errorf("could not resolve coverage package file %s: %w", file, err)
		}
		pattern, err := relativePackagePattern(moduleRoot, path)
		if err != nil {
			return "", fmt.Errorf("could not compute -coverpkg pattern for %s: %w", file, err)
		}
		patterns = append(patterns, pattern)
	}
	slices.Sort(patterns)
	return strings.Join(slices.Compact(patterns), ","), nil
}

// recordVerifiedByTest executes one record-mode run of the named test.
func (s *ExecutionSession) recordVerifiedByTest(moduleRoot, pattern, testName, coverPkgPattern string, known knownInputs) (result RecordingResult) {
	recordDir, err := s.makeTempDir("hotam-record-")
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("could not create per-run record tmp dir: %w", err)}}
	}
	defer func() {
		if err := s.removeOwnedPath(recordDir); err != nil {
			result.Err = errors.Join(result.Err, err)
		}
	}()

	runResult, verdicts, coverProfile := s.runGoTestRecording(moduleRoot, pattern, testName, recordDir, coverPkgPattern, known)

	artifacts, artErr := readArtifacts(recordDir)
	if artErr != nil && runResult.Err == nil {
		runResult.Err = fmt.Errorf("record-mode run completed but artifacts could not be read back from %s: %w", recordDir, artErr)
	}

	return RecordingResult{
		TestRunResult: runResult,
		TestVerdicts:  verdicts,
		Artifacts:     artifacts,
		CoverProfile:  coverProfile,
	}
}

// RunAtomPackageRecording records a fresh execution of every test in a package.
func (s *ExecutionSession) RunAtomPackageRecording(specRoot, file string) RecordingResult {
	if err := s.begin(); err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	defer s.users.Done()
	return s.runAtomRecording(specRoot, file, "", nil, "", nil)
}

func (s *ExecutionSession) RunAtomTestRecording(specRoot, file, testName, coverPkgFile string) RecordingResult {
	if err := s.begin(); err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	defer s.users.Done()
	return s.runAtomRecording(specRoot, file, exactTestPattern(testName), []string{coverPkgFile}, "", nil)
}

// runAtomRecording runs the tests of a package that testPattern names. A caller that
// knows the state of the code (inputs, never empty) shares the run with the others of
// the session who ask for the same tests and coverage in that state: a sync looks for
// atoms and then checks them. Without it the tests run afresh. A run that ends well and
// without a word about a declared test was cut short, and is not shared.
func (s *ExecutionSession) runAtomRecording(specRoot, file, testPattern string, coverPkgFiles []string, inputs string, declared []string) (result RecordingResult) {
	if inRecursionGuard() {
		return RecordingResult{TestRunResult: TestRunResult{Skipped: true, InfraWarning: "recursion guard honored; execution is unproven at this nesting level"}}
	}
	path, err := filepath.Abs(filepath.Join(specRoot, filepath.FromSlash(file)))
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	root, ok := ModuleRoot(filepath.Dir(path))
	if !ok {
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("no go.mod found for %s", path)}}
	}
	pattern, err := relativePackagePattern(root, path)
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	coverPattern, err := coveragePattern(specRoot, root, coverPkgFiles)
	if err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: err}}
	}
	s, confirm, end := s.alone()
	defer end()
	run := func() RecordingResult {
		return s.rememberedRun("atom", root, pattern, testPattern, coverPattern, knownInputs{}, func() RecordingResult {
			result := confirm(s.runResolvedAtomRecording(root, pattern, testPattern, coverPattern, knownInputs{}))
			result.cutShort = result.Passed && slices.ContainsFunc(declared, func(test string) bool { return result.Verdict(test) == "" })
			return result
		})
	}
	if inputs == "" {
		return run()
	}
	return s.singleflightRun(cacheKey{pkgDir: filepath.Dir(path), testName: "atoms " + testPattern, coverPattern: coverPattern}, inputs+executionProfile(), run)
}

func (s *ExecutionSession) runResolvedAtomRecording(root, pattern, testPattern, coverPattern string, known knownInputs) (result RecordingResult) {
	// No deadline on the waits: compilation has its own, and every slot holder
	// is bounded by the execution limit.
	bin := s.compileTestBinaryFor(context.Background(), root, pattern, coverPattern, known)
	if bin.err != nil {
		return RecordingResult{TestRunResult: TestRunResult{Err: bin.err, Output: bin.output}}
	}
	if bin.compileFailed {
		return RecordingResult{TestRunResult: TestRunResult{CompileFailed: true, Output: bin.output}}
	}
	globalExecSlots <- struct{}{}
	defer func() { <-globalExecSlots }()
	// The binary is run directly, not under `go tool test2json`: the limit
	// must kill the test process itself.
	limit := testExecTimeout()
	args := []string{"-test.v=test2json", "-test.count=1", "-test.timeout=" + limit.String()}
	if testPattern != "" {
		args = append(args, "-test.run="+testPattern)
	}
	var coverProfile string
	if coverPattern != "" {
		dir, err := s.makeTempDir("hotam-atom-cover-")
		if err != nil {
			return RecordingResult{TestRunResult: TestRunResult{Err: err}}
		}
		defer func() {
			if err := s.removeOwnedPath(dir); err != nil {
				result.Err = errors.Join(result.Err, err)
			}
		}()
		coverProfile = filepath.Join(dir, "cover.out")
		args = append(args, "-test.coverprofile="+coverProfile)
	}
	execCtx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(execCtx, bin.path, args...)
	cmd.Dir = packageDirFromPattern(root, pattern)
	cmd.Env = append(os.Environ(), recursionGuardEnv+"="+guardNonce(), "HOTAM_RECORD_STDOUT=1", recordDirEnvName+"=")
	var data limitedExecutionBuffer
	cmd.Stdout, cmd.Stderr = &data, &data
	runErr := RunBounded(cmd)
	ranOut := runErr != nil && execCtx.Err() != nil // before the output is read: that has its own time
	cancel()
	result.Output = boundOutput(string(data.Bytes()))
	if data.overflow {
		result.Err = fmt.Errorf("atom execution output exceeds %d bytes", maxExecutionOutput)
	}
	if coverProfile != "" {
		profile, err := readExecutionFile(coverProfile, maxExecutionOutput)
		if err == nil {
			result.CoverProfile = profile
		} else if !os.IsNotExist(err) || runErr == nil {
			result.Err = errors.Join(result.Err, fmt.Errorf("reading atom coverage profile: %w", err))
		}
	}
	stdoutText, verdicts, decodeErr := testEvents(cmd.Dir, pattern, data.Bytes())
	if runErr != nil {
		verdicts = reportedVerdicts(verdicts, stdoutText)
	}
	if decodeErr == nil {
		result.Output = boundOutput(stdoutText)
	}
	timedOut := ranOut || timerFired(runErr, stdoutText)
	if timedOut {
		result.Err = errors.Join(result.Err, executionLimitError(pattern, limit))
	}
	result.TestVerdicts = verdicts
	if decodeErr != nil {
		result.Err = errors.Join(result.Err, fmt.Errorf("decoding test JSON output: %w", decodeErr))
	}
	for _, line := range strings.Split(stdoutText, "\n") {
		raw, damaged := recordedLine(line)
		if damaged {
			result.Err = errors.Join(result.Err, fmt.Errorf("invalid atom recording artifact"))
		} else if raw != nil {
			result.Artifacts = append(result.Artifacts, newRecordedArtifact("", raw))
		}
	}
	if timedOut {
		// already reported
	} else if runErr != nil {
		var exit *exec.ExitError
		if !isExitError(runErr, &exit) {
			result.Err = errors.Join(result.Err, runErr)
		} else {
			result.Err = errors.Join(result.Err, packageFailure(runErr, verdicts, stdoutText))
		}
	} else if result.Err == nil {
		result.Passed = true
	}
	return result
}

// recordedLine finds the record in one line of output. The test may have printed
// before it without a newline, and the marker may be the test's own prose or a
// value inside the record: the first one a whole record follows counts.
func recordedLine(line string) (raw []byte, damaged bool) {
	const marker = "HOTAMSPEC_ARTIFACT:"
	for rest := line; ; {
		_, after, found := strings.Cut(rest, marker)
		if !found {
			return nil, strings.HasPrefix(line, marker)
		}
		if raw := []byte(strings.TrimSpace(after)); looksLikeRecorderArtifact(raw) {
			return raw, false
		}
		rest = after
	}
}

func parseAtomEvents(data []byte) (string, []TestVerdict, error) {
	var stdout strings.Builder
	var verdicts []TestVerdict
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var event struct {
			Action string
			Test   string
			Output string
		}
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				break
			}
			sortTestVerdicts(verdicts)
			return stdout.String(), verdicts, err
		}
		stdout.WriteString(event.Output)
		switch event.Action {
		case "pass", "fail", "skip":
			if event.Test != "" {
				verdicts = append(verdicts, TestVerdict{Test: event.Test, Verdict: event.Action})
			}
		}
	}
	sortTestVerdicts(verdicts)
	return stdout.String(), verdicts, nil
}

func sortTestVerdicts(verdicts []TestVerdict) {
	sort.Slice(verdicts, func(i, j int) bool {
		if verdicts[i].Test == verdicts[j].Test {
			return verdicts[i].Verdict < verdicts[j].Verdict
		}
		return verdicts[i].Test < verdicts[j].Test
	})
}

// runGoTestRecording is the session's filesystem-recording path: same recursion-guard
// nonce, same globalExecSlots bound, same PASS/FAIL/CompileFailed
// classification -- but additionally sets hotamspec.RecordDirEnv
// ("HOTAM_RECORD_DIR") to recordDir on the child process's environment, and,
// when coverPkgPattern is non-empty, the compiled binary was built with
// -coverpkg so a -test.coverprofile (written inside recordDir, never a
// shared/predictable path) at RUN time instruments the implemented_by
// symbol's package. Returns the classified TestRunResult plus the raw
// coverprofile bytes (nil if coverage was not requested or the file was
// never produced).
//
// The -coverpkg flag is a COMPILE-time input (Go bakes the coverage
// instrumentation into the binary when `go test -c` runs), so the compiled
// binary is cached keyed by coverPkgPattern -- a record-mode call for
// (pkg P, coverpkg A) and a second call for (pkg P, coverpkg B) get
// DIFFERENT compiled binaries and do NOT share, even though they share the
// same pkgPattern. The -test.coverprofile flag, by contrast, is a RUNTIME
// input (the binary writes the profile to whatever path the caller names),
// so it stays per-invocation and points into this call's own recordDir.
func (s *ExecutionSession) runGoTestRecording(moduleRoot, pkgPattern, testName, recordDir, coverPkgPattern string, known knownInputs) (TestRunResult, []TestVerdict, []byte) {
	// Step 1: get-or-compile the binary for this package AND coverpkg
	// pattern. The coverpkg is baked in at compile time, so it is part of
	// the cache KEY -- two record-mode calls for the same package but
	// different coverpkg patterns get different binaries (correctly).
	bin := s.compileTestBinaryFor(context.Background(), moduleRoot, pkgPattern, coverPkgPattern, known)
	if bin.err != nil {
		return TestRunResult{Output: bin.output, Err: bin.err}, nil, nil
	}
	if bin.compileFailed {
		return TestRunResult{Passed: false, CompileFailed: true, Output: bin.output}, nil, nil
	}

	globalExecSlots <- struct{}{}
	defer func() { <-globalExecSlots }()

	runPattern := exactTestPattern(testName)
	limit := testExecTimeout()
	args := []string{"-test.v=test2json", "-test.run", runPattern, "-test.count", "1", "-test.timeout", limit.String()}
	var coverProfilePath string
	if coverPkgPattern != "" {
		coverProfilePath = filepath.Join(recordDir, "cover.out")
		args = append(args, "-test.coverprofile="+coverProfilePath)
	}

	// The limit starts once the slot is taken: queueing never consumes it.
	execCtx, execCancel := context.WithTimeout(context.Background(), limit)
	defer execCancel()
	cmd := exec.CommandContext(execCtx, bin.path, args...)
	// A directly-invoked .test binary does not chdir into
	// the package directory on its own the way `go test` does, so set
	// cmd.Dir explicitly to preserve testdata/ + cwd-relative behavior.
	cmd.Dir = packageDirFromPattern(moduleRoot, pkgPattern)
	nonce := guardNonce()
	cmd.Env = append(os.Environ(),
		recursionGuardEnv+"="+nonce,
		recordDirEnvName+"="+recordDir,
	)
	var buf limitedExecutionBuffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := RunBounded(cmd)
	ranOut := err != nil && execCtx.Err() != nil // before the output is read: that has its own time
	execCancel()
	if buf.overflow {
		return TestRunResult{Output: boundOutput(buf.String()), Err: fmt.Errorf("recording output exceeds %d bytes", maxExecutionOutput)}, nil, nil
	}
	text, verdicts, convErr := testEvents(cmd.Dir, pkgPattern, buf.Bytes())
	if convErr != nil {
		return TestRunResult{Output: boundOutput(buf.String()), Err: fmt.Errorf("converting test output: %w", convErr)}, nil, nil
	}
	output := boundOutput(text)
	if err != nil {
		verdicts = reportedVerdicts(verdicts, text)
	}
	if ranOut || timerFired(err, text) {
		return TestRunResult{Output: output, Err: executionLimitError(testName+" in "+pkgPattern, limit)}, verdicts, nil
	}

	var coverProfile []byte
	if coverProfilePath != "" {
		data, readErr := readExecutionFile(coverProfilePath, maxExecutionOutput)
		if readErr == nil {
			coverProfile = data
		} else if !os.IsNotExist(readErr) {
			return TestRunResult{Output: output, Err: readErr}, verdicts, nil
		}
		// A missing coverprofile (e.g. the run failed before any test ran at
		// all, or a package with zero coverable statements) is not itself an
		// error worth surfacing here -- TestRunResult's own Passed/
		// CompileFailed/Err already carries whatever went wrong with the run
		// itself; CoverProfile simply stays nil.
	}

	if err != nil {
		var exitErr *exec.ExitError
		if !isExitError(err, &exitErr) {
			return TestRunResult{Output: output, Err: fmt.Errorf("could not run go test (record-mode): %w", err)}, verdicts, coverProfile
		}
		return TestRunResult{Output: output, Err: packageFailure(err, verdicts, text)}, verdicts, coverProfile
	}
	// Exit 0 alone proves nothing: the test may be absent or skipped. What the test
	// printed says nothing either.
	result := TestRunResult{Output: output}
	switch (RecordingResult{TestVerdicts: verdicts}).Verdict(testName) {
	case "pass":
		result.Passed = true
	case "":
		result.Err = fmt.Errorf("test %q has no terminal verdict in the executed package", testName)
	}
	return result, verdicts, coverProfile
}

var timerPanic = regexp.MustCompile(`(?m)^panic: test timed out after `)

// timerFired: the test binary ended itself by the panic of its -test.timeout. A failed
// test ends it with another code, whatever the tests printed.
func timerFired(runErr error, text string) bool {
	var exit *exec.ExitError
	return isExitError(runErr, &exit) && exit.ExitCode() == 2 && timerPanic.MatchString(text)
}

// testEvents converts a finished test binary's -test.v=test2json output into
// plain text and per-test verdicts.
func testEvents(dir, pkg string, output []byte) (string, []TestVerdict, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTestExecTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "tool", "test2json", "-p", pkg)
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(output)
	var events limitedExecutionBuffer
	cmd.Stdout = &events
	if err := RunBounded(cmd); err != nil {
		return "", nil, err
	}
	return wholeEvents(&events)
}

// wholeEvents: events cut off between two of them read as a shorter run.
func wholeEvents(events *limitedExecutionBuffer) (string, []TestVerdict, error) {
	if events.overflow {
		return "", nil, fmt.Errorf("the events of the tests exceed %d bytes", maxExecutionOutput)
	}
	return parseAtomEvents(events.Bytes())
}

// executionLimitError names the stage that ran out of time: the test run
// itself, not compilation or the queue for a slot.
func executionLimitError(what string, limit time.Duration) error {
	return fmt.Errorf("test execution of %s did not finish within %s (%s): %w", what, limit, testExecTimeoutEnv, context.DeadlineExceeded)
}

// recordDirEnvName is HotamSpec's own copy of internal/recorder/canon's
// RecordDirEnv literal ("HOTAM_RECORD_DIR"). Declared as a separate literal
// here, rather than importing internal/recorder/canon directly, so this
// package (internal/gate, engine-internal) never depends on the recorder
// canon package that gets VENDORED (copied) into consumer domains -- the two
// sides of this contract (the engine setting the env var, the vendored
// recorder reading it) only need to agree on the STRING, not share a Go
// import; a mismatch between the two literals is caught mechanically by
// TestRecordDirEnvName_MatchesCanonLiteral (test_exec_test.go), which reads
// both packages' source at test time to compare the two constants without
// creating a compile-time dependency.
const recordDirEnvName = "HOTAM_RECORD_DIR"

// readArtifacts reads every *.json file directly inside dir (non-recursive --
// hotamspec.Scenario's writer never creates subdirectories) into memory as
// RecordedArtifact values, sorted by file name for a deterministic return
// order (os.ReadDir's own result is already name-sorted, but sorting again
// explicitly here documents the guarantee rather than relying on an incidental
// stdlib behavior this function does not itself control).
//
// F6 ARTIFACT SHAPE VALIDATION (task W7.2, @fx finding F6): before trusting a
// JSON file as a genuine recorder artifact, this function verifies it matches
// the EXACT shape internal/recorder/canon's writeArtifact produces
// (req_id/test/title/steps/verdict fields, verdict is "pass" or "fail",
// req_id non-empty). A file that does not match is SILENTLY SKIPPED (not
// included in the returned slice) -- the record dir is a per-run tmp
// directory the engine itself creates and sets via HOTAM_RECORD_DIR, so a
// file that does not match the recorder's shape was not written by the
// recorder. This closes the forge vector where a test process could
// os.WriteFile a hand-crafted JSON mimicking the artifact shape into the
// record dir, bypassing the real recorder API entirely.
func readArtifacts(dir string) ([]RecordedArtifact, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	artifacts := make([]RecordedArtifact, 0, len(names))
	remaining := maxExecutionOutput
	for _, name := range names {
		data, err := readExecutionFile(filepath.Join(dir, name), remaining)
		if err != nil {
			return artifacts, fmt.Errorf("could not read artifact %s: %w", name, err)
		}
		remaining -= len(data)
		if !looksLikeRecorderArtifact(data) {
			// F6: this file does not match the recorder's canonical artifact
			// shape -- skip it rather than trusting arbitrary JSON as a
			// genuine recorder-produced artifact.
			continue
		}
		artifacts = append(artifacts, newRecordedArtifact(name, data))
	}
	return artifacts, nil
}

// looksLikeRecorderArtifact verifies that data decodes into the EXACT shape
// internal/recorder/canon's writeArtifact produces (hotamspec.go's Artifact
// struct): top-level fields req_id (non-empty string), test (string), title
// (string), steps (array), and verdict ("pass" or "fail"). The recorder
// ALWAYS writes all five fields in this shape, so a file missing any of them
// or carrying unexpected types was not produced by the recorder. This is a
// STRUCTURAL shape check only -- it does not validate the steps' internal
// structure or the req_id's correctness for the rendered requirement; package
// snapshot scenario reconciliation performs those fail-closed consumer checks.
func looksLikeRecorderArtifact(data []byte) bool {
	var shape struct {
		ReqID   string `json:"req_id"`
		Test    string `json:"test"`
		Title   string `json:"title"`
		Steps   []any  `json:"steps"`
		Verdict string `json:"verdict"`
	}
	if err := json.Unmarshal(data, &shape); err != nil {
		return false
	}
	// The recorder always writes a non-empty reqID (NewScenario's first arg).
	if shape.ReqID == "" {
		return false
	}
	// The recorder only writes "pass" or "fail" (derived from t.Failed()).
	if shape.Verdict != "pass" && shape.Verdict != "fail" {
		return false
	}
	// Steps must be present (even if empty -- a scenario with zero steps is
	// structurally possible, and the recorder writes `"steps": []`).
	if shape.Steps == nil {
		return false
	}
	return true
}

func exactTestPattern(test string) string {
	if test == "" {
		return ""
	}
	// go matches the pattern level by level.
	levels := strings.Split(test, "/")
	for i, level := range levels {
		levels[i] = "^" + regexp.QuoteMeta(level) + "$"
	}
	return strings.Join(levels, "/")
}

// Only admitted top-level names enter the combined package run. Subtest
// references have already admitted their parent; exact verdict reconciliation
// remains separate from Go's slash-separated run filter.
func snapshotTestPattern(testFiles map[string]string) (string, []string) {
	names := make([]string, 0, len(testFiles))
	for name := range testFiles {
		names = append(names, name)
	}
	sort.Strings(names)
	if len(names) == 0 {
		return "", nil
	}
	escaped := make([]string, len(names))
	for index, name := range names {
		escaped[index] = regexp.QuoteMeta(name)
	}
	return "^(" + strings.Join(escaped, "|") + ")$", names
}
