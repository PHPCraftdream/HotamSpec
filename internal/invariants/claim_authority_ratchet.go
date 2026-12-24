package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

var _ = All.MustRegister("check_claim_authority_ratchet", Invariant{
	Name:  "check_claim_authority_ratchet",
	Canon: methodology.Domain,
	Claim: "once a domain's manifest.json has been observed with claim_authority:\"scenario\", a later manifest that no " +
		"longer resolves claim_authority:\"scenario\" is a regression violation (task #388/W0.1, symmetric with " +
		"check_discipline_ratchet's own F2 ratchet for discipline:\"full\") -- the ratchet pin lives in graph.lock " +
		"(ClaimAuthorityScenarioObserved, written by loader.WriteLock).",
	Rule: "RULE: for the domain graph actually being checked (g.DomainDir), read graph.lock's " +
		"ClaimAuthorityScenarioObserved pin (loader.ReadClaimAuthorityPin). IF the lock does not exist (no graph.lock on " +
		"disk) OR the pin is false (the domain was never observed as claim_authority:\"scenario\", including locks " +
		"written before this field existed), this check is a HONEST NO-OP. OTHERWISE (the pin is true -- the domain WAS " +
		"claim_authority:\"scenario\" at some point, recorded by WriteLock's ratchet), IF g.ClaimAuthorityScenario is " +
		"true (the live manifest still resolves claim_authority:\"scenario\"), no violation (happy path -- domain stayed " +
		"claim_authority:scenario). OTHERWISE (pin is true but live claim_authority is no longer \"scenario\" -- the " +
		"resolver removed or downgraded the manifest key), this check fires ONE violation naming the domain and the " +
		"regression. Domain-level (fires once per all-violations run), matching check_discipline_ratchet's shape.",
	Why: "task #388 (W0.1): claim_authority:\"scenario\" is check_claim_matches_scenario's own opt-in trigger (split " +
		"apart from discipline:\"full\" precisely so a domain's consent to Claim's exact-drift gate is EXPLICIT and " +
		"SEPARATE, not implied by an unrelated discipline flag -- see claim_scenario_current.go's own doc comment). " +
		"Once a domain has made that explicit promise, silently withdrawing it would be the identical class of quiet " +
		"regression check_discipline_ratchet (F2, task W7.2) already closed for discipline:\"full\" itself -- a " +
		"resolver could otherwise flip claim_authority:\"scenario\" on, let check_claim_matches_scenario run clean for " +
		"a while, then quietly remove the key and have that check become an honest no-op again with zero signal. This " +
		"check closes that gap using the SAME lock-file mechanism check_discipline_ratchet already established: " +
		"loader.WriteLock now additionally records ClaimAuthorityScenarioObserved (a one-way ratchet -- once true, " +
		"never false), and this check reads that pin and compares it against the live manifest claim_authority. " +
		"References: check_discipline_ratchet (the established ratchet precedent, internal/invariants/" +
		"discipline_ratchet.go), loader.WriteLock/ReadClaimAuthorityPin (the pin mechanism).",
	Check: claimAuthorityRatchet.check,
})
