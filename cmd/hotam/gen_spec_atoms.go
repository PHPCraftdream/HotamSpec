package main

import (
	"fmt"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

// projectAtoms merges the atoms discovered in code into g, as sync would.
func projectAtoms(g *ontology.Graph, domainDir, today string, atomSnapshot *gate.AtomExecutionSnapshot) error {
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
				return fmt.Errorf("gen-spec: atom %s vanished; run sync-domain to resolve lifecycle changes", req.ID)
			}
		}
		// Self-hosting mirrors sync-self's projection (SyncGraph: appends
		// atom-derived requirements the on-disk graph does not have yet);
		// consumer domains keep the mirror-only merge.
		if g.SelfHosting {
			if _, err := selfspec.SyncGraph(g, discovered, today); err != nil {
				return fmt.Errorf("gen-spec: merge atoms: %w", err)
			}
		} else if err := selfspec.MergeIntoGraph(g, discovered); err != nil {
			if strings.Contains(err.Error(), "not found in graph") {
				return fmt.Errorf("gen-spec: merge atoms: %w\n  the spec in code is ahead of graph.json (a new atom or registry entry was authored but not projected yet): run `hotam sync-domain --domain %s` (dry run first, then --confirm-hash), then gen-spec again", err, domainDir)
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
