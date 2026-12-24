package invariants

import (
	"fmt"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// doorRatchet checks one one-way manifest opt-in: graph.lock pins that the
// domain declared it, so a manifest that no longer does is a regression.
type doorRatchet struct {
	name    string
	pin     func(graphPath string) (observed, exists bool)
	open    func(*ontology.Graph) bool
	message func(*ontology.Graph) string
}

// check is a no-op without an on-disk domain, a lock or a pin.
func (r doorRatchet) check(g *ontology.Graph) []Violation {
	if g.DomainDir == "" {
		return nil
	}
	observed, exists := r.pin(graphPathForDomainDir(g.DomainDir))
	if !exists || !observed || r.open(g) {
		return nil
	}
	return []Violation{{Check: r.name, ID: g.DomainDir, Message: r.message(g)}}
}

var (
	disciplineRatchet = doorRatchet{
		name: "check_discipline_ratchet",
		pin:  loader.ReadDisciplinePin,
		open: func(g *ontology.Graph) bool { return g.Discipline == loader.DisciplineFull },
		message: func(g *ontology.Graph) string {
			return fmt.Sprintf(
				"discipline regression detected for %s: graph.lock pins discipline:\"full\" as previously observed, "+
					"but the current manifest.json no longer resolves discipline:\"full\" (current value: %q) -- "+
					"The scenario-spec design makes the discipline:\"full\" flip a ONE-WAY door; "+
					"restore \"discipline\": \"full\" in manifest.json, or if the downgrade is intentional, delete the \"discipline_full_observed\" line "+
					"from graph.lock by hand in a reviewed commit (no command resets the pin)",
				g.DomainDir, g.Discipline)
		},
	}
	claimAuthorityRatchet = doorRatchet{
		name: "check_claim_authority_ratchet",
		pin:  loader.ReadClaimAuthorityPin,
		open: func(g *ontology.Graph) bool { return g.ClaimAuthorityScenario },
		message: func(g *ontology.Graph) string {
			return fmt.Sprintf(
				"claim_authority regression detected for %s: graph.lock pins claim_authority:\"scenario\" as previously "+
					"observed, but the current manifest.json no longer resolves claim_authority:\"scenario\" -- task #388 "+
					"(W0.1) makes the claim_authority:\"scenario\" flip a ONE-WAY door, symmetric with discipline:\"full\"'s "+
					"own F2 ratchet (check_discipline_ratchet); restore \"claim_authority\": \"scenario\" in manifest.json, "+
					"or if the downgrade is intentional, delete the \"claim_authority_scenario_observed\" line "+
					"from graph.lock by hand in a reviewed commit (no command resets the pin)",
				g.DomainDir)
		},
	}
	publicSurfaceAuthorityRatchet = doorRatchet{
		name: "check_public_surface_authority_ratchet",
		pin:  loader.ReadPublicSurfaceAuthorityPin,
		open: func(g *ontology.Graph) bool { return g.PublicSurfaceAuthorityLinked },
		message: func(g *ontology.Graph) string {
			return fmt.Sprintf(
				"public_surface_authority regression detected for %s: graph.lock pins public_surface_authority:\"linked\" "+
					"as previously observed, but the current manifest.json no longer resolves "+
					"public_surface_authority:\"linked\" -- task #396 (W1.4) makes the public_surface_authority:\"linked\" "+
					"flip a ONE-WAY door, symmetric with discipline:\"full\"'s own F2 ratchet (check_discipline_ratchet) and "+
					"claim_authority:\"scenario\"'s own ratchet (check_claim_authority_ratchet); restore "+
					"\"public_surface_authority\": \"linked\" in manifest.json, or if the downgrade is intentional, delete the \"public_surface_authority_linked_observed\" line "+
					"from graph.lock by hand in a reviewed commit (no command resets the pin)",
				g.DomainDir)
		},
	}
	scenarioAuthorityRatchet = doorRatchet{
		name: "check_scenario_authority_ratchet",
		pin:  loader.ReadScenarioAuthorityPin,
		open: func(g *ontology.Graph) bool { return g.ScenarioAuthorityQuality },
		message: func(g *ontology.Graph) string {
			return fmt.Sprintf(
				"scenario_authority regression detected for %s: graph.lock pins scenario_authority:\"quality\" as "+
					"previously observed, but the current manifest.json no longer resolves "+
					"scenario_authority:\"quality\" -- task #397 (W1.5) makes the scenario_authority:\"quality\" flip a "+
					"ONE-WAY door, symmetric with discipline:\"full\"'s own F2 ratchet (check_discipline_ratchet), "+
					"claim_authority:\"scenario\"'s own ratchet (check_claim_authority_ratchet), and "+
					"public_surface_authority:\"linked\"'s own ratchet (check_public_surface_authority_ratchet); restore "+
					"\"scenario_authority\": \"quality\" in manifest.json, or if the downgrade is intentional, delete the \"scenario_authority_quality_observed\" line "+
					"from graph.lock by hand in a reviewed commit (no command resets the pin)",
				g.DomainDir)
		},
	}
	atomShapeRatchet = doorRatchet{
		name: "check_atom_shape_ratchet",
		pin:  loader.ReadAtomShapePin,
		open: func(g *ontology.Graph) bool { return g.AtomShapeStrict },
		message: func(g *ontology.Graph) string {
			return fmt.Sprintf(
				"atom_shape regression for %s: graph.lock pins atom_shape:\"strict\" as observed, but manifest.json no longer "+
					"declares it; restore \"atom_shape\": \"strict\", or if dropping it is intended, delete the "+
					"\"atom_shape_strict_observed\" line from graph.lock by hand in a reviewed commit (no command resets the pin)", g.DomainDir)
		},
	}
)
