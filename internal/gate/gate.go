package gate

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

type GateResult struct {
	Confident bool     `json:"confident"`
	NodeIDs   []string `json:"node_ids"`
	Reason    string   `json:"reason"`
}

var alwaysRun = []string{
	"TestRegistryComplete_AllViolationsOnRealGraphDoesNotPanic",
}

type testScan struct {
	checkToTests map[string][]string
	testFuncs    map[string]struct{}
}

func SelectTier1(targetAnchor string, g *ontology.Graph) (result GateResult) {
	session, owned := executionSessionForGraph(g)
	if owned {
		defer func() {
			if err := session.Close(); err != nil {
				result = GateResult{Reason: err.Error()}
			}
		}()
	}
	return session.SelectTier1(targetAnchor, g)
}

func (session *ExecutionSession) SelectTier1(targetAnchor string, g *ontology.Graph) GateResult {
	if err := session.begin(); err != nil {
		return GateResult{Reason: err.Error()}
	}
	defer session.users.Done()
	for _, r := range g.Requirements {
		if r.ID == targetAnchor {
			return selectFromRequirement(targetAnchor, r.EnforcedBy, g.DomainDir, session)
		}
	}
	for _, c := range g.Conflicts {
		if c.ID == targetAnchor {
			return GateResult{
				Confident: false,
				Reason: fmt.Sprintf(
					"target %q is a Conflict node — Conflict has no per-instance enforced_by; fail-closed to full suite.",
					targetAnchor),
			}
		}
	}
	return GateResult{
		Confident: false,
		Reason: fmt.Sprintf(
			"target %q not found in the current graph (new node, or a target outside Requirement/Conflict) — fail-closed to full suite.",
			targetAnchor),
	}
}

func selectFromRequirement(targetAnchor string, enforcedBy []string, domainDir string, session *ExecutionSession) GateResult {
	selection := rules.Selection{Enforcers: enforcedBy}
	if !selection.NamesEnforcers() {
		return GateResult{
			Confident: false,
			Reason: fmt.Sprintf(
				"target %q has an empty enforced_by list — no targeted enforcer is known; fail-closed to full suite.",
				targetAnchor),
		}
	}

	scan, err := buildScan(domainDir, session)
	if err != nil {
		return GateResult{
			Confident: false,
			Reason: fmt.Sprintf(
				"target %q: could not scan internal test tree: %v — fail-closed to full suite.",
				targetAnchor, err),
		}
	}

	nodeSet := make(map[string]struct{}, len(alwaysRun))
	for _, n := range alwaysRun {
		nodeSet[n] = struct{}{}
	}
	for _, entry := range enforcedBy {
		resolved := resolveOne(strings.TrimSpace(entry), scan)
		if resolved == nil {
			selection.Unresolved = append(selection.Unresolved, entry)
			continue
		}
		for _, n := range resolved {
			nodeSet[n] = struct{}{}
		}
	}

	if !selection.ResolvesAll() {
		noun := entryNoun(len(selection.Unresolved))
		return GateResult{
			Confident: false,
			Reason: fmt.Sprintf(
				"target %q: %d enforced_by %s could not be resolved to a Go test function that runs on this platform (%v) — fail-closed to full suite.",
				targetAnchor, len(selection.Unresolved), noun, selection.Unresolved),
		}
	}

	nodeIDs := keysSorted(nodeSet)
	return GateResult{
		Confident: selection.IsConfident(),
		NodeIDs:   nodeIDs,
		Reason: fmt.Sprintf(
			"target %q: resolved %d enforced_by %s to %d Go test function(s), including %d that always run.",
			targetAnchor, len(enforcedBy), entryNoun(len(enforcedBy)), len(nodeIDs), len(alwaysRun)),
	}
}

func resolveOne(entry string, scan *testScan) []string {
	if _, ok := scan.testFuncs[entry]; ok {
		return []string{entry}
	}
	if strings.HasPrefix(entry, "check_") {
		hits := scan.checkToTests[entry]
		if len(hits) == 0 {
			return nil
		}
		return append([]string(nil), hits...)
	}
	return nil
}

func BuildCheckToTestsMap(testsDir string) (result map[string][]string, err error) {
	session := NewExecutionSession()
	defer func() { err = errors.Join(err, session.Close()) }()
	return session.BuildCheckToTestsMap(testsDir)
}

func (session *ExecutionSession) BuildCheckToTestsMap(testsDir string) (map[string][]string, error) {
	if err := session.begin(); err != nil {
		return nil, err
	}
	defer session.users.Done()
	scan, err := scanTestDir(testsDir, session)
	if err != nil {
		return nil, err
	}
	return scan.checkToTests, nil
}

func scanTestDir(testsDir string, session *ExecutionSession) (*testScan, error) {
	entries, err := os.ReadDir(testsDir)
	if err != nil {
		return nil, err
	}
	scan := &testScan{
		checkToTests: make(map[string][]string),
		testFuncs:    make(map[string]struct{}),
	}
	for _, entry := range entries {
		path := filepath.Join(testsDir, entry.Name())
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") || !runsHere(path) {
			continue
		}
		if err := scanTestFile(path, scan, session); err != nil {
			return nil, err
		}
	}
	for k := range scan.checkToTests {
		sort.Strings(scan.checkToTests[k])
	}
	return scan, nil
}

func scanTestFile(path string, scan *testScan, session *ExecutionSession) error {
	parsed, err := session.parseTestFile(path)
	if err != nil {
		return err
	}
	for _, name := range parsed.testFuncs {
		scan.testFuncs[name] = struct{}{}
	}
	for _, hit := range parsed.checkHits {
		addUnique(scan.checkToTests, hit.checkName, hit.testName)
	}
	return nil
}

// checkHit associates an authored check name with its enclosing test.
type checkHit struct {
	checkName string
	testName  string
}

// parsedTestFile is the deterministic inventory projected from one source AST.
type parsedTestFile struct {
	testFuncs []string
	checkHits []checkHit
}

// isTestName is the rule of go test: Test, then nothing or no lower-case letter.
func isTestName(name string) bool {
	rest, ok := strings.CutPrefix(name, "Test")
	first, _ := utf8.DecodeRuneInString(rest)
	return ok && (rest == "" || !unicode.IsLower(first))
}

func extractTestFile(file *ast.File) parsedTestFile {
	var parsed parsedTestFile
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil {
			continue
		}
		if !isTestName(fn.Name.Name) || !isRealTestSignature(fn) {
			continue
		}
		parsed.testFuncs = append(parsed.testFuncs, fn.Name.Name)
		if fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			val, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if strings.HasPrefix(val, "check_") {
				parsed.checkHits = append(parsed.checkHits, checkHit{checkName: val, testName: fn.Name.Name})
			}
			return true
		})
	}
	return parsed
}

func addUnique(m map[string][]string, key, val string) {
	for _, existing := range m[key] {
		if existing == val {
			return
		}
	}
	m[key] = append(m[key], val)
}

func defaultInvariantsDir() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Join(filepath.Dir(file), "..", "invariants")
}

// defaultInternalRoot returns the internal/ directory (the parent of
// internal/gate). It is one of two roots for the Test*-name half of
// resolution: mechanism #1 (an enforced_by entry that is a literal Test*
// function name) matches a Go test function ANYWHERE under
// internal/**/*_test.go OR cmd/**/*_test.go (see defaultCmdRoot and
// testFuncRoots), because a real test enforcer in internal/proposal,
// internal/generator, or cmd/hotam is just as load-bearing regardless of
// which directory it happens to live in. Mechanism #2 (the check_* literal ->
// tests map) stays scoped to internal/invariants via defaultInvariantsDir,
// because check_* string literals appear as real enforcer references only
// there; elsewhere (gate_test.go, ontology/query fixtures, cmd/hotam tests)
// they appear as TEST FIXTURE DATA, and widening the check_ scan to those
// would make fake names like "check_full" / "check_nonexistent_fake_check"
// falsely resolve. See resolveOne.
func defaultInternalRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Join(filepath.Dir(file), "..")
}

// defaultCmdRoot returns the cmd/ directory (a sibling of internal/, both
// children of the repo root). It is the second root for the Test*-name half
// of resolution (mechanism #1) — see defaultInternalRoot's doc comment for
// why widening mechanism #1 to include cmd/ is safe: mechanism #1 matches
// real `func Test<Name>(...)` declarations via Go AST parsing, never string
// literals, so cmd/hotam's *_test.go files (which contain no check_*-shaped
// string fixture data — verified during the widening that added this
// function) carry no fixture-pollution risk analogous to mechanism #2's.
// Mechanism #2 is NOT widened to cmd/ for that same reason stated the other
// way around: its risk model (string-literal matching) DOES apply there in
// principle, so it stays scoped to internal/invariants only.
func defaultCmdRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "cmd")
}

// testFuncRoots returns every root directory mechanism #1 (Test*-name
// resolution) walks: internal/ and cmd/ (HotamSpec's own tree — the only
// real roots the engine can independently verify by scanning its own
// checkout). Both buildScan and TestFuncNames call this so the two
// consumers can never drift on which roots count.
//
// A domain's own directory tree is deliberately NOT scanned here: the
// engine only trusts Go test functions it can find under its own internal/
// and cmd/ trees (plus, in the future, an authored spec/ root), never a
// generated or domain-local tree it cannot independently verify was
// produced honestly. See docs history for task #214 (which had widened this
// to a consumer domain's gen/go output) and its reversal (gen-code and the
// gen/go trust shift were removed entirely — the resolver no longer has any
// branch that trusts generated code).
func testFuncRoots() []string {
	return []string{defaultInternalRoot(), defaultCmdRoot()}
}

// buildScan constructs the resolver's combined view: the check_ literal map
// comes from internal/invariants only (scanTestDir), and the Test* function
// name set comes from ALL internal/**/*_test.go and cmd/**/*_test.go
// (walkTestFuncs over testFuncRoots). This split is what makes mechanism #1
// repo-wide while keeping mechanism #2 free of fixture pollution — see
// defaultInternalRoot and defaultCmdRoot.
func buildScan(domainDir string, session *ExecutionSession) (*testScan, error) {
	invScan, err := scanTestDir(defaultInvariantsDir(), session)
	if err != nil {
		return nil, err
	}
	funcSet := make(map[string]struct{})
	for _, root := range testFuncRoots() {
		if err := walkTestFuncs(root, funcSet, session, runsHere); err != nil {
			return nil, err
		}
	}
	return &testScan{checkToTests: invScan.checkToTests, testFuncs: funcSet}, nil
}

// TestFuncNames returns the set of every top-level Test* function name found
// under internal/**/*_test.go and cmd/**/*_test.go. This is the Test*-name
// half (mechanism #1) of the enforced_by resolver that selectFromRequirement
// / resolveOne use. It is the shared resolution primitive that
// check_enforced_by_resolvable reuses, so the two consumers (gate's targeted
// test selection and the invariant's resolvability audit) can never drift on
// what counts as a real Go test enforcer. The check_* half is NOT included
// here: each consumer answers it differently (gate via the literal map from
// internal/invariants, the invariant via its own All registry), so only the
// genuinely shared Test* name set is exposed.
//
// domainDir is accepted for backward API compatibility with callers that
// resolve a --domain path (ontology.Graph.DomainDir) but is otherwise
// unused: the resolver scans only HotamSpec's own internal/ and cmd/ trees,
// never a domain-local or generated tree (see testFuncRoots).
func TestFuncNames(domainDir string) (result map[string]struct{}, err error) {
	session := NewExecutionSession()
	defer func() { err = errors.Join(err, session.Close()) }()
	return session.TestFuncNames(domainDir)
}

func (session *ExecutionSession) TestFuncNames(domainDir string) (map[string]struct{}, error) {
	if err := session.begin(); err != nil {
		return nil, err
	}
	defer session.users.Done()
	funcSet := make(map[string]struct{})
	for _, root := range testFuncRoots() {
		if err := walkTestFuncs(root, funcSet, session, func(string) bool { return true }); err != nil {
			return nil, err
		}
	}
	return funcSet, nil
}

// runsHere reports whether go builds the file on this platform (its _windows suffix
// and build tags). A test left out exists, but selecting it here would run nothing.
func runsHere(path string) bool {
	match, err := build.Default.MatchFile(filepath.Dir(path), filepath.Base(path))
	return err == nil && match
}

// walkTestFuncs walks root recursively and collects every top-level Test*
// function name from *_test.go files into funcSet. It deliberately does NOT
// collect check_ string literals — those are handled per-directory by
// scanTestFile (scoped to invariants) to avoid fixture pollution.
func walkTestFuncs(root string, funcSet map[string]struct{}, session *ExecutionSession, take func(path string) bool) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") || !take(path) {
			return nil
		}
		return collectTestFuncNames(path, funcSet, session)
	})
}

// collectTestFuncNames uses this invocation's content-exact AST owner.
func collectTestFuncNames(path string, funcSet map[string]struct{}, session *ExecutionSession) error {
	parsed, err := session.parseTestFile(path)
	if err != nil {
		return err
	}
	for _, name := range parsed.testFuncs {
		funcSet[name] = struct{}{}
	}
	return nil
}

func keysSorted(set map[string]struct{}) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func entryNoun(n int) string {
	if n == 1 {
		return "entry"
	}
	return "entries"
}
