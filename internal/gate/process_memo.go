package gate

import (
	"sync"
	"sync/atomic"
	"testing"
)

// A `go test` process may remember executions for its own lifetime. Many
// tests in one such process diagnose copies of the same domain whose tests
// run against the same, unchanged module; without the memo every diagnosis
// compiles and runs the same tests again, and a slow test is paid once per
// diagnosis. A hotam command never remembers: testing.Testing() is false in
// it, so between its sessions no verdict is reused. The memo lives only in
// memory, never on disk, and its key holds the content of every authored
// input of the module and the whole execution environment.
var processMemo struct {
	enabled atomic.Bool
	mu      sync.Mutex
	entries map[processMemoKey]*processMemoEntry
}

type processMemoKey struct {
	kind, root, pattern, testPattern, coverPattern string
	recording                                      bool
	inputs, profile                                string
}

// knownInputs is the fingerprint of a module's inputs that a request took
// when it started, handed down so the steps of the same request do not walk
// the module again. The zero value means none was taken.
type knownInputs struct{ root, hash string }

// inputsOf returns the request's fingerprint for root, or takes one.
func (known knownInputs) inputsOf(root string) (string, error) {
	if known.hash != "" && known.root == root {
		return known.hash, nil
	}
	return hashPackageInputs(root, root)
}

type processMemoEntry struct {
	done   chan struct{}
	result RecordingResult
	kept   bool
}

// TestProcessGCPercent is the collector setting for a test process that
// diagnoses the self domain many times: the work is CPU-bound and a quarter of
// the engine's own CPU went to the collector (measured 2026-12-15). Only the
// test process collects less often, not the go tool it spawns, whose parallel
// compilers would otherwise hold several gigabytes at once.
const TestProcessGCPercent = 400

// RememberExecutionsInThisTestProcess lets the calling test process reuse an
// execution whose inputs and environment are unchanged. It has no effect
// outside a test binary.
func RememberExecutionsInThisTestProcess() {
	if testing.Testing() {
		processMemo.enabled.Store(true)
	}
}

var freshHolds atomic.Int32

// ExecuteAfreshDuring makes every execution in the process real until the
// test ends. A test that counts executions proves the product's own promise
// that no verdict is reused between invocations; the memo must not answer it.
func ExecuteAfreshDuring(t testing.TB) {
	t.Helper()
	freshHolds.Add(1)
	t.Cleanup(func() { freshHolds.Add(-1) })
}

// ForgetRememberedExecutions drops every remembered execution and turns the
// memo off, so a test can prove that execution happens.
func ForgetRememberedExecutions() {
	processMemo.mu.Lock()
	defer processMemo.mu.Unlock()
	processMemo.enabled.Store(false)
	processMemo.entries = nil
}

var processMemoRuns int64

// ProcessMemoRunCount counts executions the memo let through.
func ProcessMemoRunCount() int64 { return atomic.LoadInt64(&processMemoRuns) }

// A result is kept only if it is a verdict: a run that failed to start or to
// finish (Err) is tried again by the next caller. It is kept only if the
// inputs it was keyed by are still the inputs once it finished.
//
// kind names the way the run executes, so two ways of running the same test
// never answer for each other.
func (s *ExecutionSession) rememberedRun(kind, root, pattern, testPattern, coverPattern string, recording bool, known knownInputs, run func() RecordingResult) RecordingResult {
	if !processMemo.enabled.Load() || freshHolds.Load() > 0 {
		return run()
	}
	inputs, err := known.inputsOf(root)
	if err != nil {
		return run()
	}
	key := processMemoKey{kind, root, pattern, testPattern, coverPattern, recording, inputs, executionProfile()}
	for {
		processMemo.mu.Lock()
		if !processMemo.enabled.Load() || freshHolds.Load() > 0 {
			processMemo.mu.Unlock()
			return run()
		}
		if processMemo.entries == nil {
			processMemo.entries = make(map[processMemoKey]*processMemoEntry)
		}
		entry, found := processMemo.entries[key]
		if !found {
			entry = &processMemoEntry{done: make(chan struct{})}
			processMemo.entries[key] = entry
			processMemo.mu.Unlock()
			atomic.AddInt64(&processMemoRuns, 1)
			entry.result = run()
			after, err := hashPackageInputs(root, packageDirFromPattern(root, pattern))
			entry.kept = entry.result.Err == nil && err == nil && after == inputs
			processMemo.mu.Lock()
			if !entry.kept && processMemo.entries[key] == entry {
				delete(processMemo.entries, key)
			}
			processMemo.mu.Unlock()
			close(entry.done)
			return cloneRecordingResult(entry.result)
		}
		processMemo.mu.Unlock()
		<-entry.done
		if entry.kept {
			return cloneRecordingResult(entry.result)
		}
	}
}

// Each caller owns its copy: no caller can change what another one reads.
func cloneRecordingResult(result RecordingResult) RecordingResult {
	clone := result
	if result.TestVerdicts != nil {
		clone.TestVerdicts = append([]TestVerdict{}, result.TestVerdicts...)
	}
	if result.CoverProfile != nil {
		clone.CoverProfile = append([]byte{}, result.CoverProfile...)
	}
	if result.Artifacts != nil {
		clone.Artifacts = make([]RecordedArtifact, len(result.Artifacts))
		for index, artifact := range result.Artifacts {
			clone.Artifacts[index] = RecordedArtifact{FileName: artifact.FileName, RawJSON: append([]byte{}, artifact.RawJSON...)}
		}
	}
	return clone
}
