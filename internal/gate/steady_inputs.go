package gate

import (
	"errors"
	"fmt"
	"maps"
	"sync"
)

// heldInputs keeps the fingerprint of each module while phases of checks run:
// taking one visits every file of the module, and reads them all where the
// platform gives no change time (Windows).
type heldInputs struct {
	mu     sync.Mutex
	hashes map[string]string // module root -> fingerprint
	unread error             // the last module that could not be looked over
}

// ErrInputsUnread: the files could not be read again, so nothing says whether
// they changed.
var ErrInputsUnread = errors.New("the code could not be looked over again after the checks")

func newHeldInputs() *heldInputs { return &heldInputs{hashes: map[string]string{}} }

func (h *heldInputs) of(root string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if hash, ok := h.hashes[root]; ok {
		return hash, nil
	}
	hash, err := hashPackageInputs(root, root)
	if err == nil {
		h.hashes[root] = hash
	} else {
		h.unread = fmt.Errorf("%w: module %s: %w", ErrInputsUnread, root, err)
	}
	return hash, err
}

// confirm looks over the modules again. It compares two moments: a file changed
// and put back between them is not seen. again says the modules were read before,
// so failing to read one now is no verdict; the first time the checks report it.
func (h *heldInputs) confirm(again bool) error {
	h.mu.Lock()
	taken, unread := maps.Clone(h.hashes), h.unread
	h.mu.Unlock()
	if again && unread != nil {
		return unread
	}
	for root, hash := range taken {
		now, err := hashPackageInputs(root, root)
		if err != nil {
			return fmt.Errorf("%w: module %s: %w", ErrInputsUnread, root, err)
		}
		if now != hash {
			return fmt.Errorf("the files of module %s changed", root)
		}
	}
	return nil
}

func (s *ExecutionSession) heldNow() *heldInputs {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()
	return s.held
}

// inputsOf is the fingerprint of the module at root: the one held while a phase
// runs, a fresh one otherwise.
func (s *ExecutionSession) inputsOf(root string) (string, error) {
	if held := s.heldNow(); held != nil {
		return held.of(root)
	}
	return hashPackageInputs(root, root)
}

// joinPhase holds the fingerprints until every phase that joined has left.
func (s *ExecutionSession) joinPhase() (held *heldInputs, leave func()) {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()
	if s.held == nil {
		s.held = newHeldInputs()
	}
	s.phases++
	return s.held, sync.OnceFunc(func() {
		s.heldMu.Lock()
		defer s.heldMu.Unlock()
		if s.phases--; s.phases == 0 {
			s.held = nil
		}
	})
}

// renewHeld replaces outdated fingerprints, unless another phase already did.
func (s *ExecutionSession) renewHeld(outdated *heldInputs) *heldInputs {
	s.heldMu.Lock()
	defer s.heldMu.Unlock()
	if s.held == outdated {
		s.held = newHeldInputs()
	}
	return s.held
}

// WithSteadyInputs runs work with one fingerprint per module and confirms them
// at the end. If the code changed meanwhile, everything the session kept is
// dropped and work runs once more, so work must start its result over. An error
// means the code changed that time too, or could not be read (ErrInputsUnread):
// the result describes no one state.
//
// Phases may overlap or nest: they share fingerprints, and each confirms its own
// result. A snapshot collected while a phase runs is confirmed by that phase.
func (s *ExecutionSession) WithSteadyInputs(work func()) error {
	held, leave := s.joinPhase()
	defer leave()
	var cause error
	for attempt := range 2 {
		work()
		if s.heldNow() != held {
			cause = errors.New("another phase saw the files change")
		} else if cause = held.confirm(attempt > 0); cause == nil {
			return nil
		}
		s.forgetResults()
		held = s.renewHeld(held)
	}
	if errors.Is(cause, ErrInputsUnread) {
		return cause
	}
	return fmt.Errorf("the code kept changing while the checks ran: %w", cause)
}

// ForgetRuns makes the next check run the tests again, with the binaries it has.
// A command asks for it after writing files a test may read outside its module,
// such as the graph or the documents: no fingerprint covers them.
func (s *ExecutionSession) ForgetRuns() {
	s.runCache.Clear()
	s.snapshotMu.Lock()
	defer s.snapshotMu.Unlock()
	s.snapshot, s.snapshotKey = nil, ""
}

func (s *ExecutionSession) forgetResults() {
	s.compileCache.Clear()
	s.ForgetRuns()
	s.sourceMu.Lock()
	s.sourceIndex, s.sourceErr, s.sourceKey = nil, nil, ""
	s.sourceMu.Unlock()
}
