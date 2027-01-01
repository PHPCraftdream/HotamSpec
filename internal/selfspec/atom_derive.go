package selfspec

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// DiscoverAtoms runs only for the explicit `self_executing_atoms` trigger and
// records each authored model package once. Rule/case artifacts additionally
// require `conformance.rule_cases`; that permission never enables scanning.
// Registry values provide identity, lifecycle, and authored metadata overrides.
// specRoot indexes Go source (engine root for self-hosting domains); the
// manifest.json itself lives next to the graph, in domainDir.
func DiscoverAtoms(specRoot, domainDir string, overrides *registry.Registry[ontology.Requirement]) (*registry.Registry[ontology.Requirement], error) {
	return discoverAtoms(specRoot, domainDir, overrides, nil)
}

// DiscoverAtomsFor is DiscoverAtoms for the domain of g, in g's execution
// session when it carries one.
func DiscoverAtomsFor(g *ontology.Graph, overrides *registry.Registry[ontology.Requirement]) (*registry.Registry[ontology.Requirement], error) {
	return discoverAtoms(gate.SpecRootForGraph(g), g.DomainDir, overrides, g.InvocationState)
}

func discoverAtoms(specRoot, domainDir string, overrides *registry.Registry[ontology.Requirement], invocation any) (*registry.Registry[ontology.Requirement], error) {
	manifest, err := loader.LoadManifest(filepath.Join(domainDir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	if !manifest.SelfExecutingAtoms {
		return overrides, nil
	}
	sourceGraph := &ontology.Graph{
		DomainDir: specRoot, SelfHosting: manifest.SelfHosting,
		SelfExecutingAtoms: true,
		// §14 root-module opt-in: the package list and explicit recorder
		// import path drive the source index layout (empty list = consumer
		// spec/model layout, unchanged).
		SelfExecutingAtomPackages: manifest.SelfExecutingAtomPackages,
		AtomRecorderImportPath:    manifest.AtomRecorderImportPath,
		Languages:                 manifest.Languages, DefaultLanguage: manifest.DefaultLanguage,
		Conformance:     manifest.Conformance,
		InvocationState: invocation,
	}
	snapshot, err := gate.CollectAtomExecutionSnapshot(sourceGraph)
	if err != nil {
		return nil, err
	}
	return discoverAtomsFromSnapshot(specRoot, manifest, overrides, snapshot)
}

// DiscoverAtomsFromSnapshot projects recorder output already collected for
// this invocation; it never starts another package run.
func DiscoverAtomsFromSnapshot(specRoot, domainDir string, overrides *registry.Registry[ontology.Requirement], snapshot *gate.AtomExecutionSnapshot) (*registry.Registry[ontology.Requirement], error) {
	manifest, err := loader.LoadManifest(filepath.Join(domainDir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	return discoverAtomsFromSnapshot(specRoot, manifest, overrides, snapshot)
}

func discoverAtomsFromSnapshot(specRoot string, manifest *loader.DomainManifest, overrides *registry.Registry[ontology.Requirement], snapshot *gate.AtomExecutionSnapshot) (*registry.Registry[ontology.Requirement], error) {
	if !manifest.SelfExecutingAtoms {
		return overrides, nil
	}
	if snapshot == nil {
		return nil, fmt.Errorf("atom discovery requires an execution snapshot")
	}
	if snapshot.SourceErr != nil {
		return nil, snapshot.SourceErr
	}
	if snapshot.DiscoveryErr != nil {
		return nil, snapshot.DiscoveryErr
	}
	sources := snapshot.SourceIndex
	if sources == nil {
		return nil, fmt.Errorf("atom discovery snapshot has no source index")
	}
	d := &atomDiscovery{
		specRoot: specRoot, manifest: manifest, overrides: overrides, snapshot: snapshot, sources: sources,
		defaults:      atomDefaults(manifest),
		packages:      map[string]string{},
		tests:         map[string]map[string]string{},
		expectedTests: map[string]bool{}, recordedTests: map[string]bool{},
		proofOrder: map[string]proofSeq{}, scenarioTests: map[string][]string{}, recordedStory: map[string][]string{}, constants: map[string]map[string]string{},
		byID: map[string]int{}, factValues: map[string]gate.AtomStep{}, usedOverrides: map[string]bool{}, evidenceLinks: map[string][]string{},
		caseByID: map[string]ontology.CaseDefinition{}, caseAtoms: map[string]map[string]bool{},
	}
	for _, step := range []func() error{d.scanTests, d.readRecordings, d.checkAllRecorded, d.linkEvidence} {
		if err := step(); err != nil {
			return nil, err
		}
	}
	return d.registry()
}

// atomDiscovery turns the recordings of one snapshot into requirements: the
// authored tests give the order, the recordings the text and the links, the
// registry what an author overrides.
type atomDiscovery struct {
	specRoot  string
	manifest  *loader.DomainManifest
	overrides *registry.Registry[ontology.Requirement]
	snapshot  *gate.AtomExecutionSnapshot
	sources   *gate.AtomSourceIndex
	defaults  loader.AtomDefaults

	dirs          []string
	packages      map[string]string            // package -> one of its files, for messages
	tests         map[string]map[string]string // package -> test -> file
	expectedTests map[string]bool
	recordedTests map[string]bool
	// The authored narrative order of Fact/Holds calls: test files keep their
	// package order, TestXxx functions follow source order, proofs inside a test
	// follow call order. A Holds relation sits at its own call site, so evidence
	// Facts nested in its arguments follow it.
	proofOrder        map[string]proofSeq
	hasRuleCaseOption bool
	// Requirement ID of every NewScenario call -> the tests that make it: a
	// scenario that would be in no text is refused, not silently left out.
	scenarioTests map[string][]string
	recordedStory map[string][]string          // the same as the run recorded it, with the subtests
	unnamedStory  []string                     // tests whose story gets its ID at run time
	constants     map[string]map[string]string // directory and package -> its string constants

	atoms         []discoveredAtom
	byID          map[string]int
	factValues    map[string]gate.AtomStep // what each fact was first executed with
	usedOverrides map[string]bool
	evidenceLinks map[string][]string
	caseByID      map[string]ontology.CaseDefinition
	caseAtoms     map[string]map[string]bool
}

type discoveredAtom struct {
	r        ontology.Requirement
	position string
}

func atomDefaults(manifest *loader.DomainManifest) loader.AtomDefaults {
	defaults := loader.AtomDefaults{Owner: manifest.Director, Status: "SETTLED"}
	if manifest.AtomDefaults != nil {
		defaults = *manifest.AtomDefaults
		if defaults.Owner == "" {
			defaults.Owner = manifest.Director
		}
		if defaults.Status == "" {
			defaults.Status = "SETTLED"
		}
	}
	return defaults
}

// scanTests reads the authored tests of every atom package.
func (d *atomDiscovery) scanTests() error {
	for dir := range d.snapshot.TestFiles {
		if snapshotDirAllowed(dir, d.manifest.SelfExecutingAtomPackages) {
			d.dirs = append(d.dirs, dir)
		}
	}
	sort.Strings(d.dirs)
	for _, dir := range d.dirs {
		file := d.snapshot.PackageFiles[dir]
		if file == "" {
			return fmt.Errorf("atom package %s has test references but no package file", dir)
		}
		d.packages[dir] = file
		d.tests[dir] = d.snapshot.TestFiles[dir]
		testFiles := make([]string, 0, len(d.tests[dir]))
		seenFiles := make(map[string]bool, len(d.tests[dir]))
		for _, testFile := range d.tests[dir] {
			if !seenFiles[testFile] {
				testFiles = append(testFiles, testFile)
				seenFiles[testFile] = true
			}
		}
		sort.Strings(testFiles)
		for _, testFile := range testFiles {
			if err := d.scanTestFile(dir, testFile, true); err != nil {
				return err
			}
		}
		// A story may have a file of its own, with no atom in it.
		others, err := fsio.Files(filepath.Join(d.specRoot, filepath.FromSlash(dir)), "", "_test.go")
		if err != nil {
			return err
		}
		for _, other := range others {
			if testFile := dir + "/" + filepath.Base(other); !seenFiles[testFile] {
				if err := d.scanTestFile(dir, testFile, false); err != nil {
					return err
				}
			}
		}
	}
	if err := d.scanOtherPackages(); err != nil {
		return err
	}
	if d.hasRuleCaseOption && (d.manifest.Conformance == nil || !d.manifest.Conformance.RuleCases) {
		return fmt.Errorf("hotamspec.WithCase requires conformance.rule_cases (add \"conformance\": {\"rule_cases\": true} to the domain's manifest.json)")
	}
	return nil
}

// scanOtherPackages looks for stories in the packages of the model without any atom.
func (d *atomDiscovery) scanOtherPackages() error {
	roots := d.manifest.SelfExecutingAtomPackages
	if len(roots) == 0 {
		roots = []string{"spec/model"}
	}
	seen := map[string]bool{}
	for _, dir := range d.dirs {
		seen[dir] = true
	}
	for _, root := range roots {
		err := filepath.WalkDir(filepath.Join(d.specRoot, filepath.FromSlash(root)), func(path string, entry fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil {
				return err
			}
			name := entry.Name()
			if entry.IsDir() {
				if name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
					return filepath.SkipDir // go looks for no package there
				}
				return nil
			}
			rel, err := filepath.Rel(d.specRoot, path)
			if err != nil {
				return err
			}
			dir := filepath.ToSlash(filepath.Dir(rel))
			if seen[dir] || !strings.HasSuffix(name, "_test.go") {
				return nil
			}
			return d.scanTestFile(dir, dir+"/"+name, false)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func addStory(stories map[string][]string, id, test string) {
	if !slices.Contains(stories[id], test) {
		stories[id] = append(stories[id], test)
	}
}

// storiesOf are the tests that tell about id: as the run recorded them, by the source
// where it did not run them.
func (d *atomDiscovery) storiesOf(id string) []string {
	stories := slices.Clone(d.recordedStory[id])
	for _, test := range d.scenarioTests[id] {
		if !slices.ContainsFunc(stories, func(recorded string) bool { return rootTest(recorded) == test }) {
			stories = append(stories, test)
		}
	}
	return stories
}

// rootTest cuts the subtests off file:test/subtest.
func rootTest(reference string) string {
	file, test, _ := gate.ParseFileColonSymbol(reference)
	root, _, _ := strings.Cut(test, "/")
	return file + ":" + root
}

func (d *atomDiscovery) scanTestFile(dir, testFile string, atoms bool) error {
	fset := token.NewFileSet()
	path := filepath.Join(d.specRoot, filepath.FromSlash(testFile))
	if here, err := gate.BuildsHere(path); err != nil || !here {
		return err // its tests do not run here
	}
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return err
	}
	recorderAliases, testingAliases := d.testImports(f)
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isAtomTest(fn, testingAliases) {
			continue
		}
		ids, err := d.scenarioIDs(fn, recorderAliases, dir, f.Name.Name)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if id != "" {
				addStory(d.scenarioTests, id, testFile+":"+fn.Name.Name)
			} else if d.tests[dir][fn.Name.Name] != testFile {
				d.unnamedStory = append(d.unnamedStory, testFile+":"+fn.Name.Name) // no run says what it is about
			}
		}
		if !atoms {
			continue
		}
		mapped, recorded := d.tests[dir][fn.Name.Name]
		if !recorded && !callsAtomRecorder(fn, recorderAliases) {
			// A plain test or a scenario-only test: it records no atom, so
			// it is not in the snapshot map and proves no atom here.
			continue
		}
		if mapped != testFile {
			return fmt.Errorf("snapshot test map for %s is inconsistent at %s", fn.Name.Name, testFile)
		}
		d.proofOrder[testFile+":"+fn.Name.Name] = d.proofSequence(fset, fn, testFile, recorderAliases)
	}
	return nil
}

// testImports finds the names under which a test file imports the recorder and testing.
func (d *atomDiscovery) testImports(f *ast.File) (recorderAliases, testingAliases map[string]bool) {
	recorderPath := d.sources.RecorderImportPath
	if recorderPath == "" {
		recorderPath = d.manifest.AtomRecorderImportPath
	}
	return gate.RecorderNames(f, recorderPath), gate.TestingNames(f)
}

// proofSequence lists the recorder calls of one test in source order.
func (d *atomDiscovery) proofSequence(fset *token.FileSet, fn *ast.FuncDecl, testFile string, recorderAliases map[string]bool) proofSeq {
	seq := proofSeq{fnOffset: fset.Position(fn.Pos()).Offset}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		fun := call.Fun
		if indexed, ok := fun.(*ast.IndexExpr); ok {
			fun = indexed.X
		}
		sel, ok := fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		qualifier, ok := sel.X.(*ast.Ident)
		if !ok || !recorderAliases[qualifier.Name] {
			return true
		}
		if sel.Sel.Name == "WithCase" {
			d.hasRuleCaseOption = true
		}

		if sel.Sel.Name == "Fact" || sel.Sel.Name == "Holds" {
			d.expectedTests[testFile+":"+fn.Name.Name] = true
			if len(call.Args) > 1 {
				subject := ast.Unparen(call.Args[1])
				if subjectSel, ok := subject.(*ast.SelectorExpr); ok {
					seq.sites = append(seq.sites, proofSite{
						method: subjectSel.Sel.Name,
						offset: fset.Position(call.Pos()).Offset,
					})
				}
			}
		}
		return true
	})
	return seq
}

// readRecordings turns every recorded atom of every package into a requirement.
func (d *atomDiscovery) readRecordings() error {
	for _, dir := range d.dirs {
		result, found := d.snapshot.PackageRuns[dir]
		if !found {
			return fmt.Errorf("atom package %s was not recorded in the shared snapshot", dir)
		}
		if result.Skipped || result.Err != nil || result.CompileFailed || !result.Passed {
			return fmt.Errorf("atom recording %s failed or skipped: %+v", d.packages[dir], result.TestRunResult)
		}
		atomArtifacts := make([]gate.AtomArtifact, len(result.Artifacts))
		for i, raw := range result.Artifacts {
			a, err := gate.DecodeAtomArtifact(raw.RawJSON)
			if err != nil {
				return err
			}
			atomArtifacts[i] = a
		}
		callOffsets := rankAtomCallOffsets(atomArtifacts, d.proofOrder, d.tests[dir])
		for ai, a := range atomArtifacts {
			if a.Mode == "" {
				// An id computed at run time is known from the record only.
				test, _, _ := strings.Cut(a.Test, "/")
				if file := d.tests[dir][test]; file != "" {
					addStory(d.recordedStory, a.ReqID, file+":"+a.Test)
				}
				continue
			}
			if err := d.addArtifact(dir, a, callOffsets, ai); err != nil {
				return err
			}
		}
	}
	return nil
}

// addArtifact derives one requirement from one recording.
func (d *atomDiscovery) addArtifact(dir string, a gate.AtomArtifact, callOffsets map[int]int, ai int) error {
	if a.Mode == "rule" && (d.manifest.Conformance == nil || !d.manifest.Conformance.RuleCases) {
		return fmt.Errorf("rule atom %s requires conformance.rule_cases (add \"conformance\": {\"rule_cases\": true} to the domain's manifest.json)", a.ReqID)
	}
	claimTexts, err := d.sources.DeriveClaims(a)
	if err != nil {
		return err
	}
	primaryLanguage := d.manifest.DefaultLanguage
	if primaryLanguage == "" && len(d.manifest.Languages) == 1 {
		primaryLanguage = d.manifest.Languages[0]
	}
	claim, ok := claimTexts[primaryLanguage]
	if !ok {
		return fmt.Errorf("atom %s has no primary claim for language %q", a.ReqID, primaryLanguage)
	}
	test := a.Test
	if test == "" {
		return fmt.Errorf("atom %s artifact omits executed test identity", a.ReqID)
	}
	rootTest := strings.SplitN(test, "/", 2)[0]
	file := d.tests[dir][rootTest]
	if file == "" {
		return fmt.Errorf("atom %s has unresolved test %q", a.ReqID, test)
	}
	d.recordedTests[file+":"+rootTest] = true
	links, position, err := d.subjectLinks(a, ai, file, rootTest, callOffsets)
	if err != nil {
		return err
	}
	r := ontology.Requirement{
		ID: a.ReqID, Claim: claim, Owner: d.defaults.Owner, Status: d.defaults.Status,
		Why: d.defaults.Why, CreatedAt: d.defaults.CreatedAt, SettledAt: d.defaults.SettledAt,
		ImplementedBy: links, VerifiedBy: []string{file + ":" + rootTest},
		Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE",
		// Provenance marker: ONLY discovery sets this; the registry-
		// override merge below overrides specific fields but never
		// resets it, so the marker survives renames/overrides.
		AtomDiscovered: true,
	}
	if len(d.manifest.Languages) > 0 {
		r.ClaimTexts = claimTexts
	}
	if a.Mode == "rule" {
		r.AtomKind = "rule"
		caseDef, err := a.CaseDefinition(file + ":" + test)
		if err != nil {
			return err
		}
		d.caseByID[caseDef.ID], err = registerCaseDescriptor(d.caseByID, *caseDef)
		if err != nil {
			return err
		}
		if d.caseAtoms[caseDef.ID] == nil {
			d.caseAtoms[caseDef.ID] = map[string]bool{}
		}
		r.Cases = []ontology.CaseDefinition{*caseDef}
	}
	if err := d.applyOverride(&r, a, links, claim); err != nil {
		return err
	}
	for i := range r.Cases {
		if r.Cases[i].ID == "" {
			continue
		}
		r.Cases[i], err = registerCaseDescriptor(d.caseByID, r.Cases[i])
		if err != nil {
			return err
		}
		if d.caseAtoms[r.Cases[i].ID] == nil {
			d.caseAtoms[r.Cases[i].ID] = map[string]bool{}
		}
		d.caseAtoms[r.Cases[i].ID][r.ID] = true
	}
	if err := d.mergeAtom(r, position); err != nil {
		return err
	}
	if err := d.sameValue(a); err != nil {
		return err
	}
	if a.Mode == "holds" || a.Mode == "rule" {
		d.evidenceLinks[r.ID] = appendUnique(d.evidenceLinks[r.ID], links[1:]...)
	}
	return nil
}

// subjectLinks resolves the methods a recording ran and the place of the atom in
// the narrative: its first proof call site, for Holds the Holds call itself.
func (d *atomDiscovery) subjectLinks(a gate.AtomArtifact, ai int, file, rootTest string, callOffsets map[int]int) (links []string, position string, err error) {
	links = make([]string, 0, len(a.Steps))
	seen := map[string]bool{}
	for _, step := range a.Steps {
		source, err := d.sources.Resolve(step.Subject)
		if err != nil {
			return nil, "", err
		}
		link := source.Link()
		if !seen[link] {
			links = append(links, link)
			seen[link] = true
		}
		if position == "" {
			// Narrative order: the atom sits at its first proof call
			// site (for Holds -- at the Holds call itself, before its
			// nested evidence Facts), keyed by test file, TestXxx
			// source order, and call order. Falls back to the test
			// declaration when the subject is not statically resolvable.
			method := source.Symbol
			if i := strings.LastIndex(method, "."); i >= 0 {
				method = method[i+1:]
			}
			seq := d.proofOrder[file+":"+rootTest]
			callOffset := seq.fnOffset
			if ranked, ok := callOffsets[ai]; ok {
				callOffset = ranked
			} else {
				for _, site := range seq.sites {
					if site.method == method {
						callOffset = site.offset
						break
					}
				}
			}
			position = fmt.Sprintf("%s:%09d:%09d", file, seq.fnOffset, callOffset)
		}
	}
	return links, position, nil
}

// applyOverride completes r from the one registry entry written for its method.
func (d *atomDiscovery) applyOverride(r *ontology.Requirement, a gate.AtomArtifact, links []string, claim string) error {
	var matches []ontology.Requirement
	for _, override := range d.overrides.All() {
		if override.Status == "REJECTED" {
			continue
		}
		match := override.ID == r.ID
		if len(override.ImplementedBy) > 0 {
			match = override.ImplementedBy[0] == links[0]
		}
		if match {
			matches = append(matches, override)
		}
	}
	if len(matches) > 1 {
		return fmt.Errorf("multiple registry overrides for %s", r.ID)
	}
	if len(matches) == 1 {
		o := matches[0]
		d.usedOverrides[o.ID] = true
		if o.Claim != "" && o.Claim != claim {
			return fmt.Errorf("atom %s explicit Claim conflicts with derived claim", o.ID)
		}
		if o.AtomKind != "" && o.AtomKind != r.AtomKind {
			return fmt.Errorf("atom %s explicit AtomKind conflicts with recorded mode", o.ID)
		}
		if len(o.ClaimTexts) > 0 && !reflect.DeepEqual(o.ClaimTexts, r.ClaimTexts) {
			return fmt.Errorf("atom %s explicit ClaimTexts conflict with derived claims", o.ID)
		}
		r.ID = o.ID
		if a.Mode == "rule" && len(r.Cases) > 0 && len(r.Cases[0].AtomIDs) > 0 && !containsString(r.Cases[0].AtomIDs, r.ID) {
			return fmt.Errorf("case %s does not include overridden atom %s", r.Cases[0].ID, r.ID)
		}
		if o.Owner != "" {
			r.Owner = o.Owner
		}
		if o.Status != "" {
			r.Status = o.Status
		}
		if o.Why != "" {
			r.Why = o.Why
		}
		if o.CreatedAt != "" {
			r.CreatedAt = o.CreatedAt
		}
		if o.SettledAt != "" {
			r.SettledAt = o.SettledAt
		}
		r.Assumptions = o.Assumptions
		r.Relations = o.Relations
		r.SourceRefs = o.SourceRefs
		r.SourceLinks = o.SourceLinks
		r.Coverage = o.Coverage
		r.Summary = o.Summary
		if o.MTag != "" {
			r.MTag = o.MTag
		}
		if o.Enforcement != "" {
			r.Enforcement = o.Enforcement
		}
		if o.Enforceability != "" {
			r.Enforceability = o.Enforceability
		}
		r.EnforcedBy = o.EnforcedBy
		r.ClauseLinks = o.ClauseLinks
		r.Strength = o.Strength
		r.Applicability = o.Applicability
		r.Precedence = o.Precedence
		r.Topic = o.Topic
		if len(o.Cases) > 0 {
			merged, err := mergeCaseDefinitions(r.Cases, o.Cases)
			if err != nil {
				return fmt.Errorf("atom %s registry cases: %w", o.ID, err)
			}
			r.Cases = merged
		}
	}
	return nil
}

// sameValue refuses a fact executed with two values that read alike, as one sentence
// would then stand for both.
func (d *atomDiscovery) sameValue(a gate.AtomArtifact) error {
	if a.Mode != "fact" || len(a.Steps) == 0 {
		return nil
	}
	first, seen := d.factValues[a.ReqID]
	if !seen {
		d.factValues[a.ReqID] = a.Steps[0]
		return nil
	}
	if first.Exact == a.Steps[0].Exact {
		return nil
	}
	return fmt.Errorf("atom %s was executed with two different values that both read %q (an empty list and a list with an empty text, say): give every call of this method WithCase (rule mode), or check it against a single value", a.ReqID, first.Value)
}

// mergeAtom adds r, or joins it with the same atom proven by another test.
func (d *atomDiscovery) mergeAtom(r ontology.Requirement, position string) error {
	if idx, ok := d.byID[r.ID]; ok {
		old := &d.atoms[idx].r
		if old.Claim != r.Claim || !reflect.DeepEqual(old.ClaimTexts, r.ClaimTexts) ||
			old.AtomKind != r.AtomKind || len(old.ImplementedBy) == 0 || len(r.ImplementedBy) == 0 ||
			old.ImplementedBy[0] != r.ImplementedBy[0] {
			return fmt.Errorf("%s", atomConflictMessage(*old, r))
		}
		old.VerifiedBy = appendUnique(old.VerifiedBy, r.VerifiedBy...)
		old.ImplementedBy = appendUnique(old.ImplementedBy, r.ImplementedBy...)
		var err error
		old.Cases, err = mergeCaseDefinitions(old.Cases, r.Cases)
		if err != nil {
			return fmt.Errorf("atom %s: %w", r.ID, err)
		}
		// The atom keeps the earliest narrative position across all its
		// proving tests, so ordering stays deterministic regardless of
		// artifact file-name order.
		if position < d.atoms[idx].position {
			d.atoms[idx].position = position
		}
	} else {
		d.byID[r.ID] = len(d.atoms)
		d.atoms = append(d.atoms, discoveredAtom{r: r, position: position})
	}
	return nil
}

// checkAllRecorded refuses a test that calls the recorder but recorded nothing.
func (d *atomDiscovery) checkAllRecorded() error {
	expectedTestNames := make([]string, 0, len(d.expectedTests))
	for test := range d.expectedTests {
		expectedTestNames = append(expectedTestNames, test)
	}
	sort.Strings(expectedTestNames)
	for _, test := range expectedTestNames {
		if !d.recordedTests[test] {
			return fmt.Errorf("atom test %s produced no recording (skipped or not executed)", test)
		}
	}
	return nil
}

// linkEvidence names the atoms of each case and connects a relation with the
// atoms that support it.
func (d *atomDiscovery) linkEvidence() error {
	for i := range d.atoms {
		for j := range d.atoms[i].r.Cases {
			caseDef := &d.atoms[i].r.Cases[j]
			if len(caseDef.AtomIDs) != 0 {
				continue
			}
			for id := range d.caseAtoms[caseDef.ID] {
				caseDef.AtomIDs = append(caseDef.AtomIDs, id)
			}
			sort.Strings(caseDef.AtomIDs)
		}
	}
	// Supporting atoms remain independent requirements. Structural dependency
	// edges connect shared-test proofs without changing authored_links semantics.
	primaryIDs := map[string]string{}
	for _, a := range d.atoms {
		if len(a.r.ImplementedBy) > 0 {
			primaryIDs[a.r.ImplementedBy[0]] = a.r.ID
		}
	}
	for i := range d.atoms {
		for _, link := range d.evidenceLinks[d.atoms[i].r.ID] {
			target, ok := primaryIDs[link]
			if !ok {
				return fmt.Errorf("atom %s supporting evidence %s has no independently recorded requirement", d.atoms[i].r.ID, link)
			}
			relation := ontology.Relation{Kind: "depends_on", Target: target}
			found := false
			for _, old := range d.atoms[i].r.Relations {
				if old == relation {
					found = true
					break
				}
			}
			if !found {
				d.atoms[i].r.Relations = append(d.atoms[i].r.Relations, relation)
			}
		}
	}
	return nil
}

// registry returns the atoms in narrative order, then the entries of the
// registry that are not atoms.
func (d *atomDiscovery) registry() (*registry.Registry[ontology.Requirement], error) {
	sort.SliceStable(d.atoms, func(i, j int) bool { return d.atoms[i].position < d.atoms[j].position })
	out := registry.New[ontology.Requirement]()
	for i, a := range d.atoms {
		a.r.DeclOrder = i + 1
		out.MustRegister(a.r.ID, a.r)
	}
	var unmatched []string
	for _, o := range d.overrides.All() {
		if o.Status == "REJECTED" {
			if _, exists := out.Get(o.ID); exists {
				return nil, fmt.Errorf("rejected requirement %s still has an executed atom", o.ID)
			}
			out.MustRegister(o.ID, o)
		} else if d.usedOverrides[o.ID] {
			continue
		} else if gate.AtomLinkShaped(o.ImplementedBy) {
			unmatched = append(unmatched, fmt.Sprintf("%s (%s)", o.ID, o.ImplementedBy[0]))
		} else {
			// Hand-authored requirement (self-hosting pilot): legacy
			// entries implement via package-level invariant funcs (no
			// method dot) and pass through unchanged; only overrides whose
			// implemented_by names a method must keep an executed atom.
			if atom, taken := out.Get(o.ID); taken {
				return nil, fmt.Errorf("requirement %s is written by hand (implemented_by %s) and recorded as an atom (%s): give one of them another ID, or point the hand-written one at the method to override the atom",
					o.ID, strings.Join(o.ImplementedBy, ", "), strings.Join(atom.ImplementedBy, ", "))
			}
			out.MustRegister(o.ID, o)
		}
	}
	if len(unmatched) > 0 {
		return nil, fmt.Errorf("registry override has no executed atom: %s; after a rename point its ImplementedBy at the new method, or declare the ID REJECTED with replaces on its successor", strings.Join(unmatched, ", "))
	}
	for _, test := range d.unnamedStory {
		if !slices.ContainsFunc(out.All(), func(r ontology.Requirement) bool { return tellsAbout(r, test, false) }) {
			return nil, fmt.Errorf("the scenario in %s gets its requirement ID at run time, so nothing says which generated text it belongs to: write the ID as a literal or a constant, or name the test in verified_by of a requirement", test)
		}
	}
	ids := slices.Collect(maps.Keys(d.scenarioTests))
	ids = append(ids, slices.Collect(maps.Keys(d.recordedStory))...)
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		tests := d.storiesOf(id)
		r, known := out.Get(id)
		if !known {
			return nil, fmt.Errorf("scenario %s (recorded by %s) belongs to no requirement: it would appear in no generated text. Give it a Fact/Holds atom with the same ID, point it at an existing requirement ID, or remove it", id, strings.Join(tests, ", "))
		}
		if r.Status == "REJECTED" {
			continue
		}
		for _, test := range tests {
			if !tellsAbout(*r, test, slices.Contains(d.recordedStory[id], test)) {
				return nil, fmt.Errorf("scenario %s in %s would appear in no generated text: %s is read from other tests (%s). Tell it in a test that records the atom, name the test in verified_by of a requirement written by hand, or remove it",
					id, test, id, strings.Join(r.VerifiedBy, ", "))
			}
		}
	}
	return out, nil
}

// tellsAbout reports whether the text of r is read from test: a link takes its test
// with the subtests. Of a test known by its source alone any subtest may be meant.
func tellsAbout(r ontology.Requirement, test string, recorded bool) bool {
	links := slices.Clone(r.VerifiedBy)
	for _, example := range r.Cases {
		links = append(links, example.Test)
	}
	return slices.ContainsFunc(links, func(link string) bool {
		link = strings.TrimSpace(link)
		return link == test || strings.HasPrefix(test, link+"/") || !recorded && rootTest(link) == test
	})
}

// proofSite is one Fact/Holds call in a test's AST: the subject selector's
// method name and the call's byte offset.
type proofSite struct {
	method string
	offset int
}

// proofSeq is one TestXxx function's narrative skeleton: the function's byte
// offset and its proof call sites in source order.
type proofSeq struct {
	fnOffset int
	sites    []proofSite
}

// rankAtomCallOffsets maps artifact indexes to the byte offset of the
// Fact/Holds call that produced them. The recorder writes every atom artifact
// from a t.Cleanup registered at call time and cleanups run last-in-first-out,
// so within one test scope the artifact write order is the exact reverse of
// the call order, and subtest scopes complete before their parent. Artifacts
// are replayed scope by scope in reverse, root scope last -- the exact call
// order for straight-line tests -- and the i-th call of a method name attaches
// to the i-th same-name call site in source order, so same-named methods of
// different receiver types bind to their own call sites instead of all
// claiming the first one. The names are only the join key between a bound
// method and its static selector; the ORDER comes from the recorder's write
// stream, never from the names themselves.
func rankAtomCallOffsets(artifacts []gate.AtomArtifact, proofOrder map[string]proofSeq, testFiles map[string]string) map[int]int {
	type scopeArtifacts struct {
		test  string
		index []int
	}
	arrival := map[string][]scopeArtifacts{}
	for i, a := range artifacts {
		if a.Mode == "" || len(a.Steps) == 0 {
			continue
		}
		root := strings.SplitN(a.Test, "/", 2)[0]
		groups := arrival[root]
		if len(groups) == 0 || groups[len(groups)-1].test != a.Test {
			groups = append(groups, scopeArtifacts{test: a.Test})
			arrival[root] = groups
		}
		group := &groups[len(groups)-1]
		group.index = append(group.index, i)
	}
	offsets := make(map[int]int)
	for root, groups := range arrival {
		seq, ok := proofOrder[testFiles[root]+":"+root]
		if !ok || len(seq.sites) == 0 {
			continue
		}
		byName := map[string][]int{}
		for _, site := range seq.sites {
			byName[site.method] = append(byName[site.method], site.offset)
		}
		var callOrder []int
		rootScope := -1
		for gi, group := range groups {
			if group.test == root {
				rootScope = gi
				continue
			}
			for j := len(group.index) - 1; j >= 0; j-- {
				callOrder = append(callOrder, group.index[j])
			}
		}
		if rootScope >= 0 {
			for j := len(groups[rootScope].index) - 1; j >= 0; j-- {
				callOrder = append(callOrder, groups[rootScope].index[j])
			}
		}
		seen := map[string]int{}
		for _, i := range callOrder {
			subject := artifacts[i].Steps[0].Subject
			method := subject[strings.LastIndexByte(subject, '.')+1:]
			sites := byName[method]
			if len(sites) == 0 {
				continue
			}
			n := seen[method]
			seen[method] = n + 1
			offsets[i] = sites[n%len(sites)]
		}
	}
	return offsets
}

// snapshotDirAllowed filters snapshot package dirs: the consumer spec/model
// layout when no root-module package list is declared, otherwise only the
// listed packages (recursively). An empty list keeps the old filter verbatim.
func snapshotDirAllowed(dir string, packages []string) bool {
	if len(packages) == 0 {
		return dir == "spec/model" || strings.HasPrefix(dir, "spec/model/")
	}
	for _, pkg := range packages {
		if dir == pkg || strings.HasPrefix(dir, pkg+"/") {
			return true
		}
	}
	return false
}

func appendUnique(dst []string, values ...string) []string {
	for _, value := range values {
		found := false
		for _, old := range dst {
			if old == value {
				found = true
				break
			}
		}
		if !found {
			dst = append(dst, value)
		}
	}
	return dst
}

func mergeCaseDescriptor(existing, incoming ontology.CaseDefinition) (ontology.CaseDefinition, error) {
	if existing.ID == "" || incoming.ID == "" || existing.ID != incoming.ID {
		return ontology.CaseDefinition{}, fmt.Errorf("case descriptor IDs do not match")
	}
	out := existing
	mergeString := func(name string, dst *string, src string) error {
		if *dst != "" && src != "" && *dst != src {
			return fmt.Errorf("case %s has conflicting %s", existing.ID, name)
		}
		if *dst == "" {
			*dst = src
		}
		return nil
	}
	if err := mergeString("test", &out.Test, incoming.Test); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if err := mergeString("profile", &out.Profile, incoming.Profile); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if err := mergeString("target", &out.Target, incoming.Target); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if err := mergeString("operation", &out.Operation, incoming.Operation); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if err := mergeString("producer", &out.Producer, incoming.Producer); err != nil {
		return ontology.CaseDefinition{}, err
	}
	mergeSlice := func(name string, dst any, src any, dstEmpty bool, srcEmpty bool) error {
		if !dstEmpty && !srcEmpty && !reflect.DeepEqual(dst, src) {
			return fmt.Errorf("case %s has conflicting %s", existing.ID, name)
		}
		return nil
	}
	if err := mergeSlice("atom_ids", out.AtomIDs, incoming.AtomIDs, len(out.AtomIDs) == 0, len(incoming.AtomIDs) == 0); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if len(out.AtomIDs) == 0 {
		out.AtomIDs = append([]string(nil), incoming.AtomIDs...)
	}
	if out.ClauseIDs != nil && incoming.ClauseIDs != nil && !reflect.DeepEqual(out.ClauseIDs, incoming.ClauseIDs) {
		return ontology.CaseDefinition{}, fmt.Errorf("case %s has conflicting clause_ids", existing.ID)
	}
	if out.ClauseIDs == nil && incoming.ClauseIDs != nil {
		out.ClauseIDs = make([]string, len(incoming.ClauseIDs))
		copy(out.ClauseIDs, incoming.ClauseIDs)
	}
	if err := mergeSlice("fixtures", out.Fixtures, incoming.Fixtures, len(out.Fixtures) == 0, len(incoming.Fixtures) == 0); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if len(out.Fixtures) == 0 {
		out.Fixtures = append([]ontology.FixtureRef(nil), incoming.Fixtures...)
	}
	if err := mergeSlice("conditions", out.Conditions, incoming.Conditions, len(out.Conditions) == 0, len(incoming.Conditions) == 0); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if len(out.Conditions) == 0 {
		out.Conditions = append([]ontology.ConditionEvidence(nil), incoming.Conditions...)
	}
	if err := mergeSlice("sides", out.Sides, incoming.Sides, len(out.Sides) == 0, len(incoming.Sides) == 0); err != nil {
		return ontology.CaseDefinition{}, err
	}
	if len(out.Sides) == 0 {
		out.Sides = append([]string(nil), incoming.Sides...)
	}
	if out.Input != nil && incoming.Input != nil && !ontology.EqualObservedValues(out.Input, incoming.Input) {
		return ontology.CaseDefinition{}, fmt.Errorf("case %s has conflicting input", existing.ID)
	}
	if out.Input == nil && incoming.Input != nil {
		out.Input = ontology.CloneObservedValue(incoming.Input)
	}
	if out.Expected != nil && incoming.Expected != nil && !ontology.EqualObservedValues(out.Expected, incoming.Expected) {
		return ontology.CaseDefinition{}, fmt.Errorf("case %s has conflicting expected value", existing.ID)
	}
	if out.Expected == nil && incoming.Expected != nil {
		out.Expected = ontology.CloneObservedValue(incoming.Expected)
	}
	if out.Selection != nil && incoming.Selection != nil && !reflect.DeepEqual(*out.Selection, *incoming.Selection) {
		return ontology.CaseDefinition{}, fmt.Errorf("case %s has conflicting selection", existing.ID)
	}
	if out.Selection == nil && incoming.Selection != nil {
		copy := *incoming.Selection
		out.Selection = &copy
	}
	return out, nil
}

func registerCaseDescriptor(byID map[string]ontology.CaseDefinition, caseDef ontology.CaseDefinition) (ontology.CaseDefinition, error) {
	if caseDef.ID == "" {
		return ontology.CaseDefinition{}, fmt.Errorf("rule case has empty ID")
	}
	if old, exists := byID[caseDef.ID]; exists {
		merged, err := mergeCaseDescriptor(old, caseDef)
		if err != nil {
			return ontology.CaseDefinition{}, err
		}
		byID[caseDef.ID] = merged
		return merged, nil
	}
	byID[caseDef.ID] = caseDef
	return caseDef, nil
}

func mergeCaseDefinitions(dst, additions []ontology.CaseDefinition) ([]ontology.CaseDefinition, error) {
	out := append([]ontology.CaseDefinition(nil), dst...)
	byID := make(map[string]int, len(out)+len(additions))
	for i, caseDef := range out {
		if caseDef.ID == "" {
			return nil, fmt.Errorf("case definition has empty ID")
		}
		if _, exists := byID[caseDef.ID]; exists {
			return nil, fmt.Errorf("case %s is duplicated in requirement", caseDef.ID)
		}
		byID[caseDef.ID] = i
	}
	for _, caseDef := range additions {
		if caseDef.ID == "" {
			return nil, fmt.Errorf("case definition has empty ID")
		}
		if i, exists := byID[caseDef.ID]; exists {
			merged, err := mergeCaseDescriptor(out[i], caseDef)
			if err != nil {
				return nil, err
			}
			out[i] = merged
			continue
		}
		byID[caseDef.ID] = len(out)
		out = append(out, caseDef)
	}
	return out, nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// scenarioIDs are the requirement IDs of the hotamspec.NewScenario(t, id, ...) calls
// in fn, where id is made of literals and constants. Any other id is not known before
// the test runs, and is "" here: see readRecordings.
func (d *atomDiscovery) scenarioIDs(fn *ast.FuncDecl, recorderAliases map[string]bool, dir, pkg string) (ids []string, err error) {
	if fn.Body == nil {
		return nil, nil
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "NewScenario" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); !ok || !recorderAliases[id.Name] {
			return true
		}
		id, constErr := d.textOf(call.Args[1], dir, pkg)
		err = errors.Join(err, constErr)
		ids = append(ids, id)
		return true
	})
	return ids, err
}

// textOf is the string expr stands for, "" where only the run knows it.
func (d *atomDiscovery) textOf(expr ast.Expr, dir, pkg string) (string, error) {
	switch expr := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return d.constantOf(expr, dir, pkg)
	case *ast.BinaryExpr:
		left, leftErr := d.textOf(expr.X, dir, pkg)
		right, rightErr := d.textOf(expr.Y, dir, pkg)
		if expr.Op != token.ADD || left == "" || right == "" {
			return "", errors.Join(leftErr, rightErr)
		}
		return left + right, errors.Join(leftErr, rightErr)
	default:
		return stringLiteral(expr), nil
	}
}

// constantOf is the string constant name stands for where it is used. The parser
// binds a name to its declaration in the file; what it leaves unbound may be a
// constant of another file of the package.
func (d *atomDiscovery) constantOf(name *ast.Ident, dir, pkg string) (string, error) {
	if name.Obj != nil {
		spec, ok := name.Obj.Decl.(*ast.ValueSpec)
		if !ok || name.Obj.Kind != ast.Con {
			return "", nil
		}
		return constantValue(spec, name.Name), nil
	}
	key := dir + ":" + pkg
	if d.constants[key] == nil {
		constants, err := packageConstants(filepath.Join(d.specRoot, filepath.FromSlash(dir)), pkg)
		if err != nil {
			return "", err
		}
		d.constants[key] = constants
	}
	return d.constants[key][name.Name], nil
}

func constantValue(spec *ast.ValueSpec, name string) string {
	for i, declared := range spec.Names {
		if declared.Name == name && i < len(spec.Values) {
			return stringLiteral(spec.Values[i])
		}
	}
	return ""
}

// packageConstants are those of the files that are built here.
func packageConstants(dir, pkg string) (map[string]string, error) {
	values := map[string]string{}
	paths, err := fsio.Files(dir, "", ".go")
	if err != nil {
		return nil, err
	}
	for _, path := range paths {
		if here, err := gate.BuildsHere(path); err != nil {
			return nil, err
		} else if !here {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if f.Name.Name != pkg {
			continue
		}
		for _, decl := range f.Decls {
			constants, ok := decl.(*ast.GenDecl)
			if !ok || constants.Tok != token.CONST {
				continue
			}
			for _, spec := range constants.Specs {
				for _, name := range spec.(*ast.ValueSpec).Names {
					values[name.Name] = constantValue(spec.(*ast.ValueSpec), name.Name)
				}
			}
		}
	}
	return values, nil
}

func stringLiteral(expr ast.Expr) string {
	if lit, ok := ast.Unparen(expr).(*ast.BasicLit); ok && lit.Kind == token.STRING {
		if value, err := strconv.Unquote(lit.Value); err == nil {
			return value
		}
	}
	return ""
}

// callsAtomRecorder reports whether fn's body records an atom through one of the
// recorder import aliases (hotamspec.Fact or hotamspec.Holds). A test that only
// builds a scenario, or only asserts, records no atom and is not an atom test.
func callsAtomRecorder(fn *ast.FuncDecl, recorderAliases map[string]bool) bool {
	if fn.Body == nil {
		return false
	}
	found := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if found {
			return false
		}
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && recorderAliases[id.Name] && (sel.Sel.Name == "Fact" || sel.Sel.Name == "Holds") {
			found = true
		}
		return !found
	})
	return found
}

func isAtomTest(fn *ast.FuncDecl, testingAliases map[string]bool) bool {
	if fn.Recv != nil || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Test") || fn.Type.TypeParams != nil || (fn.Type.Results != nil && len(fn.Type.Results.List) > 0) {
		return false
	}
	suffix := strings.TrimPrefix(fn.Name.Name, "Test")
	if suffix != "" && unicode.IsLower([]rune(suffix)[0]) {
		return false
	}
	if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}
	param := fn.Type.Params.List[0]
	if len(param.Names) > 1 {
		return false
	}
	pointer, ok := param.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	selector, ok := pointer.X.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "T" {
		return false
	}
	qualifier, ok := selector.X.(*ast.Ident)
	return ok && testingAliases[qualifier.Name]
}

// atomConflictMessage says WHY two discoveries of the same atom ID disagree
// and what to change. The usual cause is two types with the same name and the
// same method name in different packages: both derive R-<type>-<method>.
func atomConflictMessage(first, second ontology.Requirement) string {
	if len(first.ImplementedBy) > 0 && len(second.ImplementedBy) > 0 && first.ImplementedBy[0] != second.ImplementedBy[0] {
		return fmt.Sprintf("atom %s is produced by two different methods, %s and %s: the same type name and method name in two packages derive the same ID — rename the type or the method in one of them",
			first.ID, first.ImplementedBy[0], second.ImplementedBy[0])
	}
	if first.Claim != second.Claim || !reflect.DeepEqual(first.ClaimTexts, second.ClaimTexts) {
		return fmt.Sprintf("atom %s has conflicting legacy executed values (its sentence reads %q in one call and %q in another): a Fact without WithCase writes its value into the sentence — give every call of this method WithCase (rule mode) to keep the doc comment as the one sentence, or check it against a single value", first.ID, first.Claim, second.Claim)
	}
	if first.AtomKind != second.AtomKind {
		return fmt.Sprintf("atom %s is recorded as %q and as %q: use either Fact/Holds without WithCase or with it for every call of this method, not both", first.ID, first.AtomKind, second.AtomKind)
	}
	return fmt.Sprintf("atom %s is recorded twice without a resolvable implementing method", first.ID)
}
