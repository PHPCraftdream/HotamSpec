package main

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/evidence"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// projections.go is the one description of what a domain's generated files are.
// gen-spec writes them; the freshness checks compare against them. Nothing here writes.

type projectedFile struct {
	path    string
	content []byte
	key     string // localized renderer's output key
}

// projection is what the files of one domain are rendered from.
type projection struct {
	g                              *ontology.Graph
	layout                         docbundle.Layout
	domainDir, domainName          string
	repoRoot, genDir, claudeMDPath string
	today, profile                 string
	violations                     []invariants.Violation // publication flavor
}

// newProjection resolves an empty profile from the domain's manifest.
func newProjection(g *ontology.Graph, domainDir, claudeMDPath, today, profile string) (projection, error) {
	layout, err := docbundle.NewLayout(g.Languages, g.DefaultLanguage)
	if err != nil {
		return projection{}, err
	}
	if profile == "" {
		profile = loader.ResolveGenProfile(graphPathForDomain(domainDir))
	}
	return projection{
		g: g, layout: layout,
		domainDir: domainDir, domainName: domainNameFromDir(domainDir),
		repoRoot: repoRootForDomain(domainDir), genDir: filepath.Join(domainDir, "docs", "gen"),
		claudeMDPath: claudeMDPath, today: today, profile: profile,
	}, nil
}

// publishedProjection is what the freshness checks render a loaded domain from,
// fed the publication flavor of this pass's phase-one violations.
func publishedProjection(g *ontology.Graph, claudeMDPath, today string, prior []invariants.Violation) (projection, error) {
	p, err := newProjection(g, g.DomainDir, claudeMDPath, today, "")
	p.violations = invariants.PublicationViolationsFromPhaseOne(prior)
	return p, err
}

func (p projection) consumer() bool { return p.profile == loader.GenProfileConsumer }

func (p projection) localized() bool { return len(p.g.Languages) > 0 }

// frameworkDir is the project-shared framework/ directory (sibling of domains/).
func (p projection) frameworkDir() string { return filepath.Join(p.repoRoot, "framework") }

func (p projection) defaultLanguage() string {
	if len(p.layout.Languages) == 1 && p.layout.DefaultLanguage == "" {
		return p.layout.Languages[0]
	}
	return p.layout.DefaultLanguage
}

func (p projection) override(g *ontology.Graph) *generator.ViolationsOverride {
	return &generator.ViolationsOverride{For: g, Violations: p.violations}
}

// charCount is the resident-crystal rune count every live-state block embeds:
// a fixpoint computed from the graph, never read from a committed CLAUDE.md.
func (p projection) charCount() (int, error) {
	graphs := map[string]*ontology.Graph{p.domainName: p.g}
	return generator.ComputeCrystalCharCountFixpointWithViolations(p.g, p.domainName, p.repoRoot, graphs, p.today, p.consumer(), p.override(p.g), p.claudeMDPath)
}

// crystalText is the boot crystal in language as written at path, without the notes tail.
func (p projection) crystalText(language, path string) (string, error) {
	view := *p.g
	view.RenderLanguage = language
	graphs := map[string]*ontology.Graph{p.domainName: &view}
	override := p.override(&view)
	count, err := generator.ComputeCrystalCharCountFixpointWithViolations(&view, p.domainName, p.repoRoot, graphs, p.today, p.consumer(), override, path)
	if err != nil {
		return "", err
	}
	return generator.RenderClaudeMDFromTemplateWithViolations(&view, p.domainName, p.repoRoot, count, graphs, p.today, p.consumer(), override, path), nil
}

// crystalFiles are the boot crystals of every language, hand-written ones left out.
func (p projection) crystalFiles() ([]projectedFile, error) {
	if p.claudeMDPath == "" {
		return nil, nil
	}
	var files []projectedFile
	paths := localizedCrystalPaths(p.layout, p.claudeMDPath)
	for _, language := range p.layout.LanguagesForViews() {
		primary := !p.localized() || language == p.defaultLanguage()
		path := p.claudeMDPath
		if !primary {
			path = paths[language]
			if err := validateLocalizedCrystalTarget(path); err != nil {
				return nil, err
			}
		}
		text, err := p.crystalText(language, path)
		if err != nil {
			return nil, err
		}
		targets := []string{path}
		if primary {
			targets = crystalGroup(p.claudeMDPath)
		}
		outputs, contents := crystalOutputs(targets, text)
		for i := range outputs {
			files = append(files, projectedFile{path: outputs[i], content: contents[i]})
		}
	}
	return files, nil
}

// bundleInputs is what a gen-spec run collects before rendering.
type bundleInputs struct {
	includeSpec bool
	specDocs    map[string]string
	evidence    *evidence.Report // nil: no report views
}

type bundle struct {
	files []projectedFile // in write order, paths cleaned
	notes []string        // hand-written files left out
}

// buildProjections renders every file a gen-spec run writes. It writes nothing.
func buildProjections(p projection, in bundleInputs) (bundle, error) {
	var out bundle
	if in.includeSpec {
		if err := validateSpecOutputTargets(p.genDir, in.specDocs); err != nil {
			return bundle{}, fmt.Errorf("gen-spec: refusing SPEC output collision: %w", err)
		}
	}
	seen := make(map[string]bool)
	add := func(files []projectedFile) error {
		for _, file := range files {
			file.path = filepath.Clean(file.path)
			if isAuthoredFrameworkFile(p.frameworkDir(), file.path) {
				out.notes = append(out.notes, fmt.Sprintf("note: %s is hand-written; left untouched. %s", file.path, authoredAdvice(file.path)))
				continue
			}
			if seen[file.path] {
				return fmt.Errorf("generated bundle contains duplicate output path %s", file.path)
			}
			seen[file.path] = true
			out.files = append(out.files, file)
		}
		return nil
	}

	docs, err := p.genDocFiles(in.includeSpec, in.specDocs)
	if err != nil {
		return bundle{}, err
	}
	if err := add(docs); err != nil {
		return bundle{}, err
	}
	charCount, err := p.charCount()
	if err != nil {
		return bundle{}, err
	}
	if p.localized() {
		specDocsForRepoMap := in.specDocs
		if !in.includeSpec {
			specDocsForRepoMap, err = existingSpecDocsForLanguageViews(p.genDir, p.layout)
			if err != nil {
				return bundle{}, fmt.Errorf("read existing SPEC views: %w", err)
			}
		}
		localized, err := p.localizedDocuments(specDocsForRepoMap)
		if err != nil {
			return bundle{}, fmt.Errorf("gen-spec: %w", err)
		}
		if err := p.validateLocalizedTargets(localized); err != nil {
			return bundle{}, err
		}
		if err := add(localized); err != nil {
			return bundle{}, err
		}
		if err := add(filesUnder(p.genDir, in.specDocs)); err != nil {
			return bundle{}, err
		}
	}
	if in.evidence != nil {
		files, documents, err := p.evidenceFiles(*in.evidence)
		if err != nil {
			return bundle{}, fmt.Errorf("gen-spec: render localized evidence reports: %w", err)
		}
		if err := validateEvidenceDocumentTargets(p.domainDir, documents); err != nil {
			return bundle{}, fmt.Errorf("gen-spec: refusing evidence report collision: %w", err)
		}
		if err := add(files); err != nil {
			return bundle{}, err
		}
	}
	if err := add(p.pulseFiles(charCount)); err != nil {
		return bundle{}, err
	}
	graphFiles, err := p.graphJSONFiles()
	if err != nil {
		return bundle{}, err
	}
	if err := add(graphFiles); err != nil {
		return bundle{}, err
	}
	if err := add(p.selfDocFiles()); err != nil {
		return bundle{}, err
	}
	out.notes = append(out.notes, authoredCrystalNotes(p.claudeMDPath, p.repoRoot)...)
	crystals, err := p.crystalFiles()
	if err != nil {
		return bundle{}, err
	}
	if err := add(crystals); err != nil {
		return bundle{}, err
	}
	return out, nil
}

type unownedOutputError struct {
	key string
	err error
}

func (e unownedOutputError) Error() string {
	return fmt.Sprintf("localized output %q: %v", e.key, e.err)
}
func (e unownedOutputError) Unwrap() error { return e.err }

// localizedDocuments are the per-language views of an explicit language set.
func (p projection) localizedDocuments(specDocs map[string]string) ([]projectedFile, error) {
	documents, err := generator.BuildLocalizedDocumentsWithSnapshotAndCrystalPathsForProfile(p.g, p.domainName, p.repoRoot, p.today, p.violations, specDocs, localizedCrystalPaths(p.layout, p.claudeMDPath), p.profile)
	if err != nil {
		return nil, fmt.Errorf("render localized documents: %w", err)
	}
	var files []projectedFile
	for _, key := range sortedKeys(documents) {
		path, err := docbundle.ResolveOutputPath(p.repoRoot, p.domainDir, key)
		if err != nil {
			return nil, unownedOutputError{key, err}
		}
		files = append(files, projectedFile{path, []byte(documents[key]), key})
	}
	return escapeDocs(files), nil
}

// validateLocalizedTargets refuses to replace an authored file with a localized view.
func (p projection) validateLocalizedTargets(files []projectedFile) error {
	for _, file := range files {
		language, localized := docbundle.LocalizedOutputLanguage(file.key)
		if !localized && !p.layout.Multilingual() {
			language, localized = localizedLayoutBaseLanguage(p.layout)
		}
		if localized && !isAuthoredFrameworkFile(p.frameworkDir(), file.path) {
			if err := validateLocalizedRendererTarget(file.path, language); err != nil {
				return err
			}
		}
	}
	return nil
}

// filesUnder turns relative keys into files under base, in key order.
func filesUnder(base string, documents map[string]string) []projectedFile {
	var files []projectedFile
	for _, key := range sortedKeys(documents) {
		files = append(files, projectedFile{path: filepath.Join(base, filepath.FromSlash(key)), content: []byte(documents[key])})
	}
	return files
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// evidenceFiles are the evidence and finding views of one report.
func (p projection) evidenceFiles(report evidence.Report) ([]projectedFile, map[string]string, error) {
	documents, _, err := buildEvidenceDocuments(p.g, report)
	if err != nil {
		return nil, nil, err
	}
	return filesUnder(p.domainDir, documents), documents, nil
}

// pulseFiles are live-state.md and AGENT-CONTEXT.md, which embed the violation snapshot.
func (p projection) pulseFiles(charCount int) []projectedFile {
	if p.consumer() || p.localized() {
		return nil
	}
	var files []projectedFile
	if generator.LiveStateMDHasContent(p.g) {
		files = append(files, projectedFile{path: filepath.Join(p.genDir, "live-state.md"), content: []byte(p.liveStateText(charCount))})
	}
	if generator.AgentContextMDHasContent(p.g) {
		files = append(files, projectedFile{path: filepath.Join(p.genDir, "AGENT-CONTEXT.md"), content: []byte(p.agentContextText(charCount))})
	}
	return files
}

func (p projection) liveStateText(charCount int) string {
	return generator.BuildStandaloneLiveStateRoot(p.g, p.domainName, charCount, p.today, p.violations, p.repoRoot)
}

func (p projection) agentContextText(charCount int) string {
	return generator.BuildAgentContextRootWithViolations(p.g, p.domainName, charCount, p.today, p.consumer(), p.violations, p.repoRoot)
}

// graphJSONFiles is the archival copy of the graph.
func (p projection) graphJSONFiles() ([]projectedFile, error) {
	if p.consumer() || !generator.GraphJSONHasContent(p.g) {
		return nil, nil
	}
	graphJSON, err := generator.BuildGraphJSON(p.g)
	if err != nil {
		return nil, fmt.Errorf("build graph.json: %w", err)
	}
	return []projectedFile{{path: filepath.Join(p.genDir, "graph.json"), content: []byte(graphJSON)}}, nil
}

// escapeDocs escapes prose tags in the documents people read. The pulse pages
// are read by the model as text, as the crystals are, and graph.json by programs.
func escapeDocs(files []projectedFile) []projectedFile {
	for i, file := range files {
		name := filepath.Base(file.path)
		if filepath.Ext(name) != ".md" || strings.HasPrefix(name, "live-state") || strings.HasPrefix(name, "AGENT-CONTEXT") {
			continue
		}
		files[i].content = []byte(docbundle.EscapeMarkdownTags(string(file.content)))
	}
	return files
}

// frameworkDocs lists what REPO-MAP.md names under framework/.
func (p projection) frameworkDocs() []generator.GenDocEntry {
	if p.consumer() {
		return nil
	}
	return []generator.GenDocEntry{{Filename: "GLOSSARY.md", Content: generator.BuildGlossary(p.g, false)}}
}

// selfDocFiles are the engine self-documentation: framework/GLOSSARY.md,
// thinking/*.md and framework/tools/*.md. A consumer profile and an explicit
// language set have none (localizedDocuments owns the latter).
func (p projection) selfDocFiles() []projectedFile {
	if p.consumer() || p.localized() {
		return nil
	}
	var files []projectedFile
	for _, doc := range p.frameworkDocs() {
		files = append(files, projectedFile{path: filepath.Join(p.frameworkDir(), doc.Filename), content: []byte(doc.Content)})
	}
	thinking := generator.BuildThinkingDocs()
	for _, key := range sortedKeys(thinking) {
		files = append(files, projectedFile{path: filepath.Join(p.genDir, "thinking", key+".md"), content: []byte(thinking[key])})
	}
	tools := generator.BuildToolDocs(false)
	for _, cmd := range sortedKeys(tools) {
		files = append(files, projectedFile{path: filepath.Join(p.frameworkDir(), "tools", cmd+".md"), content: []byte(tools[cmd])})
	}
	files = append(files, projectedFile{path: filepath.Join(p.frameworkDir(), "tools", "INDEX.md"), content: []byte(generator.BuildToolDocsIndex(false))})
	return escapeDocs(files)
}

// genDocFiles are the unlocalized docs/gen/ projections of the graph.
func (p projection) genDocFiles(includeSpec bool, specDocs map[string]string) ([]projectedFile, error) {
	if p.localized() {
		// The localized renderer owns every human-readable projection.
		return nil, nil
	}
	g, domainName, repoRoot, genDir, layout, consumer := p.g, p.domainName, p.repoRoot, p.genDir, p.layout, p.consumer()

	type docEntry struct {
		filename string
		content  string
	}

	decisionsWritten := generator.DecisionsMDHasContent(g)
	entitiesWritten := generator.EntitiesMDHasContent(g)
	tensionsWritten := generator.TensionsMDHasContent(g)
	pipelineWritten := generator.PipelineMDHasContent(g)
	modelsWritten := generator.ModelsMDHasContent(g)
	// requirementsWritten..graphJSONWritten (task #364): the remaining
	// docs/gen/*.md projections that used to be written UNCONDITIONALLY, now
	// gated the SAME way DECISIONS/ENTITIES/TENSIONS/PIPELINE/MODELS already
	// are — withheld entirely when the domain graph is genuinely empty (0
	// axes/stakeholders/requirements/conflicts/assumptions/operators/
	// processes/goals/entity_types/entities), so a freshly-scaffolded,
	// unmodeled domain now produces ZERO files under docs/gen/ instead of a
	// directory full of calm-but-empty placeholders. See each
	// generator.XxxMDHasContent's own doc comment (internal/generator) for
	// why the predicate is graph-emptiness: every one of these files'
	// EmptyNotice fallback is keyed off the SAME g.IsEmpty() check already.
	requirementsWritten := generator.RequirementsMDWritten(g, consumer)
	openWritten := generator.OpenMDHasContent(g)
	unenforcedWritten := generator.UnenforcedMDHasContent(g)
	frameworkInvariantsWritten := generator.FrameworkInvariantsMDHasContent(g)
	historyWritten := generator.HistoryMDHasContent(g)
	constitutionWritten := generator.ConstitutionMDHasContent(g)
	traceabilityWritten := generator.TraceabilityMDHasContent(g)
	coverageWritten := generator.CoverageMDHasContent(g)
	repoMapWritten := generator.RepoMapMDHasContent(g)
	if consumer {
		// Lightweight consumer profile: HISTORY/OPEN/UNENFORCED only with
		// their own data; engine self-documentation and derived indexes are
		// not written (`gen-spec --profile full` renders them one-shot).
		openWritten = openWritten && generator.ConsumerOpenMDHasContent(g)
		unenforcedWritten = unenforcedWritten && generator.ConsumerUnenforcedMDHasContent(g)
		modelsWritten = modelsWritten && !g.IsEmpty()
		historyWritten = historyWritten && generator.ConsumerHistoryMDHasContent(g)
		frameworkInvariantsWritten = false
		constitutionWritten = false
		traceabilityWritten = false
		coverageWritten = false
		repoMapWritten = false
	}

	// requirementsMD..coverageMD hold the rendered content for the 8
	// previously-unconditional top-level docs/gen/ projections
	// (REQUIREMENTS/OPEN/UNENFORCED/FRAMEWORK-INVARIANTS/HISTORY/
	// CONSTITUTION/TRACEABILITY/COVERAGE.md), computed ONLY when their own
	// *MDHasContent(g) predicate above is true. Both repoMapDocs (REPO-MAP.md's
	// own "Generated docs" listing, via fullRepoMapDocs below) and mdDocs (the
	// actual docs/gen/ write set, below) read from these SAME named variables
	// — no positional indexing into a shared slice, which broke once each
	// entry's PRESENCE, not just its content, became conditional.
	var requirementsMD, openMD, unenforcedMD, frameworkInvariantsMD, historyMD, constitutionMD, traceabilityMD, coverageMD string
	if requirementsWritten {
		requirementsMD = generator.BuildRequirements(g, domainName, consumer)
	}
	if openWritten {
		openMD = generator.BuildOpen(g)
	}
	if unenforcedWritten {
		unenforcedMD = generator.BuildUnenforced(g)
	}
	if frameworkInvariantsWritten {
		// FRAMEWORK-INVARIANTS.md is a PER-DOMAIN projection (which framework-
		// plumbing SETTLED atoms THIS domain carries) — it grows with the
		// domain's own content, exactly like REQUIREMENTS.md. Task #357
		// returned it to docs/gen/ (where it lived before #355's short-lived
		// relocation).
		frameworkInvariantsMD = generator.BuildFrameworkInvariants(g, domainName)
	}
	if historyWritten {
		historyMD = generator.BuildHistory(g)
	}
	if constitutionWritten {
		constitutionMD = generator.BuildConstitution(g, domainName, consumer)
	}
	if traceabilityWritten {
		traceabilityMD = generator.BuildTraceability(g)
	}
	if coverageWritten {
		coverageMD = generator.BuildCoverage(g)
	}

	// repoMapDocs is the CONDITIONAL set of docs written into
	// domains/<name>/docs/gen/ (REQUIREMENTS/OPEN/UNENFORCED/
	// FRAMEWORK-INVARIANTS/HISTORY/CONSTITUTION/TRACEABILITY/COVERAGE.md) —
	// task #364 extended the SAME conditional-write pattern
	// TENSIONS/PIPELINE/MODELS/DECISIONS/ENTITIES already used to this
	// remaining, previously-unconditional set: each entry is appended only
	// when its own *MDHasContent(g) predicate is true, in the SAME declared
	// order the old fixed literal used.
	// promoted it (and tools/*.md) to the PROJECT-root framework/ directory
	// (frameworkDocs below) — engine self-documentation that is byte-identical
	// for every domain, kept out of the per-domain business-projection tree.
	// FRAMEWORK-INVARIANTS.md, by contrast, IS here — it is per-domain (which
	// plumbing atoms THIS domain carries), so it stays in docs/gen/. REPO-MAP.md's
	// own "Generated docs" section lists exactly this docs/gen/ set, and a
	// separate "Framework reference (project-shared)" section lists framework/ —
	// it deliberately excludes atoms-*.md and live-state.md, which are only
	// ever materialized at the repo-root docs/methodology/atoms/ (and inside
	// root CLAUDE.md's LIVE-STATE block) for the single active domain, never
	// per-domain under docs/gen/. REPO-MAP.md's own "Generated docs" section
	// must list exactly this set to stay byte-identical, even though
	// atoms-*.md/live-state.md are additionally written alongside them on
	// disk (see mdDocs below).
	// gateOrder (task #331, R4-process-why): the domain's declared
	// gate_stage_order, threaded into BuildPipeline so PIPELINE.md's
	// generated "Live state" section can render a live SIGNED/DEFERRED
	// tally per stage — the SAME resolver DOMAIN-MAP's sibling-pulse gate
	// line already consults (see internal/generator/claudemd.go). nil for a
	// domain that has not declared gate_stage_order (hotam-spec-self,
	// hotam-dev) is the honest no-op BuildPipeline already handles.
	gateOrder := loader.ResolveGateStageOrder(graphPathForDomain(p.domainDir))

	// glossaryMD is PROJECT-shared (task #357): the methodology controlled
	// vocabulary, byte-identical for every domain. Written to the repo-root
	// framework/ directory and listed under REPO-MAP.md's "Framework reference
	// (project-shared)" section (frameworkDocs below).
	frameworkDocs := p.frameworkDocs()
	var repoMapDocs []generator.GenDocEntry
	if requirementsWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "REQUIREMENTS.md", Content: requirementsMD})
	}
	if openWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "OPEN.md", Content: openMD})
	}
	if unenforcedWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "UNENFORCED.md", Content: unenforcedMD})
	}
	if frameworkInvariantsWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "FRAMEWORK-INVARIANTS.md", Content: frameworkInvariantsMD})
	}
	if historyWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "HISTORY.md", Content: historyMD})
	}
	if constitutionWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "CONSTITUTION.md", Content: constitutionMD})
	}
	if traceabilityWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "TRACEABILITY.md", Content: traceabilityMD})
	}
	if coverageWritten {
		repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: "COVERAGE.md", Content: coverageMD})
	}
	// SPEC.md (BuildSpec, W1.3) is the one docs/gen/ projection that EXECUTES
	// real `go test` subprocesses (one per verified_by entry) rather than
	// reading the graph/filesystem alone — see includeSpec's own doc comment
	// above. Appended conditionally, at the end, so every existing index into
	// repoMapDocs/mdDocs by position (below) stays valid whether or not it is
	// present, and every caller that does not request SPEC.md never
	// pays this cost or sees SPEC.md in its written/removed lists.
	var specNames []string
	if includeSpec {
		for name := range specDocs {
			specNames = append(specNames, name)
		}
		sort.Strings(specNames)
		for _, name := range specNames {
			repoMapDocs = append(repoMapDocs, generator.GenDocEntry{Filename: name, Content: specDocs[name]})
		}
	}
	// REPO-MAP.md lists itself too (the repo-map scan globs docs/gen/*.md
	// including the file it is about to (re)write); its own title is fixed by
	// the H1 line BuildRepoMap always emits, so a placeholder with just that
	// heading is enough for mdTitle() to extract "Repository file index".
	// Only appended when REPO-MAP.md itself will actually be written this run
	// (repoMapWritten, task #364) — an empty domain that withholds every
	// OTHER doc must not list itself as a phantom "Generated doc" either.
	fullRepoMapDocs := append([]generator.GenDocEntry{}, repoMapDocs...)
	if repoMapWritten {
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "REPO-MAP.md", Content: "# REPO-MAP.md — Repository file index (Hotam-Spec)"})
	}
	// SPEC.md acknowledgment on a plain run (mode-independence fix,
	// continuing task #317): when this run did NOT render SPEC.md
	// (!includeSpec), but a SPEC.md already exists on disk from a prior
	// `--spec` run, REPO-MAP.md must still list it — cleanupStaleGenFiles's
	// exemptFromCleanup below already guarantees a plain run never DELETES
	// an existing SPEC.md (see that call's own doc comment), so REPO-MAP.md
	// omitting its bullet would be a stale, self-contradictory listing
	// (files on disk that REPO-MAP.md's own "Generated docs" section does
	// not mention). Reading the real on-disk content (rather than a
	// placeholder) lets mdTitle() extract SPEC.md's actual H1 exactly like
	// every other entry — this ONLY feeds fullRepoMapDocs (REPO-MAP.md's
	// own listing); it is deliberately never added to repoMapDocs/mdDocs,
	// so a plain run never rewrites SPEC.md's own content, only
	// acknowledges its presence. A missing or unreadable file is silently
	// skipped (nothing to acknowledge — the honest "not written yet" case
	// every fresh domain starts in).
	//
	// The acknowledgment covers EVERY spec path the layout recognises (SPEC.md,
	// its localized siblings and the per-package shards under spec/), the very
	// same set the cleanup exemption below keeps on disk: a plain run leaves
	// all of them standing, so REPO-MAP.md must keep naming all of them — not
	// only the single-file SPEC.md — or the tree a --spec run committed and a
	// plain regeneration (what CI diffs against) disagree on REPO-MAP.md.
	if !includeSpec {
		specCandidates, err := docbundle.DomainCandidates(genDir)
		if err != nil {
			return nil, fmt.Errorf("gen-spec: list existing spec files: %w", err)
		}
		sort.Strings(specCandidates)
		for _, path := range specCandidates {
			if !layout.IsSpecPath(genDir, path) {
				continue
			}
			relative, err := filepath.Rel(genDir, path)
			if err != nil {
				return nil, err
			}
			existing, err := fsio.ReadText(path)
			if err != nil {
				continue
			}
			fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: filepath.ToSlash(relative), Content: string(existing)})
		}
	}
	var decisionsMD, entitiesMD, tensionsMD, pipelineMD, modelsMD string
	if decisionsWritten {
		decisionsMD = generator.BuildDecisions(g)
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "DECISIONS.md", Content: decisionsMD})
	}
	if entitiesWritten {
		entitiesMD = generator.BuildEntities(g, domainName)
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "ENTITIES.md", Content: entitiesMD})
	}
	if tensionsWritten {
		tensionsMD = generator.BuildTensions(g)
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "TENSIONS.md", Content: tensionsMD})
	}
	if pipelineWritten {
		pipelineMD = generator.BuildPipeline(g, domainName, gateOrder)
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "PIPELINE.md", Content: pipelineMD})
	}
	if modelsWritten {
		modelsMD = generator.BuildModels(g)
		fullRepoMapDocs = append(fullRepoMapDocs, generator.GenDocEntry{Filename: "MODELS.md", Content: modelsMD})
	}
	// BuildRepoMap is only ever CALLED when repoMapWritten (task #364) — a
	// fully-empty graph withholds REPO-MAP.md itself (see mdDocs below), so
	// there is no reason to render a string nothing will ever write.
	var repoMapMD string
	if repoMapWritten {
		repoMapMD = generator.BuildRepoMap(g, domainName, fullRepoMapDocs, frameworkDocs, decisionsWritten, entitiesWritten, tensionsWritten, pipelineWritten, modelsWritten, consumer)
	}

	// Atoms docs: under the consumer profile, each of the four atoms-*.md
	// files is rendered first (unchanged Build* behavior), then WRITTEN only
	// if it carries real content — i.e. NOT the empty-notice case. An external
	// business domain's own requirements (e.g. R-invoice-approval-flow) will
	// essentially never match the framework-internal prefixes the four
	// selectSettled filters use (R-operator-*, R-claude-md-*, R-anchor-*,
	// R-check-*, …), so all four render the SAME calm empty notice for virtually
	// every external consumer domain — genuinely empty, pure noise. This is a
	// WRITE-time filter in genSpec; BuildAtomsOperator/etc.'s rendering is
	// unchanged. The emptyNotice marker is read from renderAtoms's exact
	// literal (internal/generator/atoms.go) so a future drift in that string
	// stays in sync.
	const emptyAtomsNotice = "_No atomic requirements in this topic yet._"
	atomsOperator := generator.BuildAtomsOperator(g)
	atomsSubstrate := generator.BuildAtomsSubstrate(g)
	atomsDiscipline := generator.BuildAtomsDiscipline(g)
	atomsCheck := generator.BuildAtomsCheck(g)
	shouldWriteAtoms := func(content string) bool {
		return !consumer || !strings.Contains(content, emptyAtomsNotice)
	}

	// mdDocs (task #364): each of the 8 previously-fixed top-level entries,
	// plus REPO-MAP.md, is now conditional on its own *Written flag computed
	// above — reading from the SAME named *MD variables repoMapDocs/
	// fullRepoMapDocs used, rather than indexing into repoMapDocs by fixed
	// position (which is no longer valid once every entry's PRESENCE, not
	// just its content, varies with domain emptiness).
	var mdDocs []docEntry
	if requirementsWritten {
		mdDocs = append(mdDocs, docEntry{"REQUIREMENTS.md", requirementsMD})
	}
	if openWritten {
		mdDocs = append(mdDocs, docEntry{"OPEN.md", openMD})
	}
	if unenforcedWritten {
		mdDocs = append(mdDocs, docEntry{"UNENFORCED.md", unenforcedMD})
	}
	if frameworkInvariantsWritten {
		mdDocs = append(mdDocs, docEntry{"FRAMEWORK-INVARIANTS.md", frameworkInvariantsMD})
	}
	if historyWritten {
		mdDocs = append(mdDocs, docEntry{"HISTORY.md", historyMD})
	}
	if constitutionWritten {
		mdDocs = append(mdDocs, docEntry{"CONSTITUTION.md", constitutionMD})
	}
	if traceabilityWritten {
		mdDocs = append(mdDocs, docEntry{"TRACEABILITY.md", traceabilityMD})
	}
	if coverageWritten {
		mdDocs = append(mdDocs, docEntry{"COVERAGE.md", coverageMD})
	}
	if repoMapWritten {
		mdDocs = append(mdDocs, docEntry{"REPO-MAP.md", repoMapMD})
	}
	if includeSpec {
		for _, name := range specNames {
			mdDocs = append(mdDocs, docEntry{name, specDocs[name]})
		}
	}
	if shouldWriteAtoms(atomsOperator) {
		mdDocs = append(mdDocs, docEntry{"atoms-operator.md", atomsOperator})
	}
	if shouldWriteAtoms(atomsSubstrate) {
		mdDocs = append(mdDocs, docEntry{"atoms-substrate.md", atomsSubstrate})
	}
	if shouldWriteAtoms(atomsDiscipline) {
		mdDocs = append(mdDocs, docEntry{"atoms-discipline.md", atomsDiscipline})
	}
	if shouldWriteAtoms(atomsCheck) {
		mdDocs = append(mdDocs, docEntry{"atoms-check.md", atomsCheck})
	}
	// live-state.md and AGENT-CONTEXT.md are BOTH rendered from the SAME
	// phase-one publication snapshot (activeViolations). AGENT-CONTEXT must
	// not self-compute invariants.AllViolations at render time: the full set
	// includes disk-projection checks evaluated against the STALE pre-write
	// disk, and the staged bundle's publication below makes those signals
	// false in the same run — embedding them would leave STRUCTURE signals in
	// the written file that the run itself has already invalidated (review
	// finding P3-11).
	if decisionsWritten {
		mdDocs = append(mdDocs, docEntry{"DECISIONS.md", decisionsMD})
	}
	if entitiesWritten {
		mdDocs = append(mdDocs, docEntry{"ENTITIES.md", entitiesMD})
	}
	if tensionsWritten {
		mdDocs = append(mdDocs, docEntry{"TENSIONS.md", tensionsMD})
	}
	if pipelineWritten {
		mdDocs = append(mdDocs, docEntry{"PIPELINE.md", pipelineMD})
	}
	if modelsWritten {
		mdDocs = append(mdDocs, docEntry{"MODELS.md", modelsMD})
	}
	// ENGINE-VERSION.md (task #400, W2.3): engine identity fingerprint —
	// always written (unconditional, not content-gated) because every domain
	// has an engine fingerprint regardless of graph content. Content depends
	// only on the engine's own source packages (internal/generator,
	// internal/ontology, internal/loader), not the domain graph at all — it
	// is engine metadata, not a graph-derived projection. NOT added to
	// repoMapDocs/fullRepoMapDocs (REPO-MAP.md lists graph-derived docs, and
	// this file is not one), and NOT gated by any *MDHasContent predicate.
	// If the fingerprint cannot be computed (the three engine packages are
	// absent from the resolved module root — e.g. a temp/test domain created
	// in os.TempDir() by an e2e test, or a consumer repo whose engine is a
	// compiled binary without source), the write is SKIPPED silently: a
	// domain without engine source has no meaningful fingerprint to stamp,
	// and the freshness check (check_engine_docs_fingerprint_current)
	// degrades to an honest no-op for the identical reason, mirroring
	// check_spec_md_current's own honest-no-op-when-absent shape.
	engineVersionMD, engineVersionErr := generator.BuildEngineVersionMD(repoRoot)
	if engineVersionErr == nil {
		mdDocs = append(mdDocs, docEntry{"ENGINE-VERSION.md", engineVersionMD})
	}

	files := make([]projectedFile, len(mdDocs))
	for i, d := range mdDocs {
		files[i] = projectedFile{path: filepath.Join(genDir, d.filename), content: []byte(d.content)}
	}
	return escapeDocs(files), nil
}
