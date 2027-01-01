// Package gaps reads the atoms of a self-executing atom domain and puts, per
// requirement, what an agent needs to judge it at a glance on one card: the
// claim, the method with its phrase, the helpers it calls and the examples a
// fresh run recorded. Each card also carries hints about what those examples
// leave out: a branch no example reaches, a yes/no rule shown on one side only,
// a threshold without examples on both sides of the edge, a value of an
// enumeration that no example uses, a case that does not show its input.
//
// It is advisory, like confront: it lives outside internal/invariants, never
// blocks and never judges. A hint is a question for the agent, and through the
// agent for the analyst. A gap the business has not decided is asked, never
// filled with an invented value.
package gaps

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Hint codes.
const (
	CodeNoExamples = "no-examples"
	CodeUncovered  = "uncovered"
	CodeOneAnswer  = "one-answer"
	CodeBoundary   = "boundary"
	CodeEnumUnseen = "enum-unseen"
	CodeNoInput    = "no-input"
	CodeExampleLaw = "example-as-law"
)

// Example is one recorded run of the atom.
type Example struct {
	Test  string `json:"test"`
	Case  string `json:"case,omitempty"`
	Input string `json:"input,omitempty"`
	Value string `json:"value"`
	Pass  bool   `json:"pass"`
}

// Hint is one thing the examples leave out.
type Hint struct {
	Code string `json:"code"`
	// Ref is "file:line" when the hint points at a line of code.
	Ref  string `json:"ref,omitempty"`
	Text string `json:"text"`
}

// Card is one atom requirement, read at a glance.
type Card struct {
	ID       string    `json:"id"`
	Claim    string    `json:"claim"`
	Atom     string    `json:"atom"`
	Source   string    `json:"source"`
	Helpers  []string  `json:"helpers,omitempty"`
	Tests    []string  `json:"tests"`
	Examples []Example `json:"examples"`
	// Narratives are the titles of the Given/When/Then scenarios recorded for
	// this requirement next to its atom examples.
	Narratives []string `json:"narratives,omitempty"`
	Hints      []Hint   `json:"hints"`
	// Problem is set when a verifying test did not run cleanly; the coverage
	// hints are then left out, since an aborted run proves nothing about reach.
	Problem string `json:"problem,omitempty"`
}

// Note reports a requested requirement that has no card.
type Note struct {
	ID   string `json:"id,omitempty"`
	Text string `json:"text"`
}

// Report is the result of one Collect call.
type Report struct {
	Cards []Card `json:"cards"`
	Notes []Note `json:"notes,omitempty"`
}

// Options selects the atoms to read. With neither IDs nor Changed, every atom
// requirement of the domain is read.
type Options struct {
	IDs []string
	// Changed, when set, selects the atoms whose method, helpers or verifying
	// test file it reports as changed (it receives absolute paths).
	Changed func(absPath string) bool
}

type testRef struct{ file, name string }

func (t testRef) String() string { return t.file + ":" + t.name }

type atomReq struct {
	req     ontology.Requirement
	pkg     *gate.PackageFuncs
	dir     string
	atom    *gate.PackageFunc
	helpers []*gate.PackageFunc
	tests   []testRef
	runs    []*runOutcome
}

type runKey struct {
	test     testRef
	coverRel string
}

type runOutcome struct {
	artifacts []artifact
	blocks    []gate.CoverageBlock
	problem   string
}

// artifact is the part of a recorded atom artifact the cards read.
type artifact struct {
	ReqID   string `json:"req_id"`
	Test    string `json:"test"`
	Title   string `json:"title"`
	Mode    string `json:"mode"`
	Verdict string `json:"verdict"`
	Case    *struct {
		ID string `json:"id"`
	} `json:"case"`
	CaseInput *ontology.ObservedValue `json:"case_input"`
	Steps     []struct {
		Kind         string `json:"kind"`
		Subject      string `json:"subject"`
		Value        string `json:"value"`
		Input        string `json:"input"`
		Observations []struct {
			RawInput  *ontology.ObservedValue `json:"raw_input"`
			RawActual *ontology.ObservedValue `json:"raw_actual"`
		} `json:"observations"`
	} `json:"steps"`
}

func (a artifact) actual() *ontology.ObservedValue {
	for _, s := range a.Steps {
		for _, o := range s.Observations {
			if o.RawActual != nil {
				return o.RawActual
			}
		}
	}
	return nil
}

// boolAnswer is the atom's yes/no answer: from the typed value in rule mode,
// from the rendered value otherwise (fact and holds record no typed actual).
func (a artifact) boolAnswer() (bool, bool) {
	if v := a.actual(); v != nil && v.Bool != nil {
		return *v.Bool, true
	}
	if len(a.Steps) == 0 {
		return false, false
	}
	switch a.Steps[len(a.Steps)-1].Value {
	case "true":
		return true, true
	case "false":
		return false, true
	}
	return false, false
}

// nilAnswer reports whether the atom answered a nil error.
func (a artifact) nilAnswer() (isNil, known bool) {
	if v := a.actual(); v != nil {
		return v.Kind == "null", true
	}
	if len(a.Steps) == 0 {
		return false, false
	}
	return a.Steps[len(a.Steps)-1].Value == "<nil>", true
}

func (a artifact) hasInput() bool {
	if a.CaseInput != nil {
		return true
	}
	for _, s := range a.Steps {
		if s.Input != "" {
			return true
		}
		for _, o := range s.Observations {
			if o.RawInput != nil {
				return true
			}
		}
	}
	return false
}

// Collect reads the selected atom requirements of g. It runs each verifying
// test once, with coverage of the atom's package, in a fresh execution
// session; it never writes to the domain.
func Collect(g *ontology.Graph, opts Options) (Report, error) {
	var rep Report
	if !g.SelfExecutingAtoms {
		rep.Notes = append(rep.Notes, Note{Text: "hotam gaps reads self-executing atom domains only (manifest self_executing_atoms: true)"})
		return rep, nil
	}
	specRoot := gate.SpecRootForGraph(g)
	all, notAtoms, err := loadAtoms(g, specRoot)
	if err != nil {
		return rep, err
	}
	selected, notes := selectAtoms(g, all, notAtoms, specRoot, opts)
	rep.Notes = append(rep.Notes, notes...)
	if len(selected) == 0 {
		rep.Cards = []Card{}
		return rep, nil
	}
	users := helperUsers(all)
	needed := neededAtoms(selected, all, users)
	if err := runTests(specRoot, needed); err != nil {
		return rep, err
	}
	for _, a := range selected {
		card, err := buildCard(specRoot, a, users)
		if err != nil {
			return rep, err
		}
		rep.Cards = append(rep.Cards, card)
	}
	return rep, nil
}

func loadAtoms(g *ontology.Graph, specRoot string) ([]*atomReq, map[string]bool, error) {
	pkgs := map[string]*gate.PackageFuncs{}
	notAtoms := map[string]bool{}
	var out []*atomReq
	caseTests := testsOfCases(g)
	for _, r := range g.Requirements {
		if r.Status == "REJECTED" {
			continue
		}
		var found *atomReq
		for _, ref := range r.ImplementedBy {
			file, symbol, ok := splitRef(ref)
			if !ok || !strings.HasSuffix(file, ".go") {
				continue
			}
			dir := filepath.Join(specRoot, filepath.FromSlash(filepath.ToSlash(filepath.Dir(file))))
			pkg, seen := pkgs[dir]
			if !seen {
				if _, err := os.Stat(dir); err != nil {
					pkgs[dir] = nil
					continue
				}
				pkg, err := gate.LoadPackageFuncs(specRoot, dir)
				if err != nil {
					return nil, nil, err
				}
				pkgs[dir] = pkg
			}
			pkg = pkgs[dir]
			if pkg == nil {
				continue
			}
			if pf := pkg.Lookup(symbol); pf != nil && pf.Atom && pf.Ref == ref {
				found = &atomReq{req: r, pkg: pkg, dir: dir, atom: pf}
				break
			}
		}
		if found == nil {
			notAtoms[r.ID] = true
			continue
		}
		for _, v := range slices.Concat(r.VerifiedBy, caseTests[r.ID]) {
			file, name, ok := splitRef(v)
			if !ok || !strings.HasSuffix(file, "_test.go") {
				continue
			}
			if test := (testRef{file, name}); !slices.Contains(found.tests, test) {
				found.tests = append(found.tests, test)
			}
		}
		found.tests = withoutCovered(found.tests)
		out = append(out, found)
	}
	// The atoms of requirements stop the helper walk, as in the mirror pair: a
	// documented method that no requirement names is a helper like any other.
	atomRefs := mirror.AtomRefs(g)
	for _, pkg := range pkgs {
		if pkg != nil {
			pkg.LimitAtomsTo(atomRefs)
		}
	}
	for _, a := range out {
		a.helpers = a.pkg.Helpers(a.atom)
	}
	return out, notAtoms, nil
}

// testsOfCases are the tests of the cases of each atom. A case declared once is of
// every atom it names.
func testsOfCases(g *ontology.Graph) map[string][]string {
	tests := map[string][]string{}
	for _, r := range g.Requirements {
		if r.Status == "REJECTED" {
			continue
		}
		for _, definition := range r.Cases {
			for _, id := range dedupe(append([]string{r.ID}, definition.AtomIDs...)) {
				tests[id] = append(tests[id], definition.Test)
			}
		}
	}
	return tests
}

// withoutCovered drops a subtest whose test is there too: it runs with it. A subtest
// alone is run alone, so that its siblings lend it neither examples nor coverage.
func withoutCovered(tests []testRef) []testRef {
	return slices.DeleteFunc(slices.Clone(tests), func(t testRef) bool {
		return slices.ContainsFunc(tests, func(other testRef) bool {
			return other.file == t.file && strings.HasPrefix(t.name, other.name+"/")
		})
	})
}

// splitRef splits "file:symbol" at the first colon after the file's ".go".
func splitRef(ref string) (string, string, bool) {
	i := strings.Index(ref, ".go:")
	if i < 0 {
		return "", "", false
	}
	return ref[:i+3], ref[i+4:], ref[i+4:] != ""
}

func selectAtoms(g *ontology.Graph, all []*atomReq, notAtoms map[string]bool, specRoot string, opts Options) ([]*atomReq, []Note) {
	var notes []Note
	byID := map[string]*atomReq{}
	for _, a := range all {
		byID[a.req.ID] = a
	}
	if len(opts.IDs) > 0 {
		known := map[string]bool{}
		for _, r := range g.Requirements {
			known[r.ID] = true
		}
		var out []*atomReq
		seen := map[string]bool{}
		for _, id := range opts.IDs {
			if seen[id] {
				continue
			}
			seen[id] = true
			switch {
			case byID[id] != nil:
				out = append(out, byID[id])
			case notAtoms[id]:
				notes = append(notes, Note{ID: id, Text: "implemented_by names no atom-shaped method (a documented method with no parameters and one result)"})
			case known[id]:
				notes = append(notes, Note{ID: id, Text: "rejected requirement"})
			default:
				notes = append(notes, Note{ID: id, Text: "no such requirement"})
			}
		}
		return out, notes
	}
	if opts.Changed == nil {
		return all, nil
	}
	var out []*atomReq
	for _, a := range all {
		if changedAtom(specRoot, a, opts.Changed) {
			out = append(out, a)
		}
	}
	return out, nil
}

func changedAtom(specRoot string, a *atomReq, changed func(string) bool) bool {
	abs := func(rel string) string { return filepath.Join(specRoot, filepath.FromSlash(rel)) }
	if file, _, ok := splitRef(a.atom.Ref); ok && changed(abs(file)) {
		return true
	}
	for _, h := range a.helpers {
		if file, _, ok := splitRef(h.Ref); ok && changed(abs(file)) {
			return true
		}
	}
	for _, t := range a.tests {
		if changed(abs(t.file)) {
			return true
		}
	}
	return false
}

// helperUsers maps each helper to the atoms that reach it.
func helperUsers(all []*atomReq) map[*gate.PackageFunc][]*atomReq {
	users := map[*gate.PackageFunc][]*atomReq{}
	for _, a := range all {
		for _, h := range a.helpers {
			users[h] = append(users[h], a)
		}
	}
	return users
}

// neededAtoms adds to the selection every atom that shares a helper with it:
// a helper line counts as reached when any atom using the helper reaches it.
func neededAtoms(selected, all []*atomReq, users map[*gate.PackageFunc][]*atomReq) []*atomReq {
	in := map[*atomReq]bool{}
	var out []*atomReq
	add := func(a *atomReq) {
		if !in[a] {
			in[a] = true
			out = append(out, a)
		}
	}
	for _, a := range selected {
		add(a)
		for _, h := range a.helpers {
			for _, u := range users[h] {
				add(u)
			}
		}
	}
	return out
}

func runTests(specRoot string, atoms []*atomReq) error {
	runs := map[runKey]*runOutcome{}
	var keys []runKey
	for _, a := range atoms {
		file, _, _ := splitRef(a.atom.Ref)
		for _, t := range a.tests {
			k := runKey{test: t, coverRel: file}
			if runs[k] == nil {
				runs[k] = &runOutcome{}
				keys = append(keys, k)
			}
			a.runs = append(a.runs, runs[k])
		}
	}
	session := gate.NewExecutionSession()
	work := make(chan runKey)
	var wg sync.WaitGroup
	workers := runtime.NumCPU()
	if workers > len(keys) {
		workers = len(keys)
	}
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range work {
				*runs[k] = runOne(session, specRoot, k)
			}
		}()
	}
	for _, k := range keys {
		work <- k
	}
	close(work)
	wg.Wait()
	return session.Close()
}

func runOne(session *gate.ExecutionSession, specRoot string, k runKey) runOutcome {
	res := session.RunAtomTestRecording(specRoot, k.test.file, k.test.name, k.coverRel)
	verdict := res.ForTest(k.test.name)
	var out runOutcome
	switch {
	case verdict.CompileFailed:
		out.problem = k.test.String() + " does not compile"
	case verdict.Skipped:
		out.problem = k.test.String() + " was not run: " + verdict.InfraWarning
	case verdict.Err != nil:
		out.problem = k.test.String() + " did not run: " + firstLine(verdict.Err.Error())
	case !verdict.Passed:
		out.problem = k.test.String() + " fails"
	}
	recorded := append([]gate.RecordedArtifact(nil), res.Artifacts...)
	sort.SliceStable(recorded, func(i, j int) bool { return recorded[i].FileName < recorded[j].FileName })
	for _, raw := range recorded {
		var a artifact
		// A subtest may be skipped after its example passed.
		if err := json.Unmarshal(raw.RawJSON, &a); err == nil && !slices.Contains(res.TestVerdicts, gate.TestVerdict{Test: a.Test, Verdict: "skip"}) {
			out.artifacts = append(out.artifacts, a)
		}
	}
	out.blocks = gate.ParseCoverProfile(res.CoverProfile)
	return out
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func buildCard(specRoot string, a *atomReq, users map[*gate.PackageFunc][]*atomReq) (Card, error) {
	card := Card{ID: a.req.ID, Claim: a.req.Claim, Atom: a.atom.Ref, Examples: []Example{}, Hints: []Hint{}}
	src, err := funcSource(specRoot, a.pkg, a.atom)
	if err != nil {
		return card, err
	}
	card.Source = src
	for _, h := range a.helpers {
		card.Helpers = append(card.Helpers, h.Ref)
	}
	for _, t := range a.tests {
		card.Tests = append(card.Tests, t.String())
	}
	var problems []string
	var passing []artifact
	narratedCondition := false
	for i, run := range a.runs {
		if run.problem != "" {
			problems = append(problems, run.problem)
		}
		for _, art := range run.artifacts {
			// The test around an assigned subtest runs too; its records are its own.
			if own := a.tests[i].name; !a.records(specRoot, art) || art.Test != own && !strings.HasPrefix(art.Test, own+"/") {
				continue
			}
			switch art.Mode {
			case "fact", "holds", "rule":
			default:
				title := art.Title
				if title == "" {
					title = art.Test
				}
				card.Narratives = append(card.Narratives, title)
				for _, step := range art.Steps {
					narratedCondition = narratedCondition || step.Kind == "given" && art.Verdict == "pass"
				}
				continue
			}
			ex := Example{Test: art.Test, Pass: art.Verdict == "pass"}
			if art.Case != nil {
				ex.Case = art.Case.ID
			}
			if len(art.Steps) > 0 {
				step := art.Steps[len(art.Steps)-1]
				ex.Value, ex.Input = step.Value, step.Input
			}
			card.Examples = append(card.Examples, ex)
			if ex.Pass {
				passing = append(passing, art)
			}
		}
	}
	card.Problem = strings.Join(dedupe(problems), "; ")
	if len(passing) == 0 {
		if card.Problem == "" {
			card.Hints = append(card.Hints, Hint{Code: CodeNoExamples, Text: "no passing example of this atom was recorded: its verifying tests never call it through hotamspec.Fact or Holds"})
		}
		return card, nil
	}
	if card.Problem == "" {
		hints, err := uncoveredHints(specRoot, a, users)
		if err != nil {
			return card, err
		}
		card.Hints = append(card.Hints, hints...)
	}
	card.Hints = append(card.Hints, oneAnswerHints(a, passing)...)
	card.Hints = append(card.Hints, exampleLawHints(a, passing, narratedCondition)...)
	invariant, _ := invariantMarker(a.atom.Decl)
	tests, err := testBodies(specRoot, a.tests)
	if err != nil {
		return card, err
	}
	model := newPackageModel(a.pkg)
	if !invariant {
		// A law's comparison has no false side to show examples on.
		card.Hints = append(card.Hints, boundaryHints(a, model, tests)...)
	}
	card.Hints = append(card.Hints, enumHints(a, model, tests, passing)...)
	card.Hints = append(card.Hints, noInputHints(passing)...)
	return card, nil
}

// records: an atom is named by its method, as the requirement may have an id of its
// own; a story is named by the id.
func (a *atomReq) records(specRoot string, art artifact) bool {
	if art.Mode == "" || len(art.Steps) == 0 || art.Steps[0].Subject == "" {
		return art.ReqID == a.req.ID
	}
	return gate.SubjectIsMethod(specRoot, art.Steps[0].Subject, a.atom.Ref)
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// funcSource returns the method's source with its doc comment.
func funcSource(specRoot string, pkg *gate.PackageFuncs, pf *gate.PackageFunc) (string, error) {
	file, _, _ := splitRef(pf.Ref)
	data, err := os.ReadFile(filepath.Join(specRoot, filepath.FromSlash(file)))
	if err != nil {
		return "", err
	}
	start := pf.Decl.Pos()
	if pf.Decl.Doc != nil {
		start = pf.Decl.Doc.Pos()
	}
	from, to := pkg.Fset.Position(start).Offset, pkg.Fset.Position(pf.Decl.End()).Offset
	if from < 0 || to > len(data) || from > to {
		return "", fmt.Errorf("source range of %s is outside its file", pf.Ref)
	}
	return string(data[from:to]), nil
}

// uncoveredHints reports body lines no example reaches: atom lines against the
// atom's own examples, helper lines against the examples of every atom that
// uses the helper.
func uncoveredHints(specRoot string, a *atomReq, users map[*gate.PackageFunc][]*atomReq) ([]Hint, error) {
	var hints []Hint
	lines, err := zeroLines(specRoot, a.pkg, a.atom, a.runs)
	if err != nil {
		return nil, err
	}
	file, _, _ := splitRef(a.atom.Ref)
	for _, l := range lines {
		hints = append(hints, Hint{Code: CodeUncovered, Ref: fmt.Sprintf("%s:%d", file, l.line),
			Text: fmt.Sprintf("no example reaches this line of the atom: `%s`", l.text)})
	}
	for _, h := range a.helpers {
		var runs []*runOutcome
		for _, u := range users[h] {
			runs = append(runs, u.runs...)
		}
		if anyProblem(runs) {
			continue
		}
		lines, err := zeroLines(specRoot, a.pkg, h, runs)
		if err != nil {
			return nil, err
		}
		hfile, symbol, _ := splitRef(h.Ref)
		for _, l := range lines {
			hints = append(hints, Hint{Code: CodeUncovered, Ref: fmt.Sprintf("%s:%d", hfile, l.line),
				Text: fmt.Sprintf("no example of an atom using helper %s reaches this line: `%s`", symbol, l.text)})
		}
	}
	return hints, nil
}

func anyProblem(runs []*runOutcome) bool {
	for _, r := range runs {
		if r.problem != "" {
			return true
		}
	}
	return false
}

type sourceLine struct {
	line int
	text string
}

// zeroLines returns the first statement line of every coverage block inside
// pf's body that no run executed.
func zeroLines(specRoot string, pkg *gate.PackageFuncs, pf *gate.PackageFunc, runs []*runOutcome) ([]sourceLine, error) {
	file, _, _ := splitRef(pf.Ref)
	abs := filepath.Join(specRoot, filepath.FromSlash(file))
	root, ok := gate.ModuleRoot(filepath.Dir(abs))
	if !ok {
		return nil, nil
	}
	importPath, err := gate.ImportPathForFile(root, abs)
	if err != nil {
		return nil, err
	}
	from := pkg.Fset.Position(pf.Decl.Body.Lbrace).Line
	to := pkg.Fset.Position(pf.Decl.Body.Rbrace).Line
	type span struct {
		start, end int
		columns    string
	}
	counts := map[span]int{}
	var order []span
	for _, run := range runs {
		for _, b := range run.blocks {
			if b.File != importPath || b.StartLine < from || b.EndLine > to {
				continue
			}
			s := span{b.StartLine, b.EndLine, b.Span}
			if _, seen := counts[s]; !seen {
				order = append(order, s)
			}
			counts[s] += b.Count
		}
	}
	if len(order) == 0 {
		return nil, nil
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return nil, err
	}
	src := strings.Split(string(data), "\n")
	text := func(n int) string {
		if n < 1 || n > len(src) {
			return ""
		}
		return strings.TrimSpace(src[n-1])
	}
	sort.SliceStable(order, func(i, j int) bool { return order[i].start < order[j].start })
	var out []sourceLine
	seen := map[int]bool{}
	for _, s := range order {
		if counts[s] > 0 {
			continue
		}
		line := s.start
		if t := text(line); s.end > s.start && (strings.HasSuffix(t, "{") || strings.HasSuffix(t, ":")) {
			line++
		}
		if !seen[line] {
			seen[line] = true
			out = append(out, sourceLine{line, text(line)})
		}
	}
	return out, nil
}

func resultTypeName(fn *ast.FuncDecl) string {
	if fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return ""
	}
	if id, ok := fn.Type.Results.List[0].Type.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func hasNotPhrase(fn *ast.FuncDecl) bool {
	if fn.Doc == nil {
		return false
	}
	for _, c := range fn.Doc.List {
		if strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(c.Text, "//")), "not:") {
			return true
		}
	}
	return false
}

// InvariantDirective marks a law: no example can answer false, and none is
// asked for.
const InvariantDirective = gate.InvariantDirective

func invariantMarker(fn *ast.FuncDecl) (marked, misspelled bool) { return gate.InvariantMarker(fn) }

// exampleLawHints flags an atom whose claim reads as a law although it was seen
// only on the objects its bare examples built.
func exampleLawHints(a *atomReq, passing []artifact, narratedCondition bool) []Hint {
	bare := false
	for _, art := range passing {
		bare = bare || art.Mode == "fact" || art.Mode == "holds"
	}
	if !bare || narratedCondition || !a.pkg.ExampleAsLaw(a.atom) {
		return nil
	}
	return []Hint{{Code: CodeExampleLaw, Text: "the claim reads as a law, but it was seen only on the object(s) the examples built and the text does not show them: make the examples rule cases (hotamspec.WithCase with WithInput), narrate the condition (a scenario with Given), or mark the method " + InvariantDirective + " if it holds for every object"}}
}

// oneAnswerHints flags a yes/no or success/failure atom shown on one side only.
func oneAnswerHints(a *atomReq, passing []artifact) []Hint {
	invariant, misspelled := invariantMarker(a.atom.Decl)
	var hints []Hint
	if misspelled {
		hints = append(hints, Hint{Code: CodeOneAnswer, Text: "write the invariant marker as the Go directive `" + InvariantDirective + "` (no space after //, nothing after it), or it becomes part of the phrase"})
	}
	return append(hints, answerSideHints(a, passing, invariant)...)
}

func answerSideHints(a *atomReq, passing []artifact, invariant bool) []Hint {
	switch resultTypeName(a.atom.Decl) {
	case "bool":
		var trues, falses int
		for _, art := range passing {
			answer, known := art.boolAnswer()
			if !known {
				return nil
			}
			if answer {
				trues++
			} else {
				falses++
			}
		}
		switch {
		case invariant && falses > 0:
			return []Hint{{Code: CodeOneAnswer, Text: fmt.Sprintf("marked %s (a law that always holds), but %d example(s) answer false: drop the marker or the examples", InvariantDirective, falses)}}
		case invariant:
			return nil
		case falses == 0:
			text := "every example answers true: none shows when the answer is false (hotamspec.Expect(false))"
			if hasNotPhrase(a.atom.Decl) {
				text += "; the `not:` phrase is never shown"
			}
			text += "; if it is a law that holds for every input, mark it " + InvariantDirective
			return []Hint{{Code: CodeOneAnswer, Text: text}}
		case trues == 0:
			return []Hint{{Code: CodeOneAnswer, Text: "every example answers false: none shows when the answer is true"}}
		}
	case "error":
		var nils, errs int
		for _, art := range passing {
			isNil, known := art.nilAnswer()
			if !known {
				return nil
			}
			if isNil {
				nils++
			} else {
				errs++
			}
		}
		switch {
		case nils == 0:
			return []Hint{{Code: CodeOneAnswer, Text: "every example fails: none shows the case that succeeds (nil error)"}}
		case errs == 0:
			return []Hint{{Code: CodeOneAnswer, Text: "every example succeeds: none shows the case that fails"}}
		}
	}
	return nil
}

// noInputHints flags rule cases that do not show what went in.
func noInputHints(passing []artifact) []Hint {
	var rules, bare int
	for _, art := range passing {
		if art.Mode != "rule" {
			continue
		}
		rules++
		if !art.hasInput() {
			bare++
		}
	}
	if bare == 0 {
		return nil
	}
	return []Hint{{Code: CodeNoInput, Text: fmt.Sprintf("%d of %d cases carry no hotamspec.WithInput: the generated text shows the answer without what went in", bare, rules)}}
}
