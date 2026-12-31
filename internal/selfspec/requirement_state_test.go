package selfspec

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	recordervendor "github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
)

// requirementStateFixtureReq mirrors claimDeriveFixtureReq (claim_derive_test.go)
// but additionally accepts an explicit Claim, since RequirementState's
// PROVEN/STALE split depends on whether Claim already matches a fresh
// re-derivation.
func requirementStateFixtureReq(id, claim string, verifiedBy []string) ontology.Requirement {
	r := syncFixtureReq(id)
	r.Claim = claim
	r.VerifiedBy = verifiedBy
	r.Enforceability = ontology.EnforceabilityENFORCEABLE
	return r
}

// requirementStateFailingTestSrc is a genuine, COMPILING Go test that always
// fails its own assertion -- used to drive RequirementState into FAILING
// (as opposed to a compile error, which would be an infra-adjacent case
// gate.TestRunResult.CompileFailed also covers, exercised separately below).
const requirementStateFailingTestSrc = `package model

import "testing"

func TestBrdPackage_SignOff_AlwaysFails(t *testing.T) {
	t.Fatalf("this test always fails, by design")
}
`

// requirementStateCompileFailTestSrc references an undefined symbol so the
// package fails to BUILD -- proves RequirementState treats CompileFailed the
// same as a real test failure (FAILING), not as UNVERIFIED.
const requirementStateCompileFailTestSrc = `package model

import "testing"

func TestBrdPackage_SignOff_DoesNotCompile(t *testing.T) {
	_ = thisSymbolDoesNotExistAnywhere
	t.Fatalf("unreachable")
}
`

// fixtureAtoms reads the atoms of a writeClaimDeriveFixtureModule module.
func fixtureAtoms(root string) AtomSources {
	return func(session *gate.ExecutionSession) (*gate.AtomSourceIndex, error) {
		return session.SourceIndexForGraph(&ontology.Graph{DomainDir: root, SelfExecutingAtoms: true, SelfExecutingAtomPackages: []string{"model"}, AtomRecorderImportPath: "example.com/claimderive/hotamspec"})
	}
}

// TestRequirementState_NoCarrier proves a requirement with zero verified_by
// entries is NO_CARRIER -- nothing to prove or disprove.
func TestRequirementState_NoCarrier(t *testing.T) {
	r := requirementStateFixtureReq("R-state-no-carrier", "some claim", nil)
	got, _ := RequirementState(r, t.TempDir(), nil)
	if got != "NO_CARRIER" {
		t.Fatalf("RequirementState = %q, want NO_CARRIER", got)
	}
	if _, ok := ontology.RequirementProofLifecycle.Matches(got); !ok {
		t.Fatalf("%q is not a valid state in RequirementProofLifecycle", got)
	}
}

// TestRequirementState_UnverifiedWhenEntryUnresolvable proves a declared but
// malformed/unresolvable verified_by entry (no test ever actually runs)
// yields UNVERIFIED, not NO_CARRIER and not FAILING.
func TestRequirementState_UnverifiedWhenEntryUnresolvable(t *testing.T) {
	r := requirementStateFixtureReq("R-state-unverified", "some claim",
		[]string{"model/does_not_exist_test.go:TestNoSuchTest"})
	got, _ := RequirementState(r, t.TempDir(), nil)
	if got != "UNVERIFIED" {
		t.Fatalf("RequirementState = %q, want UNVERIFIED", got)
	}
}

// TestRequirementState_UnverifiedWhenEntryMalformed proves a syntactically
// malformed verified_by entry (no ":" separator) also yields UNVERIFIED --
// ParseFileColonSymbol fails, so the entry is skipped, contributing no
// verdict, exactly like ScenarioClaim's own skip.
func TestRequirementState_UnverifiedWhenEntryMalformed(t *testing.T) {
	r := requirementStateFixtureReq("R-state-malformed", "some claim",
		[]string{"not-a-file-colon-symbol-entry"})
	got, _ := RequirementState(r, t.TempDir(), nil)
	if got != "UNVERIFIED" {
		t.Fatalf("RequirementState = %q, want UNVERIFIED", got)
	}
}

// TestRequirementState_FailingWhenTestFails proves a verified_by entry that
// resolves, compiles, and runs but does NOT pass yields FAILING.
func TestRequirementState_FailingWhenTestFails(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module is compiled and run via gate.RunVerifiedByTestRecording (RequirementState) to drive the verdict to FAILING; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": requirementStateFailingTestSrc,
	})
	r := requirementStateFixtureReq("R-state-failing", "some claim",
		[]string{"model/impl_test.go:TestBrdPackage_SignOff_AlwaysFails"})
	got, _ := RequirementState(r, root, nil)
	if got != "FAILING" {
		t.Fatalf("RequirementState = %q, want FAILING", got)
	}
}

// TestRequirementState_FailingWhenCompileFails proves a verified_by entry
// whose package fails to BUILD is also FAILING (CompileFailed counts as not
// passing), not UNVERIFIED -- a real red bar, not merely "no verdict yet".
func TestRequirementState_FailingWhenCompileFails(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module that fails to BUILD is compiled via gate.RunVerifiedByTestRecording (RequirementState) to drive the verdict to FAILING; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": requirementStateCompileFailTestSrc,
	})
	r := requirementStateFixtureReq("R-state-compilefail", "some claim",
		[]string{"model/impl_test.go:TestBrdPackage_SignOff_DoesNotCompile"})
	got, _ := RequirementState(r, root, nil)
	if got != "FAILING" {
		t.Fatalf("RequirementState = %q, want FAILING", got)
	}
}

// TestRequirementState_ProvenWhenClaimMatchesFreshScenario proves the
// healthy terminal case: verified_by passes AND resolves a scenario, and the
// committed Claim already equals that scenario's title -> PROVEN.
func TestRequirementState_ProvenWhenClaimMatchesFreshScenario(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module is compiled and run TWICE via gate.RunVerifiedByTestRecording (once for the pass/fail verdict, once via ScenarioClaim for the PROVEN/STALE comparison); skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": claimDeriveFixtureSingleTestSrc("example.com/claimderive"),
	})
	claim := "sign-off is rejected while a blocker is outstanding"
	r := requirementStateFixtureReq("R-claim-derive-single", claim,
		[]string{"model/impl_test.go:TestBrdPackage_SignOff_RejectsBlockers"})
	got, _ := RequirementState(r, root, nil)
	if got != "PROVEN" {
		t.Fatalf("RequirementState = %q, want PROVEN", got)
	}
}

// TestRequirementState_ProvenWhenNoScenarioNarrated proves a passing,
// NON-narrating verified_by test (no hotamspec.NewScenario call at all) is
// also PROVEN: there is no scenario text to drift against, so passing
// evidence alone is enough -- mirrors check_claim_matches_scenario's own
// "cannot prove drift either way" skip, but on the positive (proven) side.
func TestRequirementState_ProvenWhenNoScenarioNarrated(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module (plain, non-narrating test) is compiled and run TWICE via gate.RunVerifiedByTestRecording (verdict + ScenarioClaim); skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": claimDeriveFixturePlainTestSrc,
	})
	r := requirementStateFixtureReq("R-state-plain-proven", "a hand-authored claim, never derived",
		[]string{"model/impl_test.go:TestBrdPackage_SignOff_Plain"})
	got, _ := RequirementState(r, root, nil)
	if got != "PROVEN" {
		t.Fatalf("RequirementState = %q, want PROVEN", got)
	}
}

// TestRequirementState_StaleWhenClaimDrifted proves the drift case: the
// verified_by test passes and narrates a scenario, but the committed Claim
// disagrees with the CURRENT scenario title -> STALE, mirroring
// check_claim_matches_scenario's own RED case exactly.
func TestRequirementState_ProvenWhenEmptyAtomTitleFallsBackToSourcePhrase(t *testing.T) {
	if testing.Short() {
		t.Skip("atom title fallback runs real recording; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl.go": `package model
type Catalog struct{}
// catalog covers the language
func (Catalog) Supported() bool { return true }
`,
		"impl_test.go": `package model
import (
 "testing"
 "example.com/claimderive/hotamspec"
)
func TestCatalogSupported(t *testing.T) { hotamspec.Holds(t, (Catalog{}).Supported) }
`,
	})
	// Real atom recording leaves Title empty. Fresh derivation must recover
	// the source phrase rather than treating the empty title as drift.
	r := requirementStateFixtureReq("R-catalog-supported", "catalog covers the language", []string{"model/impl_test.go:TestCatalogSupported"})
	if got, _ := RequirementState(r, root, nil); got != "PROVEN" {
		t.Fatalf("RequirementState = %q, want PROVEN for blank atom title", got)
	}
	atoms := fixtureAtoms(root)
	r.Claim = "Catalog covers the language."
	if got, _ := RequirementState(r, root, atoms); got != "PROVEN" {
		t.Fatalf("RequirementState = %q, want PROVEN when Claim matches the atom's derived text", got)
	}
	r.Claim = "catalog covers every language"
	if got, _ := RequirementState(r, root, atoms); got != "STALE" {
		t.Fatalf("RequirementState = %q, want STALE when Claim drifted from the atom's derived text", got)
	}
}

// An atom narrated as a scenario in the same test (shop: an order paid,
// shipped and delivered, then its final state as the atom) takes its Claim from
// the atom alone; the scenario title must not turn it STALE, and an atom of
// another requirement recorded by the same test is not its text either.
func TestRequirementState_NarratedAtomIsProvenByItsOwnAtom(t *testing.T) {
	if testing.Short() {
		t.Skip("atom proof state runs real recording; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl.go": `package model
type Door struct{ Open bool }
// A door is open after it is opened
func (d Door) IsOpen() bool { return d.Open }
// A door is locked only while closed
func (d Door) Locked() bool { return !d.Open }
`,
		"impl_test.go": `package model
import (
 "testing"
 "example.com/claimderive/hotamspec"
)
func TestDoorJourney(t *testing.T) {
 hotamspec.Holds(t, Door{Open: true}.IsOpen)
 hotamspec.Holds(t, Door{Open: false}.Locked)
 s := hotamspec.NewScenario(t, "R-door-is-open", "A closed door is opened")
 s.Given("a closed door")
 s.When("someone opens it")
 s.Then("it is open", Door{Open: true}.IsOpen())
}
`,
	})
	atoms := fixtureAtoms(root)
	r := requirementStateFixtureReq("R-door-is-open", "A door is open after it is opened.", []string{"model/impl_test.go:TestDoorJourney"})
	if got, _ := RequirementState(r, root, atoms); got != "PROVEN" {
		t.Fatalf("RequirementState = %q, want PROVEN: the scenario title and the other atom are not this requirement's text", got)
	}
	r.Claim = "A door is open whenever it exists."
	if got, _ := RequirementState(r, root, atoms); got != "STALE" {
		t.Fatalf("RequirementState = %q, want STALE when the Claim drifted from its own atom", got)
	}
}

// An atom found in the code keeps the id its requirement had before, so its records
// carry another one; and a passing test that no longer records it proves nothing.
func TestRequirementState_AtomIsFoundByItsMethodOrNotProven(t *testing.T) {
	if testing.Short() {
		t.Skip("atom proof state runs real recording; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl.go": `package model
type Door struct{ Open bool }
// A door is open after it is opened
func (d Door) IsOpen() bool { return d.Open }
// A door is locked only while closed
func (d Door) Locked() bool { return !d.Open }
`,
		"impl_test.go": `package model
import (
 "testing"
 "example.com/claimderive/hotamspec"
)
func TestDoorIsOpen(t *testing.T) {
 hotamspec.Holds(t, Door{Open: true}.IsOpen)
 hotamspec.Holds(t, Door{Open: false}.Locked)
}
func TestDoorLocked(t *testing.T) { hotamspec.Holds(t, Door{Open: false}.Locked) }
`,
	})
	const (
		text   = "A door is open after it is opened."
		own    = "model/impl_test.go:TestDoorIsOpen"
		others = "model/impl_test.go:TestDoorLocked"
	)
	atoms := fixtureAtoms(root)
	unreadable := func(*gate.ExecutionSession) (*gate.AtomSourceIndex, error) { return nil, errors.New("no sources") }
	for name, c := range map[string]struct {
		id           string
		claim        string
		verifiedBy   []string
		sources      AtomSources
		discovered   bool
		want, reason string
	}{
		"its text":                     {"R-entrance", text, []string{own}, atoms, true, "PROVEN", ""},
		"another text":                 {"R-entrance", "A door is open.", []string{own}, atoms, true, "STALE", text},
		"the text of the other atom":   {"R-entrance", "A door is locked only while closed.", []string{own}, atoms, true, "STALE", text},
		"only another atom recorded":   {"R-entrance", text, []string{others}, atoms, true, "UNVERIFIED", others},
		"one of two tests records it":  {"R-entrance", text, []string{own, others}, atoms, true, "UNVERIFIED", others},
		"a plain test of a plain rule": {"R-entrance", text, []string{others}, atoms, false, "PROVEN", ""},
		"a test of another file":       {"R-entrance", text, []string{"model/moved_test.go:TestDoorIsOpen"}, atoms, true, "UNVERIFIED", "is not there"},
		"unreadable sources":           {"R-entrance", text, []string{own}, unreadable, true, "UNVERIFIED", "no sources"},
		"the id of the other atom":     {"R-door-locked", text, []string{own}, atoms, true, "PROVEN", ""},
	} {
		r := requirementStateFixtureReq(c.id, c.claim, c.verifiedBy)
		r.ImplementedBy = []string{"model/impl.go:Door.IsOpen"}
		r.AtomDiscovered = c.discovered
		got, reason := RequirementState(r, root, c.sources)
		if got != c.want || !strings.Contains(reason, c.reason) || (reason == "") != (c.reason == "") {
			t.Errorf("%s: %q because %q, want %q because of %q", name, got, reason, c.want, c.reason)
		}
	}
}

func TestRequirementState_StaleWhenClaimDrifted(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module is compiled and run TWICE via gate.RunVerifiedByTestRecording (verdict + ScenarioClaim) to drive the drift verdict to STALE; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": claimDeriveFixtureSingleTestSrc("example.com/claimderive"),
	})
	r := requirementStateFixtureReq("R-claim-derive-single", "a stale claim that no longer matches the scenario",
		[]string{"model/impl_test.go:TestBrdPackage_SignOff_RejectsBlockers"})
	got, _ := RequirementState(r, root, nil)
	if got != "STALE" {
		t.Fatalf("RequirementState = %q, want STALE", got)
	}
}

// TestRequirementState_MultiVerifiedByAllMustPass proves that when a
// requirement carries MULTIPLE verified_by entries, ALL must pass for the
// overall verdict to reach PROVEN/STALE -- one failing entry alongside a
// passing one is FAILING, not a partial credit state.
func TestRequirementState_MultiVerifiedByAllMustPass(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: a real fixture module with two verified_by entries is compiled and run via gate.RunVerifiedByTestRecording for each entry; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"scenario_test.go": claimDeriveFixtureSingleTestSrc("example.com/claimderive"),
		"failing_test.go":  requirementStateFailingTestSrc,
	})
	r := requirementStateFixtureReq("R-state-multi-mixed", "some claim", []string{
		"model/scenario_test.go:TestBrdPackage_SignOff_RejectsBlockers",
		"model/failing_test.go:TestBrdPackage_SignOff_AlwaysFails",
	})
	got, _ := RequirementState(r, root, nil)
	if got != "FAILING" {
		t.Fatalf("RequirementState = %q, want FAILING (one of two verified_by entries fails)", got)
	}
}

// TestRequirementState_MUTATION_TransitionsAcrossLifecycle drives ONE
// requirement fixture through NO_CARRIER -> UNVERIFIED -> FAILING -> STALE
// -> PROVEN by mutating its verified_by/Claim/on-disk test body between
// reads, proving RequirementState is a live re-derivation (never a cached or
// stored value) -- the same mutation-probe shape
// TestCheckClaimMatchesScenario_MUTATION_StaleAfterTitleEditWithoutResync
// (claim_scenario_current_test.go) already established for the drift half
// alone; this test walks the FULL proof lifecycle in one place.
func TestRequirementState_MUTATION_TransitionsAcrossLifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("requirement-state e2e: steps 3-5 write a real Go module to disk and recompile/re-run it repeatedly via gate.RunVerifiedByTestRecording (RequirementState + ScenarioClaim) across the FAILING/STALE/PROVEN transitions; skipped in -short")
	}
	reqID := "R-claim-derive-single"

	// 1. NO_CARRIER: no verified_by at all yet.
	r := requirementStateFixtureReq(reqID, "placeholder claim", nil)
	if got, _ := RequirementState(r, t.TempDir(), nil); got != "NO_CARRIER" {
		t.Fatalf("step 1 (no carrier): got %q, want NO_CARRIER", got)
	}

	// 2. UNVERIFIED: verified_by declared but the entry points outside any
	// resolvable Go module (no go.mod exists yet anywhere on disk for it) --
	// gate.RunVerifiedByTestRecording returns a non-nil Err (ModuleRoot
	// lookup fails), which RequirementState treats identically to Skipped:
	// no verdict either way, contributing nothing.
	r.VerifiedBy = []string{"model/impl_test.go:TestBrdPackage_SignOff_RejectsBlockers"}
	if got, _ := RequirementState(r, t.TempDir(), nil); got != "UNVERIFIED" {
		t.Fatalf("step 2 (unverified): got %q, want UNVERIFIED", got)
	}

	// 3. FAILING: a real module now exists and the test file exists, but the
	// test fails.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/statemutation\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatalf("WriteFile go.mod: %v", err)
	}
	modelDir := filepath.Join(root, "model")
	if err := os.MkdirAll(modelDir, 0o755); err != nil {
		t.Fatalf("MkdirAll model: %v", err)
	}
	if err := os.WriteFile(filepath.Join(modelDir, "impl_test.go"), []byte(`package model

import "testing"

func TestBrdPackage_SignOff_RejectsBlockers(t *testing.T) {
	t.Fatalf("not implemented yet")
}
`), 0o644); err != nil {
		t.Fatalf("WriteFile impl_test.go (failing): %v", err)
	}
	if got, _ := RequirementState(r, root, nil); got != "FAILING" {
		t.Fatalf("step 3 (failing): got %q, want FAILING", got)
	}

	// 4. STALE: the test is rewritten to pass and narrate a scenario, but
	// Claim is not updated to match.
	if err := os.WriteFile(filepath.Join(modelDir, "impl.go"), []byte(claimDeriveFixtureImplSrc), 0o644); err != nil {
		t.Fatalf("WriteFile impl.go: %v", err)
	}
	hotamspecDir := filepath.Join(root, "hotamspec")
	if err := os.MkdirAll(hotamspecDir, 0o755); err != nil {
		t.Fatalf("MkdirAll hotamspec: %v", err)
	}
	if err := os.WriteFile(filepath.Join(hotamspecDir, "hotamspec.go"), []byte(recordervendor.BodyForHash()), 0o644); err != nil {
		t.Fatalf("WriteFile vendored hotamspec.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(modelDir, "impl_test.go"), []byte(claimDeriveFixtureSingleTestSrc("example.com/statemutation")), 0o644); err != nil {
		t.Fatalf("WriteFile impl_test.go (scenario): %v", err)
	}
	if got, _ := RequirementState(r, root, nil); got != "STALE" {
		t.Fatalf("step 4 (stale): got %q, want STALE", got)
	}

	// 5. PROVEN: Claim is re-derived (mirroring `hotam sync-domain`) to match
	// the currently-passing scenario.
	fresh, ok := ScenarioClaim(func(file, test string) gate.RecordingResult {
		return gate.RunVerifiedByTestRecording(root, file, test, "")
	}, r)
	if !ok {
		t.Fatalf("step 5 setup: expected a derivable fresh Claim")
	}
	r.Claim = fresh
	if got, _ := RequirementState(r, root, nil); got != "PROVEN" {
		t.Fatalf("step 5 (proven): got %q, want PROVEN", got)
	}
}

// Go runs the test of that name that is built here; one in a file that is not proves
// nothing, though it is written there.
func TestRequirementState_CountsOnlyTheFileThatIsBuilt(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"here_test.go": "package model\n\nimport tt \"testing\"\n\nfunc TestPolicy(t *tt.T) {\n\tif 1 != 1 {\n\t\tt.Fatal()\n\t}\n}\n",
		"away_test.go": "//go:build ignore\n\npackage model\n\nimport \"testing\"\n\nfunc TestPolicy(t *testing.T) { t.Fatal() }\n",
	})
	for file, want := range map[string]string{"here_test.go": "PROVEN", "away_test.go": "UNVERIFIED"} {
		r := requirementStateFixtureReq("R-policy", "policy", []string{"model/" + file + ":TestPolicy"})
		if got, reason := RequirementState(r, root, nil); got != want || want == "UNVERIFIED" && !strings.Contains(reason, "not built here") {
			t.Errorf("%s: %s (%s), want %s", file, got, reason, want)
		}
	}
}
