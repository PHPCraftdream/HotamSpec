package proposal

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

type snapshot struct {
	Claim          string
	ClaimTexts     string
	AtomKind       string
	Cases          string
	ClauseLinks    string
	Strength       string
	Applicability  string
	Precedence     string
	Owner          string
	Status         string
	Why            string
	Assumptions    []string
	Enforcement    string
	EnforcedBy     []string
	Relations      []ontology.Relation
	Enforceability string
	MTag           string
	Summary        string
	CreatedAt      string
	SettledAt      string
	LastReviewedAt string
	ReviewAfter    string
	Evidence       []string
	SourceRefs     []string
	BlockedOn      string
	Topic          string
	ImplementedBy  []string
	VerifiedBy     []string
	SourceLinks    []ontology.SourceLink
	Coverage       *ontology.CoverageDeclaration
	GateSignoffs   []ontology.GateSignoff
}

func snapshotFrom(r ontology.Requirement) snapshot {
	rel := make([]ontology.Relation, len(r.Relations))
	copy(rel, r.Relations)
	ass := append([]string(nil), r.Assumptions...)
	eb := append([]string(nil), r.EnforcedBy...)
	ib := append([]string(nil), r.ImplementedBy...)
	vb := append([]string(nil), r.VerifiedBy...)
	sl := append([]ontology.SourceLink(nil), r.SourceLinks...)
	coverage := cloneCoverageDeclaration(r.Coverage)
	ev := append([]string(nil), r.Evidence...)
	sr := append([]string(nil), r.SourceRefs...)
	gs := append([]ontology.GateSignoff(nil), r.GateSignoffs...)
	return snapshot{
		ClaimTexts:     metadataKey(r.ClaimTexts),
		AtomKind:       r.AtomKind,
		Cases:          metadataKey(r.Cases),
		ClauseLinks:    metadataKey(r.ClauseLinks),
		Strength:       r.Strength,
		Applicability:  metadataKey(r.Applicability),
		Precedence:     metadataKey(r.Precedence),
		Claim:          r.Claim,
		Owner:          r.Owner,
		Status:         r.Status,
		Why:            r.Why,
		Assumptions:    ass,
		Enforcement:    r.Enforcement,
		EnforcedBy:     eb,
		Relations:      rel,
		Enforceability: r.Enforceability,
		MTag:           r.MTag,
		Summary:        r.Summary,
		CreatedAt:      r.CreatedAt,
		SettledAt:      r.SettledAt,
		LastReviewedAt: r.LastReviewedAt,
		ReviewAfter:    r.ReviewAfter,
		Evidence:       ev,
		SourceRefs:     sr,
		BlockedOn:      r.BlockedOn,
		Topic:          r.Topic,
		ImplementedBy:  ib,
		VerifiedBy:     vb,
		SourceLinks:    sl,
		Coverage:       coverage,
		GateSignoffs:   gs,
	}
}

func abbrev(s string, limit int) string {
	text := strings.Join(strings.Fields(s), " ")
	runes := []rune(text)
	if len(runes) > limit {
		text = string(runes[:limit-1]) + "…"
	}
	return text
}

func abbrevSlice(in []string) string {
	parts := make([]string, len(in))
	for i, s := range in {
		parts[i] = s
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func normDefaultEnforcement(v string) string {
	if v == "" {
		return ontology.EnforcementPROSE
	}
	return v
}

func normDefaultEnforceability(v string) string {
	if v == "" {
		return ontology.EnforceabilityENFORCEABLE
	}
	return v
}

func summarizeFieldDiff(old snapshot, applied snapshot) string {
	type fieldDiff struct {
		name string
		oldS string
		newS string
	}
	list := func(name string, old, applied []string) fieldDiff {
		d := fieldDiff{name, sliceKey(old), sliceKey(applied)}
		// ["a, b"] and ["a", "b"] read alike.
		if d.oldS == d.newS && !slices.Equal(old, applied) {
			d.oldS, d.newS = metadataKey(old), metadataKey(applied)
		}
		return d
	}
	diffs := []fieldDiff{
		{"claim", old.Claim, applied.Claim},
		{"owner", old.Owner, applied.Owner},
		{"status", old.Status, applied.Status},
		{"why", old.Why, applied.Why},
		list("assumptions", old.Assumptions, applied.Assumptions),
		{"enforcement", normDefaultEnforcement(old.Enforcement), normDefaultEnforcement(applied.Enforcement)},
		list("enforced_by", old.EnforcedBy, applied.EnforcedBy),
		{"relations", relationKey(old.Relations), relationKey(applied.Relations)},
		{"enforceability", normDefaultEnforceability(old.Enforceability), normDefaultEnforceability(applied.Enforceability)},
		{"m_tag", old.MTag, applied.MTag},
		{"summary", old.Summary, applied.Summary},
		{"created_at", old.CreatedAt, applied.CreatedAt},
		{"settled_at", old.SettledAt, applied.SettledAt},
		{"last_reviewed_at", old.LastReviewedAt, applied.LastReviewedAt},
		{"review_after", old.ReviewAfter, applied.ReviewAfter},
		list("evidence", old.Evidence, applied.Evidence),
		list("source_refs", old.SourceRefs, applied.SourceRefs),
		{"blocked_on", old.BlockedOn, applied.BlockedOn},
		{"topic", old.Topic, applied.Topic},
		list("implemented_by", old.ImplementedBy, applied.ImplementedBy),
		list("verified_by", old.VerifiedBy, applied.VerifiedBy),
		{"source_links", sourceLinkKey(old.SourceLinks), sourceLinkKey(applied.SourceLinks)},
		{"coverage", coverageKey(old.Coverage), coverageKey(applied.Coverage)},
		{"gate_signoffs", gateSignoffKey(old.GateSignoffs), gateSignoffKey(applied.GateSignoffs)},
		{"claim_texts", old.ClaimTexts, applied.ClaimTexts},
		{"atom_kind", old.AtomKind, applied.AtomKind},
		{"cases", old.Cases, applied.Cases},
		{"clause_links", old.ClauseLinks, applied.ClauseLinks},
		{"strength", old.Strength, applied.Strength},
		{"applicability", old.Applicability, applied.Applicability},
		{"precedence", old.Precedence, applied.Precedence},
	}
	var parts []string
	for _, d := range diffs {
		if d.oldS == d.newS {
			continue
		}
		parts = append(parts, d.name+": "+abbrev(d.oldS, 150)+"→"+abbrev(d.newS, 150))
	}
	return strings.Join(parts, "; ")
}
func metadataKey(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(encoded)
}

func sliceKey(in []string) string {
	if len(in) == 0 {
		return abbrevSlice(nil)
	}
	return abbrevSlice(in)
}

// gateSignoffKey renders a Requirement's GateSignoffs list into a stable,
// comparable string for summarizeFieldDiff's before/after diff, mirroring
// relationKey's shape for ontology.Relation. Deferred entries include their
// reason (a deferred_reason change on an otherwise-identical stage/state
// pair is itself a meaningful edit worth surfacing in History).
func gateSignoffKey(in []ontology.GateSignoff) string {
	if len(in) == 0 {
		return "[]"
	}
	parts := make([]string, len(in))
	for i, gs := range in {
		parts[i] = "(" + gs.Stage + ", " + gs.State + ", " + gs.PipelineRun + ", " + gs.DeferredReason + ")"
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func relationKey(in []ontology.Relation) string {
	if len(in) == 0 {
		return "[]"
	}
	parts := make([]string, len(in))
	for i, r := range in {
		parts[i] = "(" + r.Kind + ", " + r.Target + ")"
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
func sourceLinkKey(in []ontology.SourceLink) string {
	if len(in) == 0 {
		return "[]"
	}
	parts := make([]string, len(in))
	for i, link := range in {
		parts[i] = "(" + link.SourceID + ", " + link.Anchor + ")"
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
func coverageKey(coverage *ontology.CoverageDeclaration) string {
	if coverage == nil {
		return ""
	}
	return "(" + coverage.Status + ", " + coverage.Rationale + ", " + coverage.Profile + ")"
}
