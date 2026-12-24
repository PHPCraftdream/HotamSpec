package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

var _ = All.MustRegister("check_scenario_authority_ratchet", Invariant{
	Name:  "check_scenario_authority_ratchet",
	Canon: methodology.Domain,
	Claim: "once a domain's manifest.json has been observed with scenario_authority:\"quality\", a later manifest " +
		"that no longer resolves scenario_authority:\"quality\" is a regression violation (task #397/W1.5, symmetric " +
		"with check_public_surface_authority_ratchet's own ratchet for public_surface_authority:\"linked\", " +
		"check_claim_authority_ratchet's own ratchet for claim_authority:\"scenario\", and check_discipline_ratchet's " +
		"F2 ratchet for discipline:\"full\") -- the ratchet pin lives in graph.lock " +
		"(ScenarioAuthorityQualityObserved, written by loader.WriteLock).",
	Rule: "RULE: for the domain graph actually being checked (g.DomainDir), read graph.lock's " +
		"ScenarioAuthorityQualityObserved pin (loader.ReadScenarioAuthorityPin). IF the lock does not exist (no " +
		"graph.lock on disk) OR the pin is false (the domain was never observed as scenario_authority:\"quality\", " +
		"including locks written before this field existed), this check is a HONEST NO-OP. OTHERWISE (the pin is " +
		"true -- the domain WAS scenario_authority:\"quality\" at some point, recorded by WriteLock's ratchet), IF " +
		"g.ScenarioAuthorityQuality is true (the live manifest still resolves scenario_authority:\"quality\"), no " +
		"violation (happy path -- domain stayed scenario_authority:quality). OTHERWISE (pin is true but live " +
		"scenario_authority is no longer \"quality\" -- the resolver removed or downgraded the manifest key), this " +
		"check fires ONE violation naming the domain and the regression. Domain-level (fires once per all-violations " +
		"run), matching check_public_surface_authority_ratchet/check_claim_authority_ratchet/" +
		"check_discipline_ratchet's shape. INDEPENDENT of all three of those ratchets -- its own trigger, its own " +
		"lock field, its own live-manifest comparison.",
	Why: "task #397 (W1.5): check_scenario_quality is a BRAND NEW class of duty (every scenario-carrying verified_by " +
		"artifact must have a non-empty title, match the citing requirement's own reqID, carry at least one Then " +
		"step, and -- for a behavioral scenario with a When step -- hold a strict Given-before-When-before-Then " +
		"order), and scenario_authority:\"quality\" is that check's own, separately-declared opt-in trigger -- see " +
		"loader.ScenarioAuthorityQuality's own doc comment for why R-opt-in-trigger-owns-its-own-obligations forbids " +
		"riding in on an already-spent trigger (discipline:\"full\"/claim_authority:\"scenario\"/" +
		"public_surface_authority:\"linked\" were all spent by real or prior consumer domains before this check " +
		"existed). Once a domain has made that explicit promise, silently withdrawing it would be the identical " +
		"class of quiet regression check_discipline_ratchet (F2, task W7.2), check_claim_authority_ratchet (task " +
		"#388/W0.1), and check_public_surface_authority_ratchet (task #396/W1.4) already closed for their own " +
		"triggers -- a resolver could otherwise flip scenario_authority:\"quality\" on, let check_scenario_quality " +
		"run clean for a while, then quietly remove the key and have that check become an honest no-op again with " +
		"zero signal. This check closes that gap using the SAME lock-file mechanism " +
		"check_public_surface_authority_ratchet already established: loader.WriteLock now additionally records " +
		"ScenarioAuthorityQualityObserved (a one-way ratchet -- once true, never false), and this check reads that " +
		"pin and compares it against the live manifest scenario_authority. References: " +
		"check_public_surface_authority_ratchet (the immediate structural precedent, internal/invariants/" +
		"public_surface_authority_ratchet.go), check_claim_authority_ratchet and check_discipline_ratchet (the " +
		"earlier precedents), loader.WriteLock/ReadScenarioAuthorityPin (the pin mechanism), " +
		"R-opt-in-trigger-owns-its-own-obligations (the general law this check's own trigger independence " +
		"instantiates).",
	Check: scenarioAuthorityRatchet.check,
})
