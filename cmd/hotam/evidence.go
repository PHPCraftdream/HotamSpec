package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/evidence"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

func cmdEvidence(args []string) error {
	fs := newFlagSet("evidence")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	asJSON := fs.Bool("json", false, "emit one machine-readable report document")
	write := fs.Bool("write", false, "write the generated report bundle under docs/gen")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}

	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	if *write {
		release, err := writelock.Acquire(domainDir)
		if err != nil {
			return err
		}
		defer release()
	}
	graph, err := loadDomainGraph(domainDir)
	if err != nil {
		return fmt.Errorf("load domain graph: %w", err)
	}
	if *write && graph.EvidencePagesOff() {
		return errors.New("the manifest switches evidence pages off (conformance.evidence_pages is false), so the next gen-spec would remove them: run without --write to print the report, or remove the setting")
	}

	if _, err := docbundle.NewLayout(graph.Languages, graph.DefaultLanguage); err != nil {
		return fmt.Errorf("invalid evidence language configuration: %w", err)
	}

	// Taken before execution: an edit made while the tests run reads as stale.
	var fingerprint string
	if *asJSON {
		fingerprint, err = evidence.InputsFingerprint(graph)
		if err != nil {
			return fmt.Errorf("fingerprint evidence inputs: %w", err)
		}
	}
	report, collectErr := evidence.Collect(graph)
	report.InputsFingerprint = fingerprint
	var machine []byte
	if *asJSON {
		machine, err = encodeEvidenceReport(report)
		if err != nil {
			return fmt.Errorf("encode evidence report: %w", err)
		}
	}

	var documents map[string]string
	var defaultDocument string
	if !*asJSON || *write {
		documents, defaultDocument, err = buildEvidenceDocuments(graph, report)
		if err != nil {
			return fmt.Errorf("render evidence bundle: %w", err)
		}
	}
	var writeErr error
	if *write {
		if report.SchemaVersion <= 0 {
			writeErr = fmt.Errorf("collector returned no valid report schema (schema_version=%d)", report.SchemaVersion)
		} else {
			writeErr = writeEvidenceBundle(domainDir, documents, machine)
		}
	}
	if *asJSON {
		if _, err := os.Stdout.Write(machine); err != nil {
			return fmt.Errorf("write evidence report to stdout: %w", err)
		}
	} else {
		if _, err := fmt.Fprint(os.Stdout, defaultDocument); err != nil {
			return fmt.Errorf("write evidence report to stdout: %w", err)
		}
		if *write && writeErr == nil {
			fmt.Fprintf(os.Stderr, "wrote compact localized EVIDENCE/FINDINGS views and evidence detail pages under %s\n", domainDir)
		}
	}

	var commandErr error
	if collectErr != nil {
		commandErr = errors.Join(commandErr, fmt.Errorf("collect evidence: %w", collectErr))
	}
	if writeErr != nil {
		commandErr = errors.Join(commandErr, fmt.Errorf("write evidence bundle: %w", writeErr))
	}
	if reportHasFailures(report) {
		details := "inspect the emitted report or rerun with --write to save docs/gen/EVIDENCE.md and FINDINGS.md"
		if *write {
			details = "inspect docs/gen/EVIDENCE.md and docs/gen/FINDINGS.md"
		}
		commandErr = errors.Join(commandErr, fmt.Errorf("evidence report contains observed discrepancies or source/execution failures; %s", details))
	}
	return commandErr
}

func encodeEvidenceReport(report evidence.Report) ([]byte, error) {
	// Only the explicit --json path encodes a packet, so it is the one place
	// that stamps the origin removeGeneratedEvidenceJSON honours.
	report.Packet = evidence.PacketExplicit
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildEvidenceDocuments(graph *ontology.Graph, report evidence.Report) (map[string]string, string, error) {
	layout, err := docbundle.NewLayout(graph.Languages, graph.DefaultLanguage)
	if err != nil {
		return nil, "", err
	}
	defaultLanguage := layout.DefaultLanguage
	if len(graph.Languages) == 1 && defaultLanguage == "" {
		defaultLanguage = graph.Languages[0]
	}
	documents := make(map[string]string, len(layout.LanguagesForViews())*2)
	var defaultDocument string
	var caseIdentity *generator.EvidenceCaseIdentity
	if len(report.Conformance.Cases) != 0 {
		caseIdentity, err = generator.NewEvidenceCaseIdentity(graph, report)
		if err != nil {
			return nil, "", err
		}
	}
	for _, language := range layout.LanguagesForViews() {
		view := *graph
		view.RenderLanguage = language
		evidenceDocuments, err := generator.BuildEvidenceBundleLocalizedWithIdentity(&view, report, language, caseIdentity)
		if err != nil {
			return nil, "", fmt.Errorf("render EVIDENCE for %q: %w", language, err)
		}
		findingsMD, err := generator.BuildFindingsLocalized(&view, report, language)
		if err != nil {
			return nil, "", fmt.Errorf("render FINDINGS for %q: %w", language, err)
		}
		for target, content := range evidenceDocuments {
			documents[target] = content
		}
		evidencePath, err := layout.DocumentPath("docs/gen/EVIDENCE.md", language)
		if err != nil {
			return nil, "", err
		}
		findingsPath, err := layout.DocumentPath("docs/gen/FINDINGS.md", language)
		if err != nil {
			return nil, "", err
		}
		evidenceMD := documents[evidencePath]
		documents[findingsPath] = docbundle.EscapeMarkdownTags(findingsMD)
		if language == defaultLanguage {
			defaultDocument = evidenceMD
		}
	}
	if defaultDocument == "" {
		return nil, "", fmt.Errorf("no evidence view exists for default language %q", defaultLanguage)
	}
	return documents, defaultDocument, nil
}

func writeEvidenceBundle(domainDir string, documents map[string]string, machine []byte) (err error) {
	genDir := filepath.Join(domainDir, "docs", "gen")
	if err := validateEvidenceDocumentTargets(domainDir, documents); err != nil {
		return err
	}
	// A half-written bundle mixes two reports.
	snapshot, err := snapshotFiles(nil, snapshotTree{root: genDir})
	if err != nil {
		return err
	}
	defer snapshot.release()
	defer func() {
		if err != nil {
			err = snapshot.undo(err)
		}
	}()
	paths := make([]string, 0, len(documents)+1)
	for relative := range documents {
		paths = append(paths, filepath.Join(domainDir, filepath.FromSlash(relative)))
	}
	sort.Strings(paths)
	contents := make([][]byte, 0, len(paths)+1)
	for _, path := range paths {
		relative, err := filepath.Rel(domainDir, path)
		if err != nil {
			return err
		}
		contents = append(contents, []byte(documents[filepath.ToSlash(relative)]))
	}
	rawPath := filepath.Join(genDir, "evidence.json")
	if machine != nil {
		paths = append(paths, rawPath)
		contents = append(contents, machine)
	}
	if err := writeFilesParallel(paths, contents); err != nil {
		return err
	}
	if machine == nil {
		if err := removeGeneratedEvidenceJSON(genDir); err != nil {
			return err
		}
	}
	candidates, err := docbundle.ReportCandidates(genDir)
	if err != nil {
		return err
	}
	stale := docbundle.StalePaths(candidates, paths, nil)
	for _, path := range stale {
		relative, err := filepath.Rel(domainDir, path)
		if err != nil {
			return err
		}
		owned := generatedReportDocumentPredicate(filepath.ToSlash(relative))
		if owned == nil {
			continue
		}
		exists, generated, err := inspectGeneratedOutput(path, owned)
		if err != nil {
			return err
		}
		if !exists || !generated {
			continue
		}
		if err := fsio.Remove(path); err != nil {
			return fmt.Errorf("remove obsolete evidence view %s: %w", path, err)
		}
	}
	return nil
}

func validateEvidenceDocumentTargets(domainDir string, documents map[string]string) error {
	relativePaths := make([]string, 0, len(documents))
	for relative := range documents {
		relativePaths = append(relativePaths, relative)
	}
	sort.Strings(relativePaths)
	for _, relative := range relativePaths {
		owns := generatedReportDocumentPredicate(relative)
		if owns == nil {
			return fmt.Errorf("evidence renderer returned an unowned report path %q", relative)
		}
		path := filepath.Join(domainDir, filepath.FromSlash(relative))
		exists, generated, err := inspectGeneratedOutput(path, owns)
		if err != nil {
			return err
		}
		if exists && !generated {
			return fmt.Errorf("refusing to overwrite authored or unrecognized evidence report %s", path)
		}
	}
	return nil
}

func generatedReportDocumentPredicate(relative string) func(string) bool {
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(relative)))
	if !strings.HasPrefix(clean, "docs/gen/") {
		if strings.Contains(clean, "/") {
			return nil
		}
		clean = filepath.ToSlash(filepath.Join("docs", "gen", clean))
	}
	if !docbundle.OwnedDomainPath(clean) {
		return nil
	}
	name := filepath.Base(clean)
	if docbundle.IsEvidenceShardPath(clean) {
		return generator.IsGeneratedEvidence
	}
	switch {
	case name == "EVIDENCE.md" || strings.HasPrefix(name, "EVIDENCE.") && strings.HasSuffix(name, ".md"):
		return generator.IsGeneratedEvidence
	case name == "FINDINGS.md" || strings.HasPrefix(name, "FINDINGS.") && strings.HasSuffix(name, ".md"):
		return generator.IsGeneratedFindings
	default:
		return nil
	}
}

func reportHasFailures(report evidence.Report) bool {
	if report.Conformance.HasBlockingIssues() {
		return true
	}
	for _, finding := range report.Findings {
		if finding.Disposition != evidence.FindingDispositionQualification {
			return true
		}
	}
	for _, source := range report.Sources {
		if source.Status != "verified" {
			return true
		}
	}
	for _, req := range report.Requirements {
		if req.CoverageStatus == "discrepancy" {
			return true
		}
		for _, test := range req.Tests {
			if failingVerdict(test.Verdict) {
				return true
			}
			for _, artifact := range test.Artifacts {
				if failingVerdict(artifact.Verdict) || observationsHaveFailures(artifact.Observations) {
					return true
				}
			}
		}
	}
	return false
}

func failingVerdict(verdict string) bool {
	switch strings.ToLower(strings.TrimSpace(verdict)) {
	case "fail", "failed", "failure", "error", "unavailable", "execution_unavailable":
		return true
	default:
		return false
	}
}

func observationsHaveFailures(observations []evidence.Observation) bool {
	for _, observation := range observations {
		if !observation.Passed {
			return true
		}
	}
	return false
}
