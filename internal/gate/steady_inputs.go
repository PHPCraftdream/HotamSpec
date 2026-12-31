package gate

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"sync"
	"sync/atomic"
)

// heldInputs keeps the fingerprint of each module while phases of checks run:
// taking one visits every file of the module, and reads them all where the
// platform gives no change time (Windows).
type heldInputs struct {
	mu      sync.Mutex
	read    func(root string) (string, error)
	hashes  map[string]string // module root -> fingerprint
	profile string            // the environment all runs of the phase are to share
	unread  error             // a module that is there and could not be looked over
	absent  error             // a module that is not there
	over    atomic.Bool
}

// ErrInputsUnread: the files of a module could not be read, so nothing says which
// code the checks were about.
var ErrInputsUnread = errors.New("the code could not be looked over")

func (s *ExecutionSession) newHeldInputs() *heldInputs {
	return &heldInputs{read: s.readInputs, hashes: map[string]string{}, profile: executionProfile()}
}

func (h *heldInputs) of(root string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if hash, ok := h.hashes[root]; ok {
		return hash, nil
	}
	hash, err := h.read(root)
	if err == nil {
		h.hashes[root] = hash
		return hash, nil
	}
	unread := fmt.Errorf("%w: module %s: %w", ErrInputsUnread, root, err)
	if _, statErr := os.Stat(root); errors.Is(statErr, fs.ErrNotExist) {
		h.absent = unread
	} else {
		h.unread = unread
	}
	return hash, err
}

// confirm looks over the modules again. It compares two moments: a file changed
// and put back between them is not seen. A module that is there and cannot be read
// is no verdict. One that is not there is the graph's own mistake, which the checks
// report, unless again says it was there before.
func (h *heldInputs) confirm(again bool) error {
	h.mu.Lock()
	taken, unread, absent := maps.Clone(h.hashes), h.unread, h.absent
	h.mu.Unlock()
	if unread != nil {
		return unread
	}
	if again && absent != nil {
		return absent
	}
	for root, hash := range taken {
		now, err := h.read(root)
		if err != nil {
			return fmt.Errorf("%w: module %s: %w", ErrInputsUnread, root, err)
		}
		if now != hash {
			return fmt.Errorf("the files of module %s changed", root)
		}
	}
	if executionProfile() != h.profile {
		return errors.New("the environment changed")
	}
	return nil
}

// alone gives a request made outside any phase a phase of its own. confirm is for
// its one run: a verdict about code that changed meanwhile is neither given nor kept.
func (s *ExecutionSession) alone() (in *ExecutionSession, confirm func(RecordingResult) RecordingResult, end func()) {
	if s.held.running() {
		return s, func(result RecordingResult) RecordingResult { return result }, func() {}
	}
	held := s.newHeldInputs()
	confirm = func(result RecordingResult) RecordingResult {
		cause := held.confirm(false)
		if cause == nil {
			return result
		}
		s.forgetResults()
		return RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("the code changed while the test ran, run it again: %w", cause)}}
	}
	return s.view(held), confirm, held.end
}

// running: the phase that holds the fingerprints has not ended.
func (h *heldInputs) running() bool { return h != nil && !h.over.Load() }

func (h *heldInputs) end() { h.over.Store(true) }

// view is the session as the phase that holds held works in it.
func (s *ExecutionSession) view(held *heldInputs) *ExecutionSession {
	return &ExecutionSession{sessionState: s.sessionState, held: held}
}

// inputsOf is the fingerprint of the module at root: the one its phase holds, a
// fresh one outside a phase.
func (s *ExecutionSession) inputsOf(root string) (string, error) {
	if s.held.running() {
		return s.held.of(root)
	}
	return s.readInputs(root)
}

// WithSteadyInputs runs work with one fingerprint per module and confirms them
// at the end. If the code or the environment changed meanwhile, everything the session kept is
// dropped and work runs once more, so work must start its result over. An error
// means the code changed that time too, or could not be read (ErrInputsUnread):
// the result describes no one state.
//
// work must use the session it is given: only through it do its requests share the
// fingerprints. Phases may overlap or nest. A nested one shares the fingerprints of
// the outer, and each confirms its own result.
func (s *ExecutionSession) WithSteadyInputs(work func(in *ExecutionSession)) error {
	if err := s.begin(); err != nil {
		return err
	}
	defer s.users.Done()
	held := s.held
	if !held.running() {
		held = s.newHeldInputs()
		defer func() { held.end() }()
	}
	var cause error
	for attempt := range 2 {
		work(s.view(held))
		if cause = held.confirm(attempt > 0); cause == nil {
			return nil
		}
		s.forgetResults()
		if attempt == 0 {
			outdated := held
			held = s.newHeldInputs()
			if outdated == s.held {
				defer func() { held.end() }()
			} else {
				outdated.end()
			}
		}
	}
	if errors.Is(cause, ErrInputsUnread) {
		return cause
	}
	return fmt.Errorf("the code or the environment kept changing while the checks ran: %w", cause)
}

// ForgetRuns makes the next check run the tests again, with the binaries it has.
// A command asks for it after writing files a test may read outside its module,
// such as the graph or the documents: no fingerprint covers them. A run already
// under way answers only those who asked before.
func (s *ExecutionSession) ForgetRuns() {
	s.forgetSharedRuns()
	s.snapshotMu.Lock()
	defer s.snapshotMu.Unlock()
	s.snapshot, s.snapshotKey, s.snapshotOf = nil, "", nil
}

func (s *ExecutionSession) forgetSharedRuns() {
	s.inFlightMu.Lock()
	defer s.inFlightMu.Unlock()
	s.runGeneration++
	s.runCache.Clear()
	s.inFlightCalls = make(map[cacheKey]*inFlightCall)
}

func (s *ExecutionSession) forgetResults() {
	s.forgetCode()
	s.ForgetRuns()
}

// refuse drops what a refused collection built and ran: it is filed under a state of
// the code it does not come from. The caller holds snapshotMu.
func (s *ExecutionSession) refuse() {
	s.forgetCode()
	s.forgetSharedRuns()
	s.snapshot, s.snapshotKey, s.snapshotOf = nil, "", nil
}

// forgetCode drops what was compiled and parsed; what is being compiled now is not kept.
func (s *ExecutionSession) forgetCode() {
	s.compileSingleflightMu.Lock()
	s.generation.Add(1)
	s.compileCache.Clear()
	s.compileInFlight = make(map[compileCacheKey]*compileInFlightCall)
	s.compileSingleflightMu.Unlock()
	s.sourceMu.Lock()
	defer s.sourceMu.Unlock()
	s.sourceIndex, s.sourceErr, s.sourceKey, s.sourceOf = nil, nil, "", nil
}
