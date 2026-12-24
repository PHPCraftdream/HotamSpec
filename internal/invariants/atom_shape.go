package invariants

import (
	"fmt"
	"path/filepath"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// checkAtomShapeStrict holds every proven atom of a domain that declared
// "atom_shape": "strict" to a shape a reader can check against its phrase at a
// glance (gate.StrictShape): a short body, at most one branching level, no
// loops, goroutines, defer or select, no writes to the receiver, and calls only
// to atoms, helpers of the same shape or the standard library. An atom or
// helper marked `//hotam:composite <reason>` is exempt and counted as shape
// debt (gate.AtomShapeDebt), never a violation. Structural only: whether the code
// does what the phrase says stays the mirror reading's job.
func checkAtomShapeStrict(g *ontology.Graph) (out []Violation) {
	if !g.SelfExecutingAtoms || !g.AtomShapeStrict {
		return nil
	}
	root := gate.SpecRootForGraph(g)
	view, index, err := InvocationSourceIndex(g)
	if view != nil && view.InvocationState != g.InvocationState {
		defer func() {
			if closeErr := CloseInvocation(view); closeErr != nil {
				out = append(out, Violation{Check: "execution_session_close", ID: root, Message: closeErr.Error()})
			}
		}()
	}
	g = view
	if err != nil {
		return []Violation{{Check: "check_atom_shape_strict", ID: root, Message: err.Error()}}
	}
	verdicts, err := strictShapeVerdicts(root, g, index)
	if err != nil {
		return []Violation{{Check: "check_atom_shape_strict", ID: root, Message: err.Error()}}
	}
	reported := map[gate.ShapeIssue]bool{} // a helper reached by several atoms is reported once
	narrated := narratedConditions(g)
	for _, v := range verdicts {
		if v.exampleAsLaw && !narrated[v.id] {
			out = append(out, Violation{Check: "check_atom_shape_strict", ID: v.id, Message: fmt.Sprintf(
				"%s reads as a law, but it is proven only on objects its bare examples built and the text does not show "+
					"them — make the examples rule cases (hotamspec.WithCase with WithInput), narrate the condition (a "+
					"scenario with Given), or mark the method %s if it holds for every object", v.link, gate.InvariantDirective)})
		}
		for _, issue := range v.verdict.Issues {
			if reported[issue] {
				continue
			}
			reported[issue] = true
			out = append(out, Violation{Check: "check_atom_shape_strict", ID: v.id, Message: fmt.Sprintf(
				"%s (line %d) %s — atom_shape \"strict\" asks for a body a reader checks against its phrase at a glance; "+
					"split it into smaller atoms or a helper of the same shape, or mark it `//hotam:composite <reason>` "+
					"(listed as shape debt, not a violation)", issue.Ref, issue.Line, issue.Reason)})
		}
	}
	return out
}

// narratedConditions lists the requirements a recorded narrative gives a
// condition for.
func narratedConditions(g *ontology.Graph) map[string]bool {
	out := map[string]bool{}
	_, snapshot, err := InvocationExecutionSnapshot(g)
	if err != nil || snapshot == nil {
		return out
	}
	for _, run := range snapshot.PackageRuns {
		for _, raw := range run.Artifacts {
			if id, ok := gate.NarratedCondition(raw.RawJSON); ok {
				out[id] = true
			}
		}
	}
	return out
}

type atomShapeVerdict struct {
	exampleAsLaw bool
	id           string // the requirement the atom proves
	link         string // its implemented_by ref
	verdict      gate.ShapeVerdict
}

// strictShapeVerdicts reads the shape of every distinct atom subject that a
// passing test recorded, in requirement order.
func strictShapeVerdicts(root string, g *ontology.Graph, index *gate.AtomSourceIndex) ([]atomShapeVerdict, error) {
	packages := map[string]*gate.PackageFuncs{}
	done := map[string]bool{}
	lawDone := map[string]bool{}
	var out []atomShapeVerdict
	var firstErr error
	// The recorded subjects are the atoms; a documented method no test records
	// is a helper, whose shape belongs to the atom that calls it.
	subjects := map[string]bool{}
	atomArtifacts(g, func(_ string, a gate.AtomArtifact) {
		for _, step := range a.Steps {
			if source, err := index.Resolve(step.Subject); err == nil {
				subjects[source.Link()] = true
			}
		}
	})
	atomArtifacts(g, func(id string, a gate.AtomArtifact) {
		// The first step is the requirement's own atom; the rest are evidence.
		if a.Mode != "rule" && len(a.Steps) > 0 && !lawDone[id] {
			if source, err := index.Resolve(a.Steps[0].Subject); err == nil {
				dir := filepath.Dir(filepath.Join(root, filepath.FromSlash(source.File)))
				if pkg, err := gate.LoadPackageFuncs(root, dir); err == nil {
					if start := pkg.Lookup(source.Symbol); start != nil && pkg.ExampleAsLaw(start) {
						lawDone[id] = true
						out = append(out, atomShapeVerdict{id: id, link: source.Link(), exampleAsLaw: true})
					}
				}
			}
		}
		for _, step := range a.Steps {
			source, err := index.Resolve(step.Subject)
			if err != nil || done[source.Link()] {
				continue
			}
			done[source.Link()] = true
			dir := filepath.Dir(filepath.Join(root, filepath.FromSlash(source.File)))
			pkg := packages[dir]
			if pkg == nil {
				if pkg, err = gate.LoadPackageFuncs(root, dir); err != nil {
					if firstErr == nil {
						firstErr = err
					}
					continue
				}
				pkg.LimitAtomsTo(subjects)
				packages[dir] = pkg
			}
			start := pkg.Lookup(source.Symbol)
			if start == nil {
				continue
			}
			out = append(out, atomShapeVerdict{id: id, link: source.Link(), verdict: pkg.StrictShape(start, gate.ModulePathFor(dir))})
		}
	})
	return out, firstErr
}

// checkAtomShapeRatchet is the one-way door for atom_shape:"strict", the same
// graph.lock pin mechanism as check_scenario_authority_ratchet: once WriteLock
// has observed the flag, a manifest that drops it is a regression.
func checkAtomShapeRatchet(g *ontology.Graph) []Violation {
	if g.DomainDir == "" {
		return nil
	}
	observed, exists := loader.ReadAtomShapePin(graphPathForDomainDir(g.DomainDir))
	if !exists || !observed || g.AtomShapeStrict {
		return nil
	}
	return []Violation{{Check: "check_atom_shape_ratchet", ID: g.DomainDir, Message: fmt.Sprintf(
		"atom_shape regression for %s: graph.lock pins atom_shape:\"strict\" as observed, but manifest.json no longer "+
			"declares it; restore \"atom_shape\": \"strict\", or if dropping it is intended, delete the "+
			"\"atom_shape_strict_observed\" line from graph.lock by hand in a reviewed commit (no command resets the pin)", g.DomainDir)}}
}

var _ = All.MustRegister("check_atom_shape_strict", Invariant{
	Name:  "check_atom_shape_strict",
	Canon: methodology.Domain,
	Claim: "in a domain that declares atom_shape:\"strict\", every proven atom and every helper it reaches has at most " +
		fmt.Sprintf("%d statements (nested included) and %d branching level, ", gate.StrictAtomMaxStatements, gate.StrictAtomMaxBranchDepth) +
		"no loop, goroutine, defer or select, no write to its receiver, and calls only atoms, helpers of the same shape " +
		"or the standard library — unless marked `//hotam:composite <reason>`, which is shape debt, not a violation; " +
		"and no bare example of an object with state stands for a law",
	Rule: "RULE: honest no-op unless the domain is self_executing_atoms AND its manifest declares atom_shape:\"strict\". " +
		"Otherwise resolve each recorded atom subject (gate.AtomSourceIndex), load its package (gate.LoadPackageFuncs) " +
		"and apply gate.StrictShape to the atom and the helpers it reaches; one violation per issue, naming the atom or " +
		"helper, the line and the way out. A fact or holds atom whose method reads a receiver with state is also a " +
		"violation unless a narrated Given states its condition or it is marked `//hotam:invariant`.",
	Why: "An analyst's requirement is trustworthy only if a reader can see at a glance that the method does what its " +
		"generated sentence says. Branching rules stay allowed for conformance, so shortness is a separate, opt-in " +
		"obligation (R-opt-in-trigger-owns-its-own-obligations), with an escape for an atom that is composite on " +
		"purpose. Decided under delegation DG-5, docs/reviews/2026-12-15-analyst-plan-decisions.md (T-12).",
	Check: checkAtomShapeStrict,
})

var _ = All.MustRegister("check_atom_shape_ratchet", Invariant{
	Name:  "check_atom_shape_ratchet",
	Canon: methodology.Domain,
	Claim: "once graph.lock has observed atom_shape:\"strict\", a manifest that no longer declares it is a regression",
	Rule: "RULE: read graph.lock's atom_shape_strict_observed pin (loader.ReadAtomShapePin); no lock or no pin is an " +
		"honest no-op; a pin with a live manifest that still declares atom_shape:\"strict\" is clean; otherwise one " +
		"violation for the domain.",
	Why: "The same one-way door as check_scenario_authority_ratchet: a promise a domain made public in its manifest " +
		"cannot be withdrawn silently, or check_atom_shape_strict would fall back to a no-op with no signal.",
	Check: checkAtomShapeRatchet,
})
