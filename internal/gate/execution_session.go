package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// ExecutionSession owns source snapshots, compiled artifacts and observed results
// for one invocation. Close rejects new work, waits for existing users, then
// releases only this owner's paths. No verdict is persisted between sessions.
//
// A phase of checks (WithSteadyInputs) works in a view of the session: the same
// state, with the fingerprints the phase holds.
type ExecutionSession struct {
	*sessionState
	held *heldInputs // nil outside a phase
}

type sessionState struct {
	mu                    sync.Mutex
	users                 sync.WaitGroup
	closing               bool
	closeMu               sync.Mutex
	paths                 map[string]struct{}
	compileTmpDir         string
	compileCache          sync.Map
	compileSingleflightMu sync.Mutex
	compileInFlight       map[compileCacheKey]*compileInFlightCall
	compileModuleHashMu   sync.Mutex
	compileModuleHash     map[string]string
	runCache              sync.Map
	inFlightMu            sync.Mutex
	inFlightCalls         map[cacheKey]*inFlightCall
	snapshotMu            sync.Mutex
	snapshot              *AtomExecutionSnapshot
	snapshotKey           string
	snapshotOf            *heldInputs // the phase a snapshot with a broken run is good for
	sourceMu              sync.Mutex
	sourceKey             string
	sourceIndex           *AtomSourceIndex
	sourceErr             error
	sourceOf              *heldInputs  // the same for sources that could not be read
	generation            atomic.Int64 // of the code: what an older one compiles is not kept
	runGeneration         int64        // of the runs, under inFlightMu
	astMu                 sync.Mutex
	astFiles              map[string]parsedSourceFile
	readInputs            func(root string) (string, error) // a test may make it fail
}

var executionSessions sync.Map // live owners, including owners with failed Close

func NewExecutionSession() *ExecutionSession {
	s := &ExecutionSession{sessionState: &sessionState{
		paths:             make(map[string]struct{}),
		astFiles:          make(map[string]parsedSourceFile),
		compileInFlight:   make(map[compileCacheKey]*compileInFlightCall),
		compileModuleHash: make(map[string]string),
		inFlightCalls:     make(map[cacheKey]*inFlightCall),
		readInputs:        readModuleInputs,
	}}
	executionSessions.Store(s, struct{}{})
	return s
}

func (s *ExecutionSession) begin() error {
	if s == nil {
		return errors.New("execution session is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// A phase admitted before Close finishes its work: Close waits for it.
	if s.closing && !s.held.running() {
		return errors.New("execution session is closed")
	}
	s.users.Add(1)
	return nil
}

func (s *ExecutionSession) makeTempDir(prefix string) (string, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err != nil {
		return "", err
	}
	s.mu.Lock()
	s.paths[dir] = struct{}{}
	s.mu.Unlock()
	return dir, nil
}

func (s *ExecutionSession) removeOwnedPath(path string) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("remove execution-session artifact directory %q: %w", path, err)
	}
	s.mu.Lock()
	delete(s.paths, path)
	s.mu.Unlock()
	return nil
}

// Close is idempotent. Failed deletions retain ownership and are retried on a
// later Close; errors identify each retained path, never another owner's files.
func (s *ExecutionSession) Close() error {
	if s == nil {
		return nil
	}
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	s.mu.Lock()
	s.closing = true
	s.mu.Unlock()
	s.users.Wait()
	s.forgetResults()
	s.astFiles = nil
	s.compileModuleHash = nil
	s.mu.Lock()
	paths := make([]string, 0, len(s.paths))
	for path := range s.paths {
		paths = append(paths, path)
	}
	s.mu.Unlock()
	sort.Strings(paths)
	var failures []error
	for _, path := range paths {
		if err := s.removeOwnedPath(path); err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) == 0 {
		s.compileTmpDir = ""
		executionSessions.Delete(s)
	}
	return errors.Join(failures...)
}

// CloseExecutionSessions is the process-owner backstop used after CLI dispatch
// and after m.Run. Explicit invocation owners normally Close their own session.
func CloseExecutionSessions() error {
	var failures []error
	executionSessions.Range(func(key, _ any) bool {
		if err := key.(*ExecutionSession).Close(); err != nil {
			failures = append(failures, err)
		}
		return true
	})
	return errors.Join(failures...)
}

// AtomExecutionSnapshot is an immutable projection input once collection returns.
// Rendering from this snapshot never executes code or rereads the AST.
type AtomExecutionSnapshot struct {
	PackageFiles map[string]string
	PackageRuns  map[string]RecordingResult
	SourceIndex  *AtomSourceIndex
	TestFiles    map[string]map[string]string
	SourceErr    error
	DiscoveryErr error
	found        map[string]bool // directory:test declared by a file that is built
	twice        map[string]bool // the same by two such files
}

// declaredOf are the tests of the package at dir that stand in a file built here.
func (s *AtomExecutionSnapshot) declaredOf(dir string) []string {
	var tests []string
	for test := range s.TestFiles[dir] {
		if s.found[dir+":"+test] {
			tests = append(tests, test)
		}
	}
	return tests
}

// Misplaced says why what a run of the package shows is not about reference
// (file:test/subtest): go finds a test by its name, whatever file holds it. "" is fine.
func (s *AtomExecutionSnapshot) Misplaced(reference string) string {
	file, test, ok := ParseFileColonSymbol(strings.TrimSpace(reference))
	if !ok {
		return ""
	}
	file = filepath.ToSlash(filepath.Clean(filepath.FromSlash(file)))
	dir := snapshotPackageDir(file)
	root, _, _ := strings.Cut(test, "/")
	if s.twice[dir+":"+root] {
		return fmt.Sprintf("%s is declared by two test files of %s, and a run tells nobody which of them it was: rename one", root, dir)
	}
	if actual := s.TestFiles[dir][root]; actual != "" && actual != file {
		return fmt.Sprintf("%s is declared in %s, not in %s: correct the link", root, actual, file)
	}
	return ""
}

func CollectAtomExecutionSnapshot(g *ontology.Graph) (*AtomExecutionSnapshot, error) {
	return CollectAtomExecutionSnapshotForPackages(g, nil)
}

func CollectAtomExecutionSnapshotForPackages(g *ontology.Graph, packages []string) (snapshot *AtomExecutionSnapshot, err error) {
	if g == nil {
		return nil, errors.New("atom execution snapshot graph is nil")
	}
	s, owned := executionSessionForGraph(g)
	if owned {
		defer func() { err = errors.Join(err, s.Close()) }()
	}
	return s.CollectAtomExecutionSnapshotForPackages(g, packages)
}

// CollectAtomExecutionSnapshotForPackages shares one source/run snapshot while
// content and execution profile remain unchanged, independently of wall-clock day.
func (s *ExecutionSession) CollectAtomExecutionSnapshotForPackages(g *ontology.Graph, packages []string) (*AtomExecutionSnapshot, error) {
	if err := s.begin(); err != nil {
		return nil, err
	}
	defer s.users.Done()
	if g == nil {
		return nil, errors.New("atom execution snapshot graph is nil")
	}
	s.snapshotMu.Lock()
	defer s.snapshotMu.Unlock()
	root := SpecRootForGraph(g)
	outside := s
	if !s.held.running() {
		// A collection of its own: another phase of the session does not answer for it.
		held := s.newHeldInputs()
		defer held.end()
		s = s.view(held)
	}
	hash, err := hashExecutionInputs(g, s.inputsOf)
	if err != nil {
		return nil, fmt.Errorf("hash execution snapshot inputs: %w", err)
	}
	profile := executionProfile()
	config, err := json.Marshal(struct {
		Graph              *ontology.Graph
		Conformance        *ontology.ConformanceConfig
		Languages          []string
		DefaultLanguage    string
		Packages           []string
		Profile            string
		Root               string
		SelfExecutingAtoms bool
		SelfHosting        bool
	}{g, g.Conformance, g.Languages, g.DefaultLanguage, packages, profile, root, g.SelfExecutingAtoms, g.SelfHosting})
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(append([]byte(hash), config...))
	key := hex.EncodeToString(digest[:])
	if s.snapshot != nil && s.snapshotKey == key && (s.snapshotOf == nil || s.snapshotOf == s.held) {
		return s.snapshot, nil
	}
	snapshot := &AtomExecutionSnapshot{
		PackageFiles: make(map[string]string),
		PackageRuns:  make(map[string]RecordingResult),
		TestFiles:    make(map[string]map[string]string),
		found:        make(map[string]bool),
		twice:        make(map[string]bool),
	}
	for _, requirement := range g.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, reference := range requirement.VerifiedBy {
			if file, _, ok := ParseFileColonSymbol(strings.TrimSpace(reference)); ok && snapshotFileInPackages(file, packages) {
				addSnapshotTestReference(snapshot, reference)
			}
		}
		for _, caseDef := range requirement.Cases {
			if file, _, ok := ParseFileColonSymbol(strings.TrimSpace(caseDef.Test)); ok && snapshotFileInPackages(file, packages) {
				addSnapshotTestReference(snapshot, caseDef.Test)
			}
		}
	}
	placeDeclaredTests(root, snapshot)
	if g.SelfExecutingAtoms || (g.Conformance != nil && len(g.Conformance.DocumentSections) != 0) {
		snapshot.SourceIndex, snapshot.SourceErr = s.sourceIndexForGraph(g, hash)
		if snapshot.SourceErr == nil {
			for _, requirement := range g.Requirements {
				if requirement.Status == ontology.StatusREJECTED || (len(requirement.VerifiedBy) == 0 && len(requirement.Cases) == 0) || len(requirement.ImplementedBy) == 0 {
					continue
				}
				if snapshot.SourceErr = snapshot.SourceIndex.ValidatePhraseLanguages(requirement.ImplementedBy); snapshot.SourceErr != nil {
					break
				}
			}
		}
	}
	if g.SelfExecutingAtoms {
		snapshot.DiscoveryErr = discoverSnapshotAtomTests(root, g.SelfExecutingAtomPackages, snapshot)
	}
	if snapshot.SourceErr == nil && snapshot.DiscoveryErr == nil {
		covered := LinkedCoverage(g)
		var mu sync.Mutex
		var running sync.WaitGroup
		workers := make(chan struct{}, cap(globalExecSlots))
		for _, dir := range sortedSnapshotDirs(snapshot.PackageFiles) {
			testPattern, admitted := snapshotTestPattern(snapshot.TestFiles[dir])
			if len(admitted) == 0 {
				mu.Lock()
				snapshot.PackageRuns[dir] = RecordingResult{TestRunResult: TestRunResult{Err: fmt.Errorf("package %q has no admitted test functions", dir)}}
				mu.Unlock()
				continue
			}
			workers <- struct{}{}
			running.Go(func() {
				defer func() { <-workers }()
				file := snapshot.PackageFiles[dir]
				run := markVerdictGaps(s.runAtomRecording(root, file, testPattern, covered(file), hash, snapshot.declaredOf(dir)).indexed(), admitted)
				mu.Lock()
				defer mu.Unlock()
				snapshot.PackageRuns[dir] = run
			})
		}
		running.Wait()
	}
	// A fresh look; inside a phase of checks that phase takes it.
	currentHash, err := hashExecutionInputs(g, outside.inputsOf)
	if err != nil {
		s.refuse()
		return nil, fmt.Errorf("confirm execution snapshot inputs: %w", err)
	}
	if currentHash != hash || executionProfile() != profile {
		s.refuse() // compiled from the files as they became, filed under what they were
		return nil, errors.New("source or execution profile changed while collecting the execution snapshot")
	}
	s.snapshot, s.snapshotKey, s.snapshotOf = snapshot, key, nil
	var unread *fs.PathError
	passing := errors.As(snapshot.SourceErr, &unread) || errors.As(snapshot.DiscoveryErr, &unread)
	for _, run := range snapshot.PackageRuns {
		passing = passing || run.PackageErr() != nil || run.cutShort
	}
	if passing {
		// The next request may have better luck; the checks of this phase read one result.
		s.snapshotOf = s.held
	}
	return snapshot, nil
}

// executionProfile identifies compile/runtime-affecting ambient configuration.
// Publication/review dates deliberately do not enter artifact or verdict identity.
func executionProfile() string {
	environment := os.Environ()
	sort.Strings(environment)
	hash := sha256.New()
	for _, entry := range environment {
		hash.Write([]byte(entry))
		hash.Write([]byte{0})
	}
	hash.Write(userGoConfig())
	return hex.EncodeToString(hash.Sum(nil))
}

// userGoConfig is the text of the file `go env -w` writes to: its settings hold where
// the environment is silent.
func userGoConfig() []byte {
	path := os.Getenv("GOENV")
	if path == "off" {
		return nil
	}
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return nil
		}
		path = filepath.Join(dir, "go", "env")
	}
	text, _ := os.ReadFile(path)
	return text
}

func (s *ExecutionSession) ensureCompileTmpDir() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.compileTmpDir != "" {
		return nil
	}
	dir, err := os.MkdirTemp("", "hotam-compile-")
	if err != nil {
		return err
	}
	s.compileTmpDir = filepath.Clean(dir)
	s.paths[s.compileTmpDir] = struct{}{}
	return nil
}

// markVerdictGaps records, on a finished package run, which admitted tests
// produced no terminal verdict. The package run stays NOT passed (a renamed
// admitted reference must never read as PASS), but the gap belongs to THOSE
// tests: ForTest does not hand the aggregate to a healthy sibling, and each
// test without a verdict reports its own error.
func markVerdictGaps(run RecordingResult, admitted []string) RecordingResult {
	if run.Err != nil || run.CompileFailed || run.Skipped {
		return run
	}
	var gaps []error
	for _, test := range admitted {
		if verdict := run.ForTest(test); verdict.Err != nil {
			gaps = append(gaps, verdict.Err)
		}
	}
	if run.VerdictGaps = errors.Join(gaps...); run.VerdictGaps != nil {
		run.Err = run.VerdictGaps
		run.Passed = false
	}
	return run
}
