package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

const genDocsCurrentCheck = "check_gen_docs_current"

func init() {
	inv := mustGetInvariant(genDocsCurrentCheck)
	inv.PostProcessCheck = func(g *ontology.Graph, _ []invariants.Violation) []invariants.Violation {
		return checkGenDocsCurrent(g)
	}
	invariants.All.Update(genDocsCurrentCheck, inv)
}

// checkGenDocsCurrent compares the committed documents no narrower check
// judges with the gen-spec rendering of the same graph.
func checkGenDocsCurrent(g *ontology.Graph) []invariants.Violation {
	if g.DomainDir == "" || len(g.Languages) > 0 {
		return nil
	}
	if _, err := os.Stat(filepath.Join(g.DomainDir, "docs", "gen")); os.IsNotExist(err) {
		return nil
	}
	domain := relPathForDisplay(g.DomainDir)
	p, files, err := committedDocuments(g)
	if err != nil {
		return []invariants.Violation{{
			Check:   genDocsCurrentCheck,
			ID:      g.DomainDir,
			Message: fmt.Sprintf("cannot render the generated documents, so they cannot be called current: %v; fix this, then run `hotam gen-spec --domain %s`", err, domain),
		}}
	}
	var out []invariants.Violation
	skipFramework := frameworkInAnotherLanguage(p.repoRoot, g.DomainDir)
	for _, file := range files {
		// check_engine_docs_fingerprint_current owns the engine stamp.
		if filepath.Base(file.path) == "ENGINE-VERSION.md" || isAuthoredFrameworkFile(p.frameworkDir(), file.path) {
			continue
		}
		if rel, err := filepath.Rel(p.frameworkDir(), file.path); skipFramework && err == nil && filepath.IsLocal(rel) {
			continue
		}
		committed, err := fsio.ReadText(file.path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || string(committed) != string(file.content) {
			problem := "is stale or was edited by hand"
			if err != nil {
				problem = fmt.Sprintf("cannot be read (%v)", err)
			}
			out = append(out, invariants.Violation{
				Check:   genDocsCurrentCheck,
				ID:      file.path,
				Message: fmt.Sprintf("%s %s; run `hotam gen-spec --domain %s`", relPathForDisplay(file.path), problem, domain),
			})
		}
	}
	return out
}

// committedDocuments renders the graph gen-spec would render from: with the
// atoms in code merged into a copy of g.
func committedDocuments(g *ontology.Graph) (projection, []projectedFile, error) {
	if g.SelfExecutingAtoms {
		view, snapshot, err := invariants.InvocationExecutionSnapshot(g)
		if err != nil {
			return projection{}, nil, err
		}
		view.Requirements = slices.Clone(view.Requirements)
		for i := range view.Requirements {
			view.Requirements[i].History = slices.Clip(view.Requirements[i].History)
		}
		// No date: the copy is thrown away.
		if err := projectAtoms(view, view.DomainDir, "", snapshot); err != nil {
			return projection{}, nil, err
		}
		g = view
	}
	p, err := newProjection(g, g.DomainDir, "", "", "")
	if err != nil {
		return p, nil, err
	}
	files, err := p.genDocFiles(false, nil)
	if err != nil {
		return p, nil, err
	}
	graphFiles, err := p.graphJSONFiles()
	if err != nil {
		return p, nil, err
	}
	return p, append(append(files, graphFiles...), p.selfDocFiles()...), nil
}
