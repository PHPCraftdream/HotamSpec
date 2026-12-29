package gate

import "sync"

// heldInputs keeps the fingerprint of each module while a phase of checks runs:
// taking one visits every file of the module, and reads them all where the
// platform gives no change time (Windows).
type heldInputs struct {
	mu     sync.Mutex
	hashes map[string]string // module root -> fingerprint
}

func (h *heldInputs) of(root string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if hash, ok := h.hashes[root]; ok {
		return hash, nil
	}
	hash, err := hashPackageInputs(root, root)
	if err == nil {
		h.hashes[root] = hash
	}
	return hash, err
}

// inputsOf is the fingerprint of the module at root: the phase's own while one
// runs, a fresh one otherwise.
func (s *ExecutionSession) inputsOf(root string) (string, error) {
	if held := s.held.Load(); held != nil {
		return held.of(root)
	}
	return hashPackageInputs(root, root)
}

// holdInputs starts a phase. A phase inside another one belongs to it: release
// then does nothing and the outer one confirms the inputs.
func (s *ExecutionSession) holdInputs() (held *heldInputs, release func()) {
	held = &heldInputs{hashes: map[string]string{}}
	if !s.held.CompareAndSwap(nil, held) {
		return nil, func() {}
	}
	return held, func() { s.held.CompareAndSwap(held, nil) }
}

// WithSteadyInputs runs work with one fingerprint per module and confirms them
// at the end. If the code changed meanwhile, everything the session kept is
// dropped and work runs again with a fresh fingerprint for every request, so
// work must start its result over.
func (s *ExecutionSession) WithSteadyInputs(work func()) {
	held, release := s.holdInputs()
	func() {
		defer release()
		work()
	}()
	if held == nil {
		return
	}
	for root, hash := range held.hashes {
		if now, err := hashPackageInputs(root, root); err != nil || now != hash {
			s.forgetResults()
			work()
			return
		}
	}
}

func (s *ExecutionSession) forgetResults() {
	s.compileCache.Clear()
	s.runCache.Clear()
	s.snapshotMu.Lock()
	s.snapshot, s.snapshotKey = nil, ""
	s.snapshotMu.Unlock()
	s.sourceMu.Lock()
	s.sourceIndex, s.sourceErr, s.sourceKey = nil, nil, ""
	s.sourceMu.Unlock()
}
