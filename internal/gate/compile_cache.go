package gate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Compilation is shared only within one execution session. Its content/profile
// key cannot alias a concurrently compiling older generation of the same package.
type compileCacheKey struct {
	moduleRoot      string
	pkgPattern      string
	coverPkgPattern string
	inputHash       string
	profile         string
}

type compiledBinary struct {
	path          string
	compileFailed bool
	output        string
	err           error
}

type compileInFlightCall struct {
	done chan struct{}
	bin  *compiledBinary
}

var compileInvocations int64
var compileBinarySeq int64

func CompileInvocationCount() int64 { return atomic.LoadInt64(&compileInvocations) }

// ResetCompileInvocationCountForTest resets diagnostics, never an owner's state.
func ResetCompileInvocationCountForTest() {
	atomic.StoreInt64(&compileInvocations, 0)
}

func (s *ExecutionSession) syncCompileCacheToHash(moduleRoot, hash string) {
	cleaned := filepath.Clean(moduleRoot)
	s.compileModuleHashMu.Lock()
	defer s.compileModuleHashMu.Unlock()
	if previous, ok := s.compileModuleHash[cleaned]; ok && previous != hash {
		s.compileCache.Range(func(key, _ any) bool {
			if key.(compileCacheKey).moduleRoot == cleaned {
				s.compileCache.Delete(key)
			}
			return true
		})
	}
	s.compileModuleHash[cleaned] = hash
}

func (s *ExecutionSession) compileTestBinary(ctx context.Context, moduleRoot, pkgPattern, coverPkgPattern string) *compiledBinary {
	return s.compileTestBinaryFor(ctx, moduleRoot, pkgPattern, coverPkgPattern, knownInputs{})
}

// compileTestBinaryFor compiles against the inputs the request already
// fingerprinted, if it did.
func (s *ExecutionSession) compileTestBinaryFor(ctx context.Context, moduleRoot, pkgPattern, coverPkgPattern string, known knownInputs) *compiledBinary {
	hash, err := s.inputsFor(known, moduleRoot)
	if err != nil {
		return &compiledBinary{err: fmt.Errorf("hash compilation inputs: %w", err)}
	}
	s.syncCompileCacheToHash(moduleRoot, hash)
	key := compileCacheKey{filepath.Clean(moduleRoot), pkgPattern, coverPkgPattern, hash, executionProfile()}
	if cached, ok := s.compileCache.Load(key); ok {
		return cached.(*compiledBinary)
	}
	s.compileSingleflightMu.Lock()
	// Recheck under the flight lock: a preceding compiler may have published
	// between the optimistic lookup and registering this caller.
	if cached, ok := s.compileCache.Load(key); ok {
		s.compileSingleflightMu.Unlock()
		return cached.(*compiledBinary)
	}
	if existing, ok := s.compileInFlight[key]; ok {
		s.compileSingleflightMu.Unlock()
		select {
		case <-existing.done:
			return existing.bin
		case <-ctx.Done():
			return &compiledBinary{err: fmt.Errorf("go test -c for %s: %w (caller cancelled while waiting for an in-flight compile)", pkgPattern, ctx.Err())}
		}
	}
	call := &compileInFlightCall{done: make(chan struct{})}
	s.compileInFlight[key] = call
	generation := s.generation.Load()
	s.compileSingleflightMu.Unlock()
	bin := s.doCompileTestBinary(moduleRoot, pkgPattern, coverPkgPattern)
	call.bin = bin
	s.compileSingleflightMu.Lock()
	if bin.err == nil && s.generation.Load() == generation {
		s.compileCache.Store(key, bin)
	}
	if s.compileInFlight[key] == call {
		delete(s.compileInFlight, key)
	}
	close(call.done)
	s.compileSingleflightMu.Unlock()
	return bin
}

const compileTimeout = 180 * time.Second

func (s *ExecutionSession) doCompileTestBinary(moduleRoot, pkgPattern, coverPkgPattern string) *compiledBinary {
	if err := s.ensureCompileTmpDir(); err != nil {
		return &compiledBinary{err: fmt.Errorf("could not create compile-cache tmp dir: %w", err)}
	}
	seq := atomic.AddInt64(&compileBinarySeq, 1)
	binaryPath := filepath.Join(s.compileTmpDir, compileBinaryName(moduleRoot, pkgPattern, coverPkgPattern, seq))
	ctx, cancel := context.WithTimeout(context.Background(), compileTimeout)
	defer cancel()
	args := []string{"test", "-c", "-vet=off", "-o", binaryPath, "-count=1"}
	if coverPkgPattern != "" {
		args = append(args, "-coverpkg="+coverPkgPattern)
	}
	if !goFlagsSetLinker(ctx, moduleRoot) {
		args = append(args, "-ldflags=-w") // the binary is run once, never debugged
	}
	args = append(args, pkgPattern)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = moduleRoot
	var buf limitedExecutionBuffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	atomic.AddInt64(&compileInvocations, 1)
	err := RunBounded(cmd)
	output := boundOutput(buf.String())
	if buf.overflow {
		return &compiledBinary{output: output, err: fmt.Errorf("compile output exceeds %d bytes", maxExecutionOutput)}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return &compiledBinary{output: output, err: fmt.Errorf("compiling tests of %s in %s did not finish within %s: %w", pkgPattern, moduleRoot, compileTimeout, ctx.Err())}
	}
	if err != nil {
		var exitErr *exec.ExitError
		if !isExitError(err, &exitErr) {
			return &compiledBinary{output: output, err: fmt.Errorf("could not run go test -c: %w", err)}
		}
		if !blamesSources(buf.String()) {
			return &compiledBinary{output: output, err: fmt.Errorf("go test -c for %s in %s failed without naming a fault in the code: %w\n%s", pkgPattern, moduleRoot, err, output)}
		}
		return &compiledBinary{compileFailed: true, output: output}
	}
	if _, err := os.Stat(binaryPath); err != nil {
		return &compiledBinary{output: output, err: fmt.Errorf("go test -c reported success but no compiled binary at %s: %w", binaryPath, err)}
	}
	return &compiledBinary{path: binaryPath, output: output}
}

var goFlags sync.Map // GOFLAGS environment value and the user's go settings -> bool

// goFlagsSetLinker: the user's own -ldflags (from the environment or `go env -w`)
// must not be replaced by ours.
func goFlagsSetLinker(ctx context.Context, moduleRoot string) bool {
	key := os.Getenv("GOFLAGS") + "\x00" + string(userGoConfig())
	if known, ok := goFlags.Load(key); ok {
		return known.(bool)
	}
	cmd := goEnv(ctx, "GOFLAGS")
	cmd.Dir = moduleRoot
	var out limitedExecutionBuffer
	cmd.Stdout = &out
	if err := RunBounded(cmd); err != nil {
		return true // not known, so not remembered: leave the user's flags alone
	}
	set := strings.Contains(out.String(), "-ldflags")
	goFlags.Store(key, set)
	return set
}

// goEnv is replaced by a test that makes it hang.
var goEnv = func(ctx context.Context, name string) *exec.Cmd {
	return exec.CommandContext(ctx, "go", "env", name)
}

var (
	// go and the compiler name the file or the module at fault.
	sourceDiagnostic = regexp.MustCompile(`(?m)^\S*\.(go|mod|sum|work|s|c|h):\d+(:\d+)?: `)
	sourceProblems   = []string{"build constraints exclude all Go files", "cannot find package", "no Go files in", "no required module provides",
		"cannot find module", "directory not found", "does not contain package", "requires go >=", "malformed module path", "is not in std", "import cycle not allowed", "found packages ", "missing go.sum entry", "updates to go.mod needed",
		"use of internal package", "no such file or directory", "The system cannot find", "[setup failed]", "[build failed]", "relocation target"}
	machineProblems = []string{"no space left on device", "not enough space on the disk", "cannot allocate memory", "out of memory", "too many open files",
		"signal: killed", "resource temporarily unavailable", "being used by another process", "input/output error", "i/o timeout", "connection refused",
		"dial tcp", "TLS handshake timeout", "paging file is too small", "no such host"}
	// The answer of a server or the refusal of the system ends the line; quoted in the
	// code, the same words do not.
	machineAnswer = regexp.MustCompile(`(?m): (((401|403|407|408|429|5\d\d) [A-Z][A-Za-z -]*)|permission denied|Access is denied\.?)\s*$`)
	// A dependency was being fetched; only "there is no such version" is about the code.
	fetching = regexp.MustCompile(`(?m): (reading https?://|(Get|Head) "https?://|git (ls-remote|fetch) ).*$`)
)

func failedFetch(output string) bool {
	return slices.ContainsFunc(fetching.FindAllString(output, -1), func(line string) bool {
		return !strings.Contains(line, "404 Not Found") && !strings.Contains(line, "410 Gone")
	})
}

// blamesSources reports whether a failed build is the fault of the code. Only then
// is it a verdict that holds until the code changes: a full disk is not.
func blamesSources(output string) bool {
	in := func(problem string) bool { return strings.Contains(output, problem) }
	return !slices.ContainsFunc(machineProblems, in) && !machineAnswer.MatchString(output) && !failedFetch(output) && (sourceDiagnostic.MatchString(output) || slices.ContainsFunc(sourceProblems, in))
}

// Unique filenames retain binaries already held by running users after a source
// change. Only Close removes them, after all session users have stopped.
func compileBinaryName(moduleRoot, pkgPattern, coverPkgPattern string, seq int64) string {
	h := sha256.New()
	h.Write([]byte(moduleRoot + "\n"))
	h.Write([]byte(pkgPattern + "\n"))
	h.Write([]byte(coverPkgPattern + "\n"))
	return hex.EncodeToString(h.Sum(nil)) + "-" + fmt.Sprintf("%d", seq) + ".test"
}

func packageDirFromPattern(moduleRoot, pkgPattern string) string {
	rel := strings.TrimSuffix(strings.TrimPrefix(pkgPattern, "./"), "/")
	if rel == "" {
		return moduleRoot
	}
	return filepath.Join(moduleRoot, filepath.FromSlash(rel))
}
