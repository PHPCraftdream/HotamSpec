package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

const requirementsSyncedCheck = "check_domain_requirements_match_registry"

func init() {
	inv := mustGetInvariant(requirementsSyncedCheck)
	inv.PostProcessCheck = func(g *ontology.Graph, _ []invariants.Violation) []invariants.Violation {
		return checkDomainRequirementsSynced(g)
	}
	invariants.All.Update(requirementsSyncedCheck, inv)
}

// checkDomainRequirementsSynced asks what `hotam sync-domain` would write and
// reports every requirement it would add or change. Stakeholder-only
// differences are not reported.
func checkDomainRequirementsSynced(g *ontology.Graph) []invariants.Violation {
	if !g.RequirementsAuthorityCode || g.SelfHosting || g.DomainDir == "" {
		return nil
	}
	if _, err := os.Stat(filepath.Join(g.DomainDir, "spec")); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	domain := relPathForDisplay(g.DomainDir)
	report, err := pendingDomainSync(g)
	if err != nil {
		return []invariants.Violation{{
			Check: requirementsSyncedCheck,
			ID:    g.DomainDir,
			Message: fmt.Sprintf("cannot read the requirements from the domain's code, so graph.json cannot be called current: %v\n"+
				"fix the code, then run `hotam sync-domain --domain %s`", err, domain),
		}}
	}
	var out []invariants.Violation
	for _, entry := range report.Entries {
		what := "is in the domain's code but not in graph.json"
		if entry.Kind == selfspec.SyncKindChanged {
			fields := make([]string, len(entry.FieldDiffs))
			for i, d := range entry.FieldDiffs {
				fields[i] = d.Field
			}
			what = "differs between the domain's code and graph.json (" + strings.Join(fields, ", ") + ")"
		}
		out = append(out, invariants.Violation{
			Check:   requirementsSyncedCheck,
			ID:      entry.ID,
			Message: fmt.Sprintf("requirement %s %s; run `hotam sync-domain --domain %s` (dry run, then --confirm-hash)", entry.ID, what, domain),
		})
	}
	if n := len(report.Reordered); n > 0 {
		out = append(out, invariants.Violation{
			Check:   requirementsSyncedCheck,
			ID:      g.DomainDir,
			Message: fmt.Sprintf("the order of %d requirement(s) differs between the domain's code and graph.json; run `hotam sync-domain --domain %s` (dry run, then --confirm-hash)", n, domain),
		})
	}
	return out
}

// pendingDomainSync runs sync-domain's projection on a copy of g. Atoms come
// from this invocation's execution snapshot, so no test runs twice.
func pendingDomainSync(g *ontology.Graph) (*selfspec.SyncReport, error) {
	_, report, err := projectDomainSync(g)
	return report, err
}

// projectDomainSync is pendingDomainSync with the graph sync-domain would write.
func projectDomainSync(g *ontology.Graph) (*ontology.Graph, *selfspec.SyncReport, error) {
	reg, err := domainRegistryFromSubprocess(g.DomainDir)
	if err != nil {
		return nil, nil, err
	}
	specRoot := gate.SpecRootForGraph(g)
	if g.SelfExecutingAtoms {
		_, snapshot, err := invariants.InvocationExecutionSnapshot(g)
		if err != nil {
			return nil, nil, fmt.Errorf("discover atoms: %w", err)
		}
		reg, err = selfspec.DiscoverAtomsFromSnapshot(specRoot, g.DomainDir, reg, snapshot)
		if err != nil {
			return nil, nil, fmt.Errorf("discover atoms: %w", err)
		}
		if lost := lostAtoms(g.Requirements, reg); len(lost) > 0 {
			ids := make([]string, len(lost))
			for i, l := range lost {
				ids[i] = l.req.ID
			}
			return nil, nil, fmt.Errorf("%d requirement(s) no longer have an executed atom: %s; `hotam sync-domain` prints the registry entries that settle them", len(ids), shortIDList(ids))
		}
	} else if g.Discipline == loader.DisciplineFull {
		// sync-domain derives the claim from the scenario title. An empty
		// registry claim is that convention: keep the graph's and run nothing
		// (claim drift is check_claim_matches_scenario's). A non-empty one that
		// differs may be ignored text or a real edit: derive to tell, through
		// this invocation's session.
		graphClaims := make(map[string]string, len(g.Requirements))
		for _, r := range g.Requirements {
			graphClaims[r.ID] = r.Claim
		}
		for _, r := range reg.All() {
			claim, known := graphClaims[r.ID]
			if !known || !selfspec.RequirementInClaimDerivationScope(r) || r.Claim == claim {
				continue
			}
			if r.Claim != "" {
				if derived, ok := invariants.InvocationScenarioClaim(g, r.VerifiedBy); ok {
					claim = derived
				} else {
					continue
				}
			}
			r.Claim = claim
			reg.Update(r.ID, r)
		}
	}

	projected := *g
	projected.Requirements = slices.Clone(g.Requirements)
	for i := range projected.Requirements {
		projected.Requirements[i].History = slices.Clip(projected.Requirements[i].History)
	}
	// No date: the copy and its History are thrown away.
	report, err := selfspec.SyncGraphFrom(&projected, reg, "", "sync-domain")
	return &projected, report, err
}
