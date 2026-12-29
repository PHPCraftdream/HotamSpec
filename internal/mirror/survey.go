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

	// Accepting is true once anyone has accepted a rule of this domain (a
	// gate_signoffs entry at the acceptance stage). Until then acceptance is
	// not asked of the domain and Unaccepted stays empty: a domain with no
	// analyst sees no acceptance lines.
	Accepting bool `json:"accepting"`
	// Accepted counts the requirements whose latest acceptance is SIGNED for
	// the current pair.
	Accepted int `json:"accepted"`
	// Unaccepted lists, once the domain is Accepting, the atoms nobody has
	// accepted (or whose latest acceptance entry is not SIGNED).
	Unaccepted []string `json:"unaccepted"`
	// AcceptedChanged lists the requirements whose latest acceptance was
	// given for another pair: the phrase, the code or the examples changed
	// after the person accepted. Each is shown to them again.
	AcceptedChanged []string `json:"accepted_changed"`

	// OldFingerprint lists the ids of Stale and AcceptedChanged that are
	// there because the record predates the current PairVersion.
	OldFingerprint []string `json:"old_fingerprint,omitempty"`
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

// AcceptanceOwed reports whether a rule waits for acceptance or for being
// accepted again.
func (s Survey) AcceptanceOwed() bool {
	return len(s.Unaccepted)+len(s.AcceptedChanged) > 0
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

	s := Survey{Unread: []string{}, Stale: []string{}, Questions: []Question{}, Unreadable: []Question{},
		Unaccepted: []string{}, AcceptedChanged: []string{}}
	var unaccepted []string
	for _, r := range reqs {
		if r.Status == "REJECTED" {
			continue
		}
		accepted := LatestAcceptance(r) != nil
		s.Accepting = s.Accepting || accepted
		atom := namesAtom(specRoot, r.ImplementedBy, atomRefs, packages)
		if !atom && !read[r.ID] && !accepted {
			continue
		}
		if atom {
			s.Atoms++
		}
		hash, _, err := pairIn(specRoot, ClaimOf(r), r.ImplementedBy, r.VerifiedBy, atomRefs, packages)
		if err != nil {
			s.Unreadable = append(s.Unreadable, Question{RequirementID: r.ID, Note: err.Error()})
			continue
		}
		old := false
		switch acceptanceOf(r, hash) {
		case acceptanceCurrent:
			s.Accepted++
		case acceptanceChanged:
			s.AcceptedChanged = append(s.AcceptedChanged, r.ID)
			old = OldAcceptance(*LatestAcceptance(r))
		default:
			if atom || accepted {
				unaccepted = append(unaccepted, r.ID)
			}
		}
		if !atom && !read[r.ID] {
			if old {
				s.OldFingerprint = append(s.OldFingerprint, r.ID)
			}
			continue
		}
		state, latest := StateOf(marks, r.ID, hash)
		if old || state == StateStale && latest.OldFingerprint() {
			s.OldFingerprint = append(s.OldFingerprint, r.ID)
		}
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
	if s.Accepting && unaccepted != nil {
		s.Unaccepted = unaccepted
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
