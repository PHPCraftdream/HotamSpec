package invariants

import (
	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

var _ = All.MustRegister("check_discipline_ratchet", Invariant{
	Name:  "check_discipline_ratchet",
	Canon: methodology.Domain,
	Claim: "once a domain's manifest.json has been observed with discipline:\"full\", a later manifest that no longer " +
		"resolves discipline:\"full\" is a regression violation (the scenario-spec design: the discipline:\"full\" " +
		"flip is a one-way door) -- the ratchet pin lives in graph.lock (DisciplineFullObserved, written by loader.WriteLock).",
	Rule: "RULE: for the domain graph actually being checked (g.DomainDir), read graph.lock's DisciplineFullObserved pin " +
		"(loader.ReadDisciplinePin). IF the lock does not exist (no graph.lock on disk -- a domain that has never gone " +
		"through WriteGraph/WriteLock, same absent-lock bail as check_graph_lock_pins_graph_json) OR the pin is false " +
		"(the domain was never observed as discipline:\"full\", including locks written before the F2 additive field " +
		"existed), this check is a HONEST NO-OP. OTHERWISE (the pin is true -- the domain WAS discipline:\"full\" at " +
		"some point, recorded by WriteLock's ratchet), IF g.Discipline == loader.DisciplineFull (the live manifest still " +
		"resolves discipline:\"full\"), no violation (happy path -- domain stayed discipline:full). OTHERWISE (pin is true " +
		"but live discipline is no longer \"full\" -- the resolver removed or downgraded the manifest key), this check " +
		"fires ONE violation naming the domain and the regression. Domain-level (fires once per all-violations run), " +
		"matching check_graph_lock_pins_graph_json's shape.",
	Why: "The scenario-spec design (@fh/@fx finding F2, task W7.2): before this check, the one-way-door " +
		"property of discipline:\"full\" was purely a DOCUMENTED convention -- loader.ResolveDiscipline's own doc comment " +
		"explicitly stated 'This engine version does NOT yet mechanically enforce the one-way property for manifest.json " +
		"(manifest.json, unlike graph.json, has no graph.lock-style content pin today)'. A resolver could silently delete " +
		"or change the discipline key in manifest.json, and every discipline-gated check (check_settled_requires_scenario, " +
		"check_model_complete, and the F1 gate in check_scenario_executes_impl) became an honest no-op again -- zero " +
		"violations, silent regression of a public promise. This check closes that gap using the SAME lock-file mechanism " +
		"check_graph_lock_pins_graph_json already established for graph.json's own content pin: loader.WriteLock now " +
		"additionally records DisciplineFullObserved (a one-way ratchet -- once true, never false), and this check reads " +
		"that pin and compares it against the live manifest discipline. The mechanism is deliberately MINIMAL (no " +
		"persistent history, no audit trail of WHEN discipline was first observed -- just a single boolean pin, matching " +
		"the established one-hash-one-lock convention); a fuller mechanism would track the full manifest content the way " +
		"a future schema migration might, but the one-bit ratchet is the minimum that closes F2's silent-regression gap. " +
		"References: the scenario-spec design, loader.WriteLock/ReadDisciplinePin (the pin mechanism), " +
		"check_graph_lock_pins_graph_json (the established lock-check precedent).",
	Check: disciplineRatchet.check,
})
