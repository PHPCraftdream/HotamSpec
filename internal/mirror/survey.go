package mirror

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Survey says where reading is owed in a domain: the atoms whose phrase and
// code nobody has read, the readings whose pair changed since, and the current
// readings that found the phrase and the code apart. It is computed live from
// the authored source and the mark store, outside the deterministic diagnosis
// and the generated documents; the engine still records no verdict.
//
// The unit of reading is the requirement. In an atom domain a requirement is
// one atom with its own pair, so a reading is a reading of that atom; the pair
// stops at every other atom (AtomRefs), so editing one atom never makes the
// reading of another stale unless they share a helper or a test.
type Survey struct {
	// Atoms counts the requirements whose implemented_by names an atom: a
	// documented method with no parameters and one result.
	Atoms int `json:"atoms"`
	// Current counts the requirements whose latest reading is of the current
	// pair and found the phrase and the code to match.
	Current int `json:"current"`
	// Unread lists the atoms with no recorded reading.
	Unread []string `json:"unread"`
	// Stale lists the requirements whose pair changed after their latest
	// reading: atoms, and any other requirement someone has read.
	Stale []string `json:"stale"`
	// Questions lists the current readings whose verdict is not "matches":
	// the reader found the phrase and the code apart (mismatch, partial) or
	// could not judge. Each is a question for the analyst, never a quiet edit
	// of the phrase or the code.
	Questions []Question `json:"questions"`
	// Unreadable lists the requirements whose pair cannot be fingerprinted.
	Unreadable []Question `json:"unreadable"`
}

// Question is one requirement the survey cannot leave to the agent alone.
type Question struct {
	RequirementID string `json:"requirement_id"`
	// Verdict is the latest reading's verdict; empty for an unreadable pair.
	Verdict string `json:"verdict,omitempty"`
	// Note is the reading's rationale, or why the pair cannot be read.
	Note string `json:"note"`
}

// Owed reports whether anything is left to read or to ask.
func (s Survey) Owed() bool {
	return len(s.Unread)+len(s.Stale)+len(s.Questions)+len(s.Unreadable) > 0
}

// Take surveys g against marks. Requirements are visited in id order; a
// REJECTED requirement owes no reading.
func Take(g *ontology.Graph, marks []Mark) Survey {
	specRoot := gate.SpecRootForGraph(g)
	atomRefs := AtomRefs(g)
	packages := map[string]*gate.PackageFuncs{}
	read := map[string]bool{}
	for _, m := range marks {
		read[m.RequirementID] = true
	}
	reqs := append([]ontology.Requirement(nil), g.Requirements...)
	sort.SliceStable(reqs, func(i, j int) bool { return reqs[i].ID < reqs[j].ID })

	s := Survey{Unread: []string{}, Stale: []string{}, Questions: []Question{}, Unreadable: []Question{}}
	for _, r := range reqs {
		if r.Status == "REJECTED" {
			continue
		}
		atom := namesAtom(specRoot, r.ImplementedBy, atomRefs, packages)
		if !atom && !read[r.ID] {
			continue
		}
		if atom {
			s.Atoms++
		}
		hash, _, err := pairIn(specRoot, r.Claim, r.ImplementedBy, r.VerifiedBy, atomRefs, packages)
		if err != nil {
			s.Unreadable = append(s.Unreadable, Question{RequirementID: r.ID, Note: err.Error()})
			continue
		}
		state, latest := StateOf(marks, r.ID, hash)
		switch {
		case state == StateNone:
			s.Unread = append(s.Unread, r.ID)
		case state == StateStale:
			s.Stale = append(s.Stale, r.ID)
		case latest.Verdict == "matches":
			s.Current++
		default:
			s.Questions = append(s.Questions, Question{RequirementID: r.ID, Verdict: latest.Verdict, Note: latest.Rationale})
		}
	}
	return s
}

// namesAtom reports whether one of refs resolves to a method that stands as
// an atom: documented, with no parameters and one result.
func namesAtom(specRoot string, refs []string, atomRefs map[string]bool, packages map[string]*gate.PackageFuncs) bool {
	for _, ref := range refs {
		file, symbol, ok := gate.ParseFileColonSymbol(ref)
		if !ok || !strings.HasSuffix(file, ".go") {
			continue
		}
		dir := filepath.Dir(filepath.Join(specRoot, filepath.FromSlash(file)))
		pkg, err := gate.CachedPackageFuncs(specRoot, dir, atomRefs, packages)
		if err != nil || pkg == nil {
			continue
		}
		if pf := pkg.Lookup(symbol); pf != nil && pf.Atom && pf.Ref == ref {
			return true
		}
	}
	return false
}
