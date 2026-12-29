// Package mirror records a reader's judgment that a requirement's phrase
// matches the code and test that carry it, and notices when the judged pair
// later changes.
//
// The engine NEVER issues the verdict: whether text means what code does is
// a mirror audit by a human or an LLM (R-structural-floor-vs-mirror-audit).
// This package only (1) fingerprints the pair, (2) validates the shape of a
// recorded mark, and (3) reports whether a recorded mark still describes the
// current pair (CURRENT) or the pair changed since (STALE).
package mirror

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

// MarksFile is the append-only mark store, relative to a domain directory.
const MarksFile = "docs/reviews/mirror-marks.json"

// SchemaVersion is the only mark-file schema this package reads and writes.
const SchemaVersion = 1

// PairVersion is the fingerprint's version. 2 added the declarations an atom
// reaches and hashes code as tokens. A reading of an older version never
// matches, so it reads STALE.
const PairVersion = 2

// Verdicts a reader may record.
var Verdicts = rules.Verdicts

// ReviewerKinds a mark may name.
var ReviewerKinds = rules.ReviewerKinds

// Mark is one recorded reading of one requirement's pair.
type Mark struct {
	RequirementID string `json:"requirement_id"`
	PairHash      string `json:"pair_hash"`
	Verdict       string `json:"verdict"`
	ReviewerKind  string `json:"reviewer_kind"`
	Reviewer      string `json:"reviewer"`
	Date          string `json:"date"`
	Rationale     string `json:"rationale"`
	DecisionRef   string `json:"decision_ref,omitempty"`
	PairVersion   int    `json:"pair_version,omitempty"` // absent means 1
}

// OldFingerprint reports a mark recorded before the current PairVersion.
func (m Mark) OldFingerprint() bool { return m.PairVersion < PairVersion }

// OldFingerprintNote says why such a reading or acceptance no longer holds.
const OldFingerprintNote = "recorded with an older pair fingerprint, which did not cover constants, tables and types"

// File is the on-disk shape of MarksFile.
type File struct {
	SchemaVersion int    `json:"schema_version"`
	Marks         []Mark `json:"marks"`
}

// State says how a recorded mark relates to the current pair.
type State = rules.ReadingState

const (
	// StateNone: no mark was ever recorded for the requirement.
	StateNone State = rules.ReadingAbsent
	// StateCurrent: the latest mark was recorded against the current pair.
	StateCurrent State = rules.ReadingCurrent
	// StateStale: the pair changed after the latest mark; read it again.
	StateStale State = rules.ReadingStale
)

// Part is one fingerprinted piece of a pair, shown to the reader verbatim.
type Part struct {
	Label string // "claim" | "implemented_by" | "helper" | "verified_by" | "decl" | "test_decl"
	Ref   string // "file:symbol" for code parts, empty for the claim
	Text  string

	hashRef, hashText string // hashed instead of Ref and Text when set
}

// Pair fingerprints a requirement's claim together with the code of every
// implemented_by symbol, every helper that code calls (the package functions
// and non-atom methods it reaches, gate.HelperRefs), every verified_by symbol,
// and every other declaration of the module that the implemented_by functions or
// the verified_by tests depend on — consts, tables, types, further functions
// (gate.ReachedDecls; test-only ones are labelled "test_decl"). Code is
// hashed as tokens, so comments and layout do not count. A type-only entry has no function body to
// fingerprint; it is shown as such and contributes only its reference, which
// is the honest limit of the fingerprint. atomRefs are the refs that stand as
// atoms (AtomRefs of the graph): the helper walk stops there and nowhere else.
func Pair(specRoot, claim string, implementedBy, verifiedBy []string, atomRefs map[string]bool) (string, []Part, error) {
	return pairIn(specRoot, claim, implementedBy, verifiedBy, atomRefs, map[string]*gate.PackageFuncs{})
}

// ClaimOf is the text a reading of r covers: its claim, in every language of a
// domain that has several.
func ClaimOf(r ontology.Requirement) string {
	if len(r.ClaimTexts) < 2 {
		return r.Claim
	}
	var lines []string
	for _, language := range slices.Sorted(maps.Keys(r.ClaimTexts)) {
		lines = append(lines, language+": "+r.ClaimTexts[language])
	}
	return strings.Join(lines, "\n")
}

// pairIn is Pair over a package cache shared across calls.
func pairIn(specRoot, claim string, implementedBy, verifiedBy []string, atomRefs map[string]bool, packages map[string]*gate.PackageFuncs) (string, []Part, error) {
	helpers, err := gate.HelperRefs(specRoot, implementedBy, atomRefs, packages)
	if err != nil {
		return "", nil, fmt.Errorf("helpers of %v: %w", implementedBy, err)
	}
	parts := []Part{{Label: "claim", Text: string(fsio.Text([]byte(claim)))}}
	for _, group := range []struct {
		label string
		refs  []string
	}{{"implemented_by", implementedBy}, {"helper", helpers}, {"verified_by", verifiedBy}} {
		for _, ref := range group.refs {
			text, err := symbolSource(specRoot, ref)
			if err != nil {
				return "", nil, fmt.Errorf("%s %q: %w", group.label, ref, err)
			}
			parts = append(parts, Part{Label: group.label, Ref: ref, Text: text, hashText: gate.CanonicalTokens(text)})
		}
	}
	listed := map[string]bool{}
	for _, p := range parts {
		listed[p.Ref] = true
	}
	decls, err := gate.ReachedDecls(specRoot, implementedBy, verifiedBy, atomRefs, listed, packages)
	if err != nil {
		return "", nil, fmt.Errorf("declarations of %v and %v: %w", implementedBy, verifiedBy, err)
	}
	for _, d := range decls {
		label := "decl"
		if d.Test {
			label = "test_decl"
		}
		parts = append(parts, Part{Label: label, Ref: d.Ref, Text: d.Text, hashRef: d.Key, hashText: d.Canon})
	}
	sum := sha256.New()
	fmt.Fprintf(sum, "pair-v%d\x00", PairVersion)
	for _, p := range parts {
		ref, text := p.Ref, p.Text
		if p.hashRef != "" {
			ref = p.hashRef
		}
		if p.hashText != "" {
			text = p.hashText
		}
		sum.Write([]byte(p.Label + "\x00" + ref + "\x00" + text + "\x00\x00"))
	}
	return hex.EncodeToString(sum.Sum(nil)), parts, nil
}

func symbolSource(specRoot, ref string) (string, error) {
	cut := strings.LastIndex(ref, ":")
	if cut <= 0 || cut == len(ref)-1 {
		return "", fmt.Errorf("want file:symbol")
	}
	file, symbol := ref[:cut], ref[cut+1:]
	rng, ok, err := gate.ResolveSpecSymbolRange(specRoot, file, symbol)
	if err != nil {
		return "", err
	}
	if !ok {
		return "(type declaration; body not fingerprinted)", nil
	}
	data, err := os.ReadFile(rng.File)
	if err != nil {
		return "", err
	}
	lines := strings.Split(string(fsio.Text(data)), "\n")
	if rng.StartLine < 1 || rng.EndLine > len(lines) || rng.StartLine > rng.EndLine {
		return "", fmt.Errorf("symbol range %d-%d outside %s", rng.StartLine, rng.EndLine, rng.File)
	}
	return strings.Join(lines[rng.StartLine-1:rng.EndLine], "\n"), nil
}

// Latest returns the most recently recorded mark for id, or nil.
func Latest(marks []Mark, id string) *Mark {
	for i := len(marks) - 1; i >= 0; i-- {
		if marks[i].RequirementID == id {
			m := marks[i]
			return &m
		}
	}
	return nil
}

// StateOf reports how the latest mark for id relates to currentHash.
func StateOf(marks []Mark, id, currentHash string) (State, *Mark) {
	m := Latest(marks, id)
	pair := rules.MarkedPair{Now: currentHash}
	if m != nil {
		pair.Marked, pair.Read = true, m.PairHash
	}
	return pair.State(), m
}

// Problem is one structural defect in a recorded mark.
type Problem struct {
	RequirementID string
	Message       string
}

// Validate checks only the SHAPE of marks, never the meaning of a rationale.
func Validate(marks []Mark) []Problem {
	var out []Problem
	add := func(m Mark, msg string) { out = append(out, Problem{m.RequirementID, msg}) }
	for _, m := range marks {
		if strings.TrimSpace(m.RequirementID) == "" {
			add(m, "requirement_id is empty")
		}
		if len(m.PairHash) != 64 || !isHex(m.PairHash) {
			add(m, "pair_hash must be 64 hex characters")
		}
		reading := rules.Reading{ReviewerKind: m.ReviewerKind, Reviewer: m.Reviewer, Verdict: m.Verdict, Rationale: m.Rationale}
		if !reading.HasVerdict() {
			add(m, fmt.Sprintf("verdict %q not one of %v", m.Verdict, Verdicts))
		}
		if !reading.HasReaderKind() {
			add(m, fmt.Sprintf("reviewer_kind %q not one of %v (the engine never issues a verdict)", m.ReviewerKind, ReviewerKinds))
		}
		if !reading.HasReader() {
			add(m, "reviewer is empty")
		}
		if _, err := time.Parse("2006-01-02", m.Date); err != nil {
			add(m, fmt.Sprintf("date %q is not YYYY-MM-DD", m.Date))
		}
		if !reading.HasReason() {
			add(m, "rationale is empty")
		}
	}
	return out
}

func isHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Load reads the mark store of domainDir; a missing file is no marks.
func Load(domainDir string) ([]Mark, error) {
	path := filepath.Join(domainDir, filepath.FromSlash(MarksFile))
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if f.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("unsupported mirror mark schema version %d in %s", f.SchemaVersion, path)
	}
	return f.Marks, nil
}

// Append validates m and adds it after every existing mark (history is never
// rewritten: a newer mark supersedes an older one by position).
func Append(domainDir string, m Mark) error {
	if problems := Validate([]Mark{m}); len(problems) > 0 {
		return fmt.Errorf("invalid mark: %s", problems[0].Message)
	}
	marks, err := Load(domainDir)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(File{SchemaVersion: SchemaVersion, Marks: append(marks, m)}, "", "  ")
	if err != nil {
		return err
	}
	// Atomic: a killed writer must not truncate the whole reading history.
	return loader.WriteFileAtomic(filepath.Join(domainDir, filepath.FromSlash(MarksFile)), append(data, '\n'))
}

// AtomRefs is every implemented_by ref of a requirement that is not rejected:
// the methods that stand as atoms, each with its own phrase and pair.
func AtomRefs(g *ontology.Graph) map[string]bool {
	refs := map[string]bool{}
	for _, r := range g.Requirements {
		if r.Status == "REJECTED" {
			continue
		}
		for _, ref := range r.ImplementedBy {
			refs[ref] = true
		}
	}
	return refs
}
