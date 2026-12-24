package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

var _ = All.MustRegister("check_public_surface_authority_ratchet", Invariant{
	Name:  "check_public_surface_authority_ratchet",
	Canon: methodology.Domain,
	Claim: "once a domain's manifest.json has been observed with public_surface_authority:\"linked\", a later manifest " +
		"that no longer resolves public_surface_authority:\"linked\" is a regression violation (task #396/W1.4, " +
		"symmetric with check_claim_authority_ratchet's own ratchet for claim_authority:\"scenario\" and " +
		"check_discipline_ratchet's F2 ratchet for discipline:\"full\") -- the ratchet pin lives in graph.lock " +
		"(PublicSurfaceAuthorityLinkedObserved, written by loader.WriteLock).",
	Rule: "RULE: for the domain graph actually being checked (g.DomainDir), read graph.lock's " +
		"PublicSurfaceAuthorityLinkedObserved pin (loader.ReadPublicSurfaceAuthorityPin). IF the lock does not exist " +
		"(no graph.lock on disk) OR the pin is false (the domain was never observed as " +
		"public_surface_authority:\"linked\", including locks written before this field existed), this check is a " +
		"HONEST NO-OP. OTHERWISE (the pin is true -- the domain WAS public_surface_authority:\"linked\" at some point, " +
		"recorded by WriteLock's ratchet), IF g.PublicSurfaceAuthorityLinked is true (the live manifest still resolves " +
		"public_surface_authority:\"linked\"), no violation (happy path -- domain stayed " +
		"public_surface_authority:linked). OTHERWISE (pin is true but live public_surface_authority is no longer " +
		"\"linked\" -- the resolver removed or downgraded the manifest key), this check fires ONE violation naming the " +
		"domain and the regression. Domain-level (fires once per all-violations run), matching " +
		"check_claim_authority_ratchet/check_discipline_ratchet's shape. INDEPENDENT of both of those ratchets -- its " +
		"own trigger, its own lock field, its own live-manifest comparison.",
	Why: "task #396 (W1.4): public_surface_authority:\"linked\" is check_public_surface_linked_or_marked's own opt-in " +
		"trigger (a BRAND NEW, wholly independent trigger, deliberately not co-gated with discipline:\"full\" -- see " +
		"loader.PublicSurfaceAuthorityLinked's own doc comment for why R-opt-in-trigger-owns-its-own-obligations " +
		"forbids riding in on the already-spent discipline:\"full\" trigger prat/gpsm-sm consented to before this check " +
		"existed). Once a domain has made that explicit promise, silently withdrawing it would be the identical class " +
		"of quiet regression check_discipline_ratchet (F2, task W7.2) and check_claim_authority_ratchet (task #388/" +
		"W0.1) already closed for their own triggers -- a resolver could otherwise flip " +
		"public_surface_authority:\"linked\" on, let check_public_surface_linked_or_marked run clean for a while, then " +
		"quietly remove the key and have that check become an honest no-op again with zero signal. This check closes " +
		"that gap using the SAME lock-file mechanism check_claim_authority_ratchet already established: " +
		"loader.WriteLock now additionally records PublicSurfaceAuthorityLinkedObserved (a one-way ratchet -- once " +
		"true, never false), and this check reads that pin and compares it against the live manifest " +
		"public_surface_authority. References: check_claim_authority_ratchet (the immediate structural precedent, " +
		"internal/invariants/claim_authority_ratchet.go), check_discipline_ratchet (the original F2 ratchet, " +
		"internal/invariants/discipline_ratchet.go), loader.WriteLock/ReadPublicSurfaceAuthorityPin (the pin " +
		"mechanism), R-opt-in-trigger-owns-its-own-obligations (the general law this check's own trigger independence " +
		"instantiates).",
	Check: publicSurfaceAuthorityRatchet.check,
})
