package main

import (
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// lostAtom is a graph requirement the domain's code no longer produces.
type lostAtom struct {
	req       ontology.Requirement
	successor *ontology.Requirement // the new atom it most likely became, nil when unclear
}

// lostAtoms lists every live requirement of the graph that reg lacks, in graph
// order, each with its likely successor among the atoms new to the graph.
func lostAtoms(before []ontology.Requirement, reg *registry.Registry[ontology.Requirement]) []lostAtom {
	known := map[string]bool{}
	var lost []lostAtom
	for _, r := range before {
		known[r.ID] = true
		if r.Status == ontology.StatusREJECTED {
			continue
		}
		if _, ok := reg.Get(r.ID); !ok {
			lost = append(lost, lostAtom{req: r})
		}
	}
	var fresh []ontology.Requirement
	for _, r := range reg.All() {
		if !known[r.ID] && len(r.ImplementedBy) > 0 {
			fresh = append(fresh, r)
		}
	}
	claimedBy := map[string][]int{}
	for i := range lost {
		if s := likelySuccessor(lost[i].req, fresh); s != nil {
			lost[i].successor = s
			claimedBy[s.ID] = append(claimedBy[s.ID], i)
		}
	}
	// One atom cannot be the same rule as two old ones.
	for _, claimants := range claimedBy {
		if len(claimants) > 1 {
			for _, i := range claimants {
				lost[i].successor = nil
			}
		}
	}
	return lost
}

// likelySuccessor returns the one atom that shares the most with old, or nil
// when too little is shared or two atoms share equally much.
func likelySuccessor(old ontology.Requirement, fresh []ontology.Requirement) *ontology.Requirement {
	const enough = 3
	best, bestScore, tied := -1, 0, false
	for i, r := range fresh {
		switch score := atomLikeness(old, r); {
		case score > bestScore:
			best, bestScore, tied = i, score, false
		case score == bestScore:
			tied = true
		}
	}
	if best < 0 || bestScore < enough || tied {
		return nil
	}
	return &fresh[best]
}

// atomLikeness counts what two atoms share. The claim carries the phrase and
// the executed value, so it weighs as much as all the names together.
func atomLikeness(a, b ontology.Requirement) int {
	score := 0
	if a.Claim == b.Claim {
		score += 3
	}
	aType, aMethod := atomSubject(a)
	bType, bMethod := atomSubject(b)
	if aMethod != "" && aMethod == bMethod {
		score++
	}
	if aType != "" && aType == bType {
		score++
	}
	if t := atomTest(a); t != "" && t == atomTest(b) {
		score++
	}
	return score
}

// atomSubject splits "dir/file.go:Type.Method" into "dir:Type" and "Method".
func atomSubject(r ontology.Requirement) (typ, method string) {
	if len(r.ImplementedBy) == 0 {
		return "", ""
	}
	file, symbol, _ := strings.Cut(r.ImplementedBy[0], ":")
	typ, method, ok := strings.Cut(symbol, ".")
	if !ok {
		return "", ""
	}
	return path.Dir(file) + ":" + typ, method
}

func atomTest(r ontology.Requirement) string {
	if len(r.VerifiedBy) == 0 {
		return ""
	}
	_, test, _ := strings.Cut(r.VerifiedBy[0], ":")
	return test
}

// The package name in the printed entries before refuseLostAtoms fills it in.
const entryPackage = "\x00pkg"

// refuseLostAtoms is nil when nothing is lost, else one error that names every
// lost requirement and prints the registry entries for both ways out; pkg is the
// package the registry takes its Requirement type from.
func refuseLostAtoms(before []ontology.Requirement, reg *registry.Registry[ontology.Requirement], pkg string) error {
	lost := lostAtoms(before, reg)
	if len(lost) == 0 {
		return nil
	}
	var list, keep, retire strings.Builder
	for _, l := range lost {
		old := l.req
		if l.successor == nil {
			fmt.Fprintf(&list, "  %s — no likely successor\n", old.ID)
			fmt.Fprintf(&retire, "%s\n", retiredEntry(old, "<why the rule is gone>"))
			continue
		}
		s := l.successor
		fmt.Fprintf(&list, "  %s — probably %s now (%s)\n", old.ID, s.ID, s.ImplementedBy[0])
		fmt.Fprintf(&keep, "\tRequirements.MustRegister(%q, "+entryPackage+".Requirement{ID: %q, ImplementedBy: []string{%q}})\n", old.ID, old.ID, s.ImplementedBy[0])
		fmt.Fprintf(&retire, "%s\n\tRequirements.MustRegister(%q, "+entryPackage+".Requirement{ID: %q, ImplementedBy: []string{%q}, Relations: []"+entryPackage+".Relation{{Kind: \"replaces\", Target: %q}}})\n",
			retiredEntry(old, "REPLACES by "+s.ID+": <why the rule changed>"), s.ID, s.ID, s.ImplementedBy[0], old.ID)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d requirement(s) of the graph no longer have an executed atom:\n%s", len(lost), list.String())
	b.WriteString("\nA requirement never disappears silently: add entries to the requirements registry, then run this again.\n")
	if keep.Len() > 0 {
		b.WriteString("\nThe rule is the same and only the code was renamed: keep the ID, with its history and acceptances.\n\n")
		b.WriteString(keep.String())
	}
	b.WriteString("\nThe rule is gone or became another one: declare the old ID REJECTED, with replaces on its successor.\n\n")
	b.WriteString(retire.String())
	return errors.New(strings.TrimRight(strings.ReplaceAll(b.String(), entryPackage+".", pkg+"."), "\n"))
}

func retiredEntry(old ontology.Requirement, why string) string {
	return fmt.Sprintf("\tRequirements.MustRegister(%q, "+entryPackage+".Requirement{ID: %q, Status: \"REJECTED\", Owner: %q, Claim: %q, Why: %q, Enforcement: \"PROSE\", Enforceability: \"ENFORCEABLE\"})",
		old.ID, old.ID, old.Owner, old.Claim, "REJECTED — "+why)
}
