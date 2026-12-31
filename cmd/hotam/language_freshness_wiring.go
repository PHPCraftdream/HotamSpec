package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/evidence"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/localization"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func init() {
	invariants.All.Update("check_language_outputs_current", *withCheckLanguageOutputsCurrent(mustGetInvariant("check_language_outputs_current")))
}

func withCheckLanguageOutputsCurrent(inv invariants.Invariant) *invariants.Invariant {
	inv.PostProcessCheck = func(g *ontology.Graph, prior []invariants.Violation) []invariants.Violation {
		return checkLanguageOutputsCurrentReal(g, prior, time.Now().Format("2006-01-02"))
	}
	inv.PostProcessCheckAsOf = checkLanguageOutputsCurrentReal
	return &inv
}

func checkLanguageOutputsCurrentReal(g *ontology.Graph, prior []invariants.Violation, today string) []invariants.Violation {
	var violations []invariants.Violation
	err := localization.SafeRender(func() error {
		violations = checkLanguageOutputsCurrentStaged(g, prior, today)
		return nil
	})
	if err != nil {
		domainDir := ""
		if g != nil {
			domainDir = g.DomainDir
		}
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: domainDir, Message: fmt.Sprintf("localized rendering is incomplete: %v", err)}}
	}
	return violations
}

func checkLanguageOutputsCurrentStaged(g *ontology.Graph, prior []invariants.Violation, today string) (violations []invariants.Violation) {
	if g == nil || len(g.Languages) == 0 || g.DomainDir == "" {
		return nil
	}
	layout, err := docbundle.NewLayout(g.Languages, g.DefaultLanguage)
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("invalid language output layout: %v", err)}}
	}
	if today == "" {
		today = time.Now().Format("2006-01-02")
	}
	// Logical source/profile freshness is judged against the publication's
	// render date; the live review/overdue advisories keep using today's date.
	if date, ok := domainGenerationDate(g.DomainDir); ok {
		today = date
	}
	repoRoot := repoRootForDomain(g.DomainDir)
	genDir := filepath.Join(g.DomainDir, "docs", "gen")
	includeSpec, err := languageSpecBundleRequired(g, layout, genDir)
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("inspect SPEC bundle inventory: %v", err)}}
	}

	reportPresent, _, err := evidenceReportBundleState(genDir)
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: filepath.Join(genDir, "evidence.json"), Message: fmt.Sprintf("inspect shared evidence report store: %v", err)}}
	}
	reportPresent = reportPresent && !g.EvidencePagesOff()
	shareEvidenceSnapshot := reportPresent || invariants.ConformanceAuditRequired(g)
	needExecutionSnapshot := g.SelfExecutingAtoms || shareEvidenceSnapshot || includeSpec
	graphView := g
	var atomSnapshot *gate.AtomExecutionSnapshot
	if needExecutionSnapshot {
		graphView, atomSnapshot, err = invariants.InvocationExecutionSnapshot(g)
		if graphView != nil && graphView.InvocationState != g.InvocationState {
			defer func() {
				if closeErr := invariants.CloseInvocation(graphView); closeErr != nil {
					violations = append(violations, invariants.Violation{Check: "execution_session_close", ID: g.DomainDir, Message: closeErr.Error()})
				}
			}()
		}
		if err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("collect one atom execution snapshot: %v", err)}}
		}
	}
	var reportSnapshot evidence.Report
	if shareEvidenceSnapshot {
		reportSnapshot, err = invariants.InvocationEvidenceSnapshot(graphView)
		if err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("project shared evidence snapshot: %v", err)}}
		}
		if (reportPresent || includeSpec) && reportSnapshot.SchemaVersion <= 0 {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: "evidence collector returned no valid report schema"}}
		}
	}
	specDocs := make(map[string]string)
	if includeSpec {
		var rows map[string]gate.SpecRow
		if shareEvidenceSnapshot {
			rows = reportSnapshot.SpecRows
		} else {
			rows = gate.CollectSpecRowsFromSnapshot(graphView, atomSnapshot)
		}
		specDocs, err = gate.BuildSpecDocumentsFromRows(graphView, rows)
		if err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("render complete language SPEC bundle: %v", err)}}
		}
	} else {
		specDocs, err = existingSpecDocsForLanguageViews(genDir, layout)
		if err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("read existing SPEC bundle for localized navigation: %v", err)}}
		}
	}

	pr, err := publishedProjection(graphView, resolveClaudeMDPath(g.DomainDir, ""), today, prior)
	var localized []projectedFile
	if err == nil {
		localized, err = pr.localizedDocuments(specDocs)
	}
	var unowned unownedOutputError
	if errors.As(err, &unowned) {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: unowned.key, Message: fmt.Sprintf("localized renderer returned an unowned output path: %v", unowned.err)}}
	}
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: g.DomainDir, Message: fmt.Sprintf("render complete localized document bundle: %v", err)}}
	}

	expected := make(map[string]string, len(localized)+len(specDocs)+8)
	add := func(path, content string) error {
		clean := filepath.Clean(path)
		if _, exists := expected[clean]; exists {
			return fmt.Errorf("multiple renderers produced %s", clean)
		}
		expected[clean] = content
		return nil
	}
	for _, file := range localized {
		// gen-spec leaves a hand-written framework/ file alone.
		if isAuthoredFrameworkFile(pr.frameworkDir(), file.path) {
			continue
		}
		if err := add(file.path, string(file.content)); err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: file.path, Message: err.Error()}}
		}
	}
	if includeSpec {
		for relative, content := range specDocs {
			path := filepath.Join(genDir, filepath.FromSlash(relative))
			if err := add(path, content); err != nil {
				return []invariants.Violation{{Check: "check_language_outputs_current", ID: path, Message: err.Error()}}
			}
		}
	}

	if reportPresent || g.PublishesEvidence() {
		files, _, err := pr.evidenceFiles(reportSnapshot)
		if err != nil {
			return []invariants.Violation{{Check: "check_language_outputs_current", ID: genDir, Message: fmt.Sprintf("render shared evidence bundle: %v", err)}}
		}
		for _, file := range files {
			if err := add(file.path, string(file.content)); err != nil {
				return []invariants.Violation{{Check: "check_language_outputs_current", ID: file.path, Message: err.Error()}}
			}
		}
	}
	violations = append(violations, compareLanguageOutputs(expected)...)
	violations = append(violations, obsoleteLanguageOutputs(genDir, expected, layout, g.EvidencePagesOff())...)
	violations = append(violations, checkLocalizedCrystalsCurrent(pr)...)
	if !projectHasOtherFullProfile(repoRoot, g.DomainDir) {
		violations = append(violations, obsoleteProjectLanguageOutputs(filepath.Join(repoRoot, "framework"), expected, layout)...)
	}
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].ID != violations[j].ID {
			return violations[i].ID < violations[j].ID
		}
		return violations[i].Message < violations[j].Message
	})
	return violations
}

func languageSpecBundleRequired(g *ontology.Graph, layout docbundle.Layout, genDir string) (bool, error) {
	if layout.Multilingual() || g.SelfExecutingAtoms || g.Discipline == loader.DisciplineFull {
		return true, nil
	}
	candidates, err := docbundle.DomainCandidates(genDir)
	if err != nil {
		return false, err
	}
	for _, path := range candidates {
		if !layout.IsSpecPath(genDir, path) {
			continue
		}
		content, err := fsio.ReadText(path)
		if err == nil {
			if gate.IsGeneratedSpecDocument(string(content)) {
				return true, nil
			}
		} else if !os.IsNotExist(err) {
			return false, err
		}
	}
	return false, nil
}

func existingSpecDocsForLanguageViews(genDir string, layout docbundle.Layout) (map[string]string, error) {
	candidates, err := docbundle.DomainCandidates(genDir)
	if err != nil {
		return nil, err
	}
	documents := make(map[string]string)
	for _, path := range candidates {
		if !layout.IsSpecPath(genDir, path) {
			continue
		}
		content, err := fsio.ReadText(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		if !gate.IsGeneratedSpecDocument(string(content)) {
			continue
		}
		relative, err := filepath.Rel(genDir, path)
		if err != nil {
			return nil, err
		}
		documents[filepath.ToSlash(relative)] = string(content)
	}
	return documents, nil
}

func evidenceReportBundleState(genDir string) (present, rawPresent bool, err error) {
	rawPath := filepath.Join(genDir, "evidence.json")
	info, err := os.Stat(rawPath)
	if err == nil {
		present = true
		rawPresent = info.Mode().IsRegular()
	} else if !os.IsNotExist(err) {
		return false, false, err
	}
	candidates, err := docbundle.ReportCandidates(genDir)
	if err != nil {
		return present, rawPresent, err
	}
	for _, path := range candidates {
		if filepath.Clean(path) == filepath.Clean(rawPath) {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			present = true
		} else if !os.IsNotExist(err) {
			return present, rawPresent, err
		}
	}
	return present, rawPresent, nil
}

func compareLanguageOutputs(expected map[string]string) []invariants.Violation {
	paths := make([]string, 0, len(expected))
	for path := range expected {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var violations []invariants.Violation
	for _, path := range paths {
		actual, err := fsio.ReadText(path)
		stale := err != nil
		if !stale && strings.Contains(filepath.ToSlash(path), "/evidence/") && filepath.Base(filepath.Dir(path)) == "cases" {
			err = generator.EvidenceCasePageCurrent(string(actual), expected[path])
			stale = err != nil
		} else if !stale {
			stale = string(actual) != expected[path]
		}
		if stale {
			violations = append(violations, invariants.Violation{
				Check:   "check_language_outputs_current",
				ID:      path,
				Message: fmt.Sprintf("localized output is missing, unreadable, or stale (read error: %v); run `hotam gen-spec` and `hotam evidence --write` to publish the complete language bundle", err),
			})
		}
	}
	return violations
}

func obsoleteLanguageOutputs(genDir string, expected map[string]string, layout docbundle.Layout, evidenceOff bool) []invariants.Violation {
	current := make([]string, 0, len(expected))
	for path := range expected {
		current = append(current, path)
	}
	stale, err := staleGenFiles(genDir, current, []string{"graph.json", "evidence.json"}, layout)
	var views []string
	if err == nil {
		views, err = staleEvidenceLocaleViews(genDir, layout, current, evidenceOff)
	}
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: genDir, Message: fmt.Sprintf("inspect owned localized output inventory: %v", err)}}
	}
	var violations []invariants.Violation
	for _, path := range append(stale, views...) {
		violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: "obsolete owned localized output remains; run `hotam gen-spec` or `hotam evidence --write`"})
	}
	return violations
}

func obsoleteProjectLanguageOutputs(frameworkDir string, expected map[string]string, layout docbundle.Layout) []invariants.Violation {
	current := make([]string, 0, len(expected))
	for path := range expected {
		current = append(current, path)
	}
	stale, err := staleProjectFrameworkFiles(frameworkDir, current, layout)
	if err != nil {
		return []invariants.Violation{{Check: "check_language_outputs_current", ID: frameworkDir, Message: fmt.Sprintf("inspect owned project language outputs: %v", err)}}
	}
	var violations []invariants.Violation
	for _, path := range stale {
		violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: "obsolete owned project language output remains; run `hotam gen-spec`"})
	}
	return violations
}

func checkLocalizedCrystalsCurrent(pr projection) []invariants.Violation {
	g, layout := pr.g, pr.layout
	basePath := resolveClaudeMDPath(g.DomainDir, "")
	if basePath == "" {
		return nil
	}
	// A project without a single generated crystal has not taken them up.
	group := append(crystalGroup(basePath), docbundle.CrystalCandidates(filepath.Dir(basePath))...)
	if !slices.ContainsFunc(group, isGeneratedCrystal) {
		return nil
	}
	defaultLanguage := layout.DefaultLanguage
	if len(layout.Languages) == 1 && defaultLanguage == "" {
		defaultLanguage = layout.Languages[0]
	}
	var violations []invariants.Violation
	current := []string{basePath}
	for _, language := range crystalLanguages(g, layout) {
		path := basePath
		if layout.Multilingual() && language != defaultLanguage {
			name, err := layout.CrystalPath(language)
			if err != nil {
				violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: basePath, Message: err.Error()})
				continue
			}
			path = filepath.Join(filepath.Dir(basePath), name)
		}
		current = append(current, path)
		fresh, err := pr.crystalText(language, path)
		if err != nil {
			violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: fmt.Sprintf("compute localized boot crystal: %v", err)})
			continue
		}
		freshGenerated, _, freshOK := generator.SplitAtDurableNotesMarker(fresh)
		if path == basePath && freshOK {
			for _, twin := range staleCrystalTwins(basePath, freshGenerated) {
				violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: twin, Message: "boot crystal generated portion is stale; run `hotam gen-spec`"})
			}
		}
		actual, err := fsio.ReadText(path)
		_, _, marked := generator.SplitAtDurableNotesMarker(string(actual))
		if path == basePath && (os.IsNotExist(err) || err == nil && !marked) {
			continue // the author keeps no main crystal, or one of their own
		}
		if err != nil {
			if os.IsNotExist(err) {
				violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: "localized boot crystal is missing; run `hotam gen-spec` to render every declared locale"})
			} else {
				violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: fmt.Sprintf("read localized boot crystal: %v", err)})
			}
			continue
		}
		actualGenerated, _, actualOK := generator.SplitAtDurableNotesMarker(string(actual))
		if !freshOK || !actualOK || freshGenerated != actualGenerated {
			violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: path, Message: "localized boot crystal generated portion is stale; run `hotam gen-spec`"})
		}
	}
	stale, err := staleLocalizedCrystals(filepath.Dir(basePath), current)
	if err != nil {
		violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: basePath, Message: err.Error()})
	}
	for _, crystal := range stale {
		violations = append(violations, invariants.Violation{Check: "check_language_outputs_current", ID: crystal.path, Message: "obsolete boot crystal of a language the domain no longer has one in; run `hotam gen-spec`"})
	}
	return violations
}

func isGeneratedCrystal(path string) bool {
	content, err := fsio.ReadText(path)
	if err != nil {
		return false
	}
	_, _, marked := generator.SplitAtDurableNotesMarker(string(content))
	return marked
}

// staleCrystalTwins are the files beside basePath that gen-spec writes the same text
// to (AGENTS.md, GEMINI.md) and that no longer hold it. A missing or hand-written one
// is not judged, nor are the notes below the marker.
func staleCrystalTwins(basePath, generated string) []string {
	var stale []string
	for _, path := range crystalGroup(basePath) {
		if path == basePath {
			continue
		}
		content, err := fsio.ReadText(path)
		if os.IsNotExist(err) {
			continue
		}
		own, _, marked := generator.SplitAtDurableNotesMarker(string(content))
		if err != nil || marked && own != generated {
			stale = append(stale, path)
		}
	}
	return stale
}

// crystalLanguages are the languages the boot crystal is written in.
func crystalLanguages(g *ontology.Graph, layout docbundle.Layout) []string {
	if len(g.CrystalLanguages) > 0 {
		return g.CrystalLanguages
	}
	return layout.LanguagesForViews()
}

// localizedCrystalPaths maps each language to its crystal; a language without one is absent.
func localizedCrystalPaths(g *ontology.Graph, layout docbundle.Layout, basePath string) map[string]string {
	defaultLanguage := layout.DefaultLanguage
	if len(layout.Languages) == 1 && defaultLanguage == "" {
		defaultLanguage = layout.Languages[0]
	}
	paths := make(map[string]string, len(layout.LanguagesForViews()))
	for _, language := range crystalLanguages(g, layout) {
		path := basePath
		if basePath != "" && layout.Multilingual() && language != defaultLanguage {
			name, err := layout.CrystalPath(language)
			if err != nil {
				path = ""
			} else {
				path = filepath.Join(filepath.Dir(basePath), name)
			}
		}
		paths[language] = path
	}
	return paths
}
