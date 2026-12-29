package main

import (
	"fmt"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

// syncCommand is the command that writes the requirements in g's code to its graph.
func syncCommand(g *ontology.Graph) string {
	if g.SelfHosting {
		return "sync-self"
	}
	return "sync-domain"
}

// projectAtoms refreshes in g the atoms discovered in code. It adds none: a new
// one is written by the sync command first.
func projectAtoms(g *ontology.Graph, domainDir string, atomSnapshot *gate.AtomExecutionSnapshot) error {
	if g.SelfExecutingAtoms && len(g.Requirements) > 0 {
		overrides, err := atomOverrides(g, domainDir)
		if err != nil {
			return fmt.Errorf("gen-spec: atom registry: %w", err)
		}
		discovered, err := selfspec.DiscoverAtomsFromSnapshot(gate.SpecRootForGraph(g), g.DomainDir, overrides, atomSnapshot)
		if err != nil {
			return fmt.Errorf("gen-spec: discover atoms: %w", err)
		}
		for _, req := range g.Requirements {
			if req.Status == ontology.StatusREJECTED || !requiresAtomDiscovered(req, g.SelfExecutingAtomPackages) {
				continue
			}
			if _, ok := discovered.Get(req.ID); !ok {
				return fmt.Errorf("gen-spec: atom %s vanished; run %s to resolve lifecycle changes", req.ID, syncCommand(g))
			}
		}
		if err := selfspec.MergeIntoGraph(g, discovered); err != nil {
			if strings.Contains(err.Error(), "not found in graph") {
				return fmt.Errorf("gen-spec: merge atoms: %w\n  the spec in code is ahead of graph.json (a new atom or registry entry was authored but not projected yet): run `hotam %s --domain %s` (dry run first, then --confirm-hash), then gen-spec again", err, syncCommand(g), domainDir)
			}
			return fmt.Errorf("gen-spec: merge atoms: %w", err)
		}
	}
	if g.SelfExecutingAtoms {
		if err := loader.ValidateGraph(g); err != nil {
			return fmt.Errorf("gen-spec: validate projected graph: %w", err)
		}
	}

	return nil
}
