<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# HISTORY.md — История решений методологии (Hotam-Spec)

Создано по маркерам предотвращения повторного обсуждения: требованиям REJECTED (что было опробовано и отвергнуто — маркер REPLACES) и жизненным циклам конфликтов DECIDED / REVISIT_WHEN (что решено, почему и при каком условии пересмотреть). Источник истины — `graph.json` активного домена; текст генерируется и не расходится с моделью.

Новый агент читает этот раздел, чтобы восстановить историю методологии и не возвращаться к решённым вопросам — роль историка ИИ закреплена в субстрате (R-history-from-rejected-markers).

---

## Требования REJECTED (что было опробовано и отклонено)

### `R-body-fits-strict-size` — The strict shape holds a body to five statements, nested ones counted, and to one level of branching.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-body-fits-statement-limit + R-body-fits-branch-depth: two limits that are reported separately.

### `R-generations-inherit-doc-test-code` — Every artifact the methodology generates MUST recursively inherit the doc-test-code form: EVERY EntityType MUST yield a Go struct, its lifecycle methods, and transition tests; EVERY SETTLED requirement MUST yield a named Go test case (a real assertion when formalizable, an honest skip carrying the rule text otherwise).

- **владелец:** `framework-author`
- **почему:** REJECTED -- REPLACES by R-requirement-generation-mechanized-by-registry + R-entity-type-realized-by-go-symbol-never-generated per atomicity discipline (R-requirement-claim-is-atomic): the original claim mixed a Requirement-generation concern (already independently ENFORCED via the self-hosting registry, see R-requirement-generation-mechanized-by-registry) with an EntityType-generation concern that pointed in the WRONG direction relative to this framework's own "Go code is the source of truth" law (docs/AUTHORED-SPEC-CONTRACT.md §9 already rejected gen-code; generating Go structs/lifecycle-methods/transition-tests FROM an EntityType is backwards, see R-entity-type-realized-by-go-symbol-never-generated's reversed claim).

### `R-mirror-mark-shape` — A reading names the person or model that read, one of the known verdicts and why it follows.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-reading-by-person-or-model + R-reading-names-its-reader + R-reading-gives-known-verdict + R-reading-gives-its-reason + R-mirror-mark-records-what-was-read: separate rules reported one by one.

### `R-revision-is-well-formed` — An entry of a requirement's history is dated, says what changed and is not older than the entries before it.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-revision-is-dated + R-revision-says-what-changed + R-revision-is-not-backdated: three rules that the check reports one by one.

### `R-content-free-framework` — spec/src/hotam_spec/ shall contain ZERO business content — no example requirements, no example axes, no seed graph.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-content-free-no-business-data + R-content-free-no-examples + R-content-free-no-seed-graph (D1, decided by domain-user 2026-06-30) — (was: Hotam-Spec is a blank kit. Business content lives under spec/content/; the worked example is a test fixture. REPLACES the earlier design where seed data lived in src/hotam_spec/graph.py.)

### `R-empty-content-is-legitimate` — A freshly-cloned framework with no spec/content/graph.py shall be structurally well-formed; what_now renders a calm 'no content yet' banner and gen_spec emits the same notice.

- **владелец:** `domain-user`
- **почему:** REJECTED — REPLACES split into R-empty-content-wellformed + R-empty-content-calm-banner + R-empty-content-gen-notice (D2, decided by domain-user 2026-06-30) — (was: An empty content slot is honest, not a defect. Adopters can see the framework working before they have anything to model.)

### `R-boot-from-substrate` — The operator shall begin every new turn by re-loading three facts from the substrate — current context %, the top what_now action, and the SETTLED-DRAFT-UNENFORCED ratio — and cite at least one of them in the first sentence of any substantive reply.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES split into R-boot-reload-three-facts + R-boot-cite-in-first-sentence (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-boot-reload-three-facts + R-boot-cite-in-first-sentence (wave 2, decided by framework-author 2026-06-30) — (was: Without this, the operator knows the spec but lives in session memory; CLAUDE.md is the only file the harness auto-loads, so the boot ritual MUST live there (not in CONSTITUTION.md, which is referenceable but not auto-loaded). This is the structural fix for 'knows the spec vs lives by it'.))

### `R-critical-core-scope` — The set of requirement domains warranting the deferred formal layers (Z3 conflict-detector, Quint temporal, mutation testing) shall be declared.

- **владелец:** `domain-user`
- **почему:** REJECTED — REPLACES split into R-critical-core-methodology + R-critical-core-per-domain (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-critical-core-methodology + R-critical-core-per-domain (wave 2, decided by framework-author 2026-06-30) — (was: M7 resolved (P6 — §Conscience): the critical core for the methodology's OWN domain is the six invariants in CRITICAL_CORE_INVARIANTS — check_resolver_not_a_member_owner, check_operator_resolver_not_self, check_decided_has_decided_by, check_typed_anchors, check_no_dangling_ids, check_open_has_question. These six guard every path by which a contradiction could be introduced without being seen. Business-domain 'critical core' (money / access / SLA) is a separate per-domain calibration; the framework's own methodology critical core is now declared and property-tested via test_conscience.py.))

### `R-active-loop-playbooks` — Each what_now priority band shall have a documented agent PLAYBOOK plus a tools/apply_proposal.py that mechanically applies a resolver-approved JSON proposal to spec/content/.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES by R-active-loop-protocol + R-active-loop-apply-tool + R-active-loop-playbook-doc per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed three concerns: data-model, tool, documentation.

### `R-glossary-sync-test` — A controlled vocabulary of methodology terms shall be generated under docs/gen/GLOSSARY.md, with a sync test that fails on undefined or unused terms.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: Terminology drift is its own kind of invisibility — 'axis' / 'dimension', 'resolver' / 'owner', 'conflict' / 'tension' will fragment without it. Now ENFORCED: test_glossary_sync.py fires on any dead vocab or invented §-token, and test_docs_gen.py::test_glossary_md_up_to_date keeps GLOSSARY.md byte-stable.))

### `R-history-from-rejected-markers` — docs/gen/HISTORY.md shall be generated from REJECTED markers in requirement WHY blocks and from DECIDED/REVISIT_WHEN lifecycle states on Conflicts.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES split into R-history-generated-from-rejected + R-history-generated-from-decided (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-history-generated-from-rejected + R-history-generated-from-decided (wave 2, decided by framework-author 2026-06-30) — (was: The historian artifact is now real: build_history() in tools/gen_spec.py materializes REJECTED requirements and DECIDED/REVISIT_WHEN conflicts into docs/gen/HISTORY.md. Anti-drift enforced by test_history_md_up_to_date; content coverage enforced by test_history_gen.py.))

### `R-lifecycle-abstraction` — A generic hotam_spec.lifecycle (State / Transition / Lifecycle) shall be introduced; Requirement.status and Conflict.lifecycle shall validate against framework-supplied Lifecycle constants.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-lifecycle-type-exists + R-lifecycle-validates-requirement + R-lifecycle-validates-conflict (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-lifecycle-type-exists + R-lifecycle-validates-requirement + R-lifecycle-validates-conflict (wave 2, decided by framework-author 2026-06-30) — (was: Built: hotam_spec/lifecycle.py ships REQUIREMENT_STATUS_LIFECYCLE and CONFLICT_LIFECYCLE; check_status_in_lifecycle validates stored values against them on every invariant run (P1).))

### `R-process-aspect-first` — hotam_spec.process shall be the FIRST opt-in behavioral aspect — Lifecycle + Steps + roles_required + drives_entities — added after the keystone Lifecycle abstraction lands.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-process-types-exist + R-process-opt-in + R-process-lifecycle-wellformed-aspect + R-process-roles-declared-aspect + R-process-goal-owner-is-operator-aspect + R-process-typed-anchors-extended (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-process-types-exist + R-process-opt-in + R-process-lifecycle-wellformed-aspect + R-process-roles-declared-aspect + R-process-goal-owner-is-operator-aspect + R-process-typed-anchors-extended (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P9): hotam_spec/process.py ships Process + Step + Goal + TargetState + PROCESS_LIFECYCLE + GOAL_LIFECYCLE. The §Process aspect is opt-in (TensionGraph.processes defaults to empty). PR-closed-loop instantiates ONE worked example at the meta-domain level. Three new invariants enforce the behavioral surface: check_process_lifecycle_wellformed, check_process_roles_declared, and check_goal_owner_is_operator. check_typed_anchors extended for PR- and GOAL- prefixes. M12 resolved: Lifecycle is core; Process is the first opt-in aspect that proves the keystone supports new aspects without parallel machinery.))

### `R-operator-acting-facet` — An Operator shall be a Stakeholder's ACTING facet: it owns a bounded DomainScope, carries a ContextBudget and capabilities, and may have a parent Operator.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-operator-is-frozen-dataclass + R-operator-references-stakeholder + R-operator-has-context-budget + R-operator-may-have-parent per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed four concerns: type identity, stakeholder reference, budget, hierarchy.

### `R-goal-as-target-state` — A Goal shall be a desired target-state predicate; the Gap = (Goal - current state) is the work that drives a Process.

- **владелец:** `domain-user`
- **почему:** REJECTED — REPLACES by R-goal-is-first-class-type + R-goal-target-kind-known + R-goal-owner-is-operator per atomicity discipline (R-requirement-claim-is-atomic). The original claim was mostly atomic but its enforced_by tuple covered three distinct rules.

### `R-dependency-graph-parallelism` — The system shall track the dependency network between requirements/operators/entities (building on Requirement.relations depends_on/supports/refines) so that independent sub-graphs may be delegated to PARALLEL sub-operators while dependency chains are processed SEQUENTIALLY.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-dependency-tracked + R-dependency-drives-parallel + R-dependency-drives-sequential (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-dependency-tracked + R-dependency-drives-parallel + R-dependency-drives-sequential (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P8): Requirement.relations (depends_on/supports/refines) is the live dependency network; the U‖/A‖/B‖ parallel commits demonstrate the principle operationally — independent sub-graphs ran in parallel, dependency chains ran sequentially. Parallel-vs-sequential is decided by the dependency topology (independent components vs chains), not guessed; this makes delegation sound. Implementation: hotam_spec.requirement.Relation + docs/playbooks/ + tools/what_now.py.))

### `R-operator-crystal-is-claude-md` — Each operator's crystallized substrate shall be its own CLAUDE.md — an anchored map of its bounded sub-domain that it reloads BY REFERENCE rather than re-carrying; the director-operator's CLAUDE.md holds the overall graph and references each sub-operator's CLAUDE.md.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES split into R-crystal-is-claude-md + R-crystal-reload-by-reference + R-crystal-tree-hierarchy (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-crystal-is-claude-md + R-crystal-reload-by-reference + R-crystal-tree-hierarchy (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P7): the crystal exists as substrate. The Director's Map in CLAUDE.md indexes the whole graph and provides the anchored map for the director-operator. docs/gen/CONSTITUTION.md is the generated reconstitution from the laws — a fresh agent reading it reconstitutes as operator without relying on a session checkpoint. The discipline is structural via: the Director's Map is the crystal (CLAUDE.md); CONSTITUTION.md is generated from the SETTLED laws; the boot-sequence in §6 names the exact steps to reconstitute. Per the anchoring super-rule it cites code handles (R-/C-/§/file) so understanding is regained fast; the delegation hierarchy is therefore a TREE of CLAUDE.md crystals (exactly how Claude Code nests CLAUDE.md per directory), one per operator, each bounded by its context budget. Implementation: docs/gen/CONSTITUTION.md + CLAUDE.md.))

### `R-statemachine-wellformedness` — Every modeled state machine shall be reachable, deterministic, and terminal (or explicitly cyclic); a transition guard may rest on an Assumption (the behavioral drift seam).

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-statemachine-reachable + R-statemachine-deterministic + R-statemachine-terminal-or-cyclic + R-statemachine-guard-on-assumption per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed four concerns: reachability, determinism, termination, guard-on-assumption.

### `R-enforcement-gradient` — A requirement shall carry an enforcement level PROSE \| STRUCTURAL \| ENFORCED, and ENFORCED requirements shall name their enforcing invariant/test.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES split into R-enforcement-levels-declared + R-enforced-names-enforcer (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-enforcement-levels-declared + R-enforced-names-enforcer (wave 2, decided by framework-author 2026-06-30) — (was: Makes 'how deeply crystallized' measurable; pushes knowledge down toward enforced reflexes. A PROSE requirement is a wish; an ENFORCED one is a guarantee — naming the enforcer is what makes the difference auditable. When DRAFT >= SETTLED/2, the REFLECTION band fires on `burn-down` (M35: SETTLED:DRAFT ratio + UNENFORCED count). Promote, don't accrue.))

### `R-partition-vs-border` — Operator sub-domains shall relate to the parent graph by a single declared discipline (strict partition or declared-border overlap).

- **владелец:** `framework-author`
- **почему:** REJECTED -- REPLACES R-scope-is-projection + R-scope-overlap-generated + R-overlap-single-presenter. The open question ('strict partition, or overlap on explicitly-declared delegation borders?') presupposed a binary; the actual answer is a third option -- a PROJECTION. Operator sub-domains are neither a strict partition (which would forbid any shared node) nor an ad-hoc declared-border overlap (which would need hand-maintained edge lists); they are a computed, always-current id-set VIEW over the one shared graph (hotam_spec.scope_projection.project_scope), and any overlap between two operators' views is itself computed and rendered visibly (scope_overlap + the generator's OVERLAP block) rather than declared by hand or forbidden outright. A contested node under such an overlap resolves to exactly one deterministic presenter (R-overlap-single-presenter), closing the ambiguity the OPEN question was protecting against without adopting either extreme it named. -- (was: M18. Delegation (R-context-bounded-delegation) needs to know whether shared objects are forbidden (partition) or first-class borders; the two give different drift behavior.)

### `R-measure-context-size` — The operator's working-context fullness shall be MEASURED from a runtime stamp, not estimated, so the three-cipher pulse cites a real number.

- **владелец:** `ai-agent`
- **почему:** REJECTED — premise requires installing/wiring a hook in the user's global ~/.claude configuration to emit context %, which R-work-within-launch-dir (SETTLED/ENFORCED) explicitly forbids ("never modifying anything outside it — including ... the global ~/.claude configuration"). This is the same resolver-cited reason (2026-07-05: "cah вообще нельзя трогать — он ведь обновится всё сотрет") that already REJECTED the sibling R-context-hook-piggybacks-cah-stamp. An honest successor already exists and is SETTLED/ENFORCED: R-unmeasured-cipher-names-host-boundary, which measures context only when the local stdin payload honestly carries ctx_pct and otherwise reports UNMEASURED — exactly the scope this DRAFT wanted, without crossing the host boundary. Resolver decision 2026-07-12, independently confirmed by two agents (crush and fm) reading the same graph evidence. — (was: tools/context.py reads spec/.runtime/context.json; the producing hook lives in the user's global ~/.claude settings (cah-stamp emits context %) — installing it is a RESOLVER decision outside the framework body, so this stays DRAFT until the hook is approved and wired.)

### `R-operator-backend-protocol` — The framework's tools shall talk to the acting agent through a single OperatorBackend protocol (get_context_state / request_resolver_approval / delegate), so the methodology does not hard-depend on which coding-agent or model drives it.

- **владелец:** `framework-author`
- **почему:** REJECTED -- REPLACES by R-backend-scope (SETTLED). M37 resolver verdict 2026-07-02 (verbatim): «не важно -- каждый умный агент под себя допишет» (English: 'it doesn't matter -- every smart agent will adapt it for itself'). The resolver explicitly declined to build a designed OperatorBackend protocol (get_context_state / request_resolver_approval / delegate): the core surface (spec/tools/*.py CLIs, JSON Proposed* shapes, pytest verification) already has no dependency on any one agent's runtime and stays backend-neutral BY CONSTRUCTION, not by an abstraction layer built ahead of a second real backend. Building the protocol now would be exactly the speculative-engineering-against-hypothetical-backends R-speculative-aspects-frozen already warns against. R-backend-scope (SETTLED, PROSE) already carries this verdict verbatim in its why and is the surviving atom; R-operator-backend-protocol is rejected rather than left DRAFT so the graph does not carry a dead aspiration as open debt. — (was: Today tools/ implicitly assume Claude Code (Agent tool, Bash, chat-resolver). BUILD-TRIGGER: a SECOND concrete backend becomes real (CI runner, a different coding agent, or a programmatic resolver). Until then, abstracting for hypothetical backends is the big-bang-up-front antipattern (weight ∝ cost of an unnoticed conflict). See OPEN R-backend-scope (which backends are real?).)

### `R-claude-md-budget-phi-cap` — CLAUDE.md (the director's crystal) shall not exceed 1_000_000 / φ ≈ 618033 tokens; on approach, the operator crystallizes/splits rather than letting the crystal swell.

- **владелец:** `framework-author`
- **почему:** REJECTED -- REPLACES by R-budget-measure + R-working-vs-substrate-budget (both SETTLED/ENFORCED) via CRYSTAL_CHARS. The phi-cap claim hardcoded a numeric ceiling (1_000_000 / phi ~= 618033 tokens) picked before the operator had any real measure of its own crystal size, and it named TOKENS while the operator's actual context arithmetic (check_operator_within_budget) counts CHARS against a host cap -- a unit mismatch that would have silently lied the moment anyone tried to wire a check against it. R-budget-measure already settles the honest unit (bytes/chars, not node counts, not a borrowed-constant token cap) and R-working-vs-substrate-budget already settles what the budget bounds (the WORKING store, leaving crystallized substrate free). check_operator_within_budget's CRYSTAL_CHARS measure (root CLAUDE.md char-length vs a declared host cap, currently 150000) is the real, live, already-ENFORCED mechanism; the phi-cap was a speculative alternate arithmetic that never had an enforcer and would have required reconciling two different budget units had it ever been built. R-claude-md-tree-of-crystals's trigger is retargeted from this dead cap onto the CRYSTAL_CHARS warn threshold in a separate proposal. — (was: The context-bounded-delegation law (R-context-bounded-delegation) applied to the operator's OWN body, not just the graph. BUILD-TRIGGER: CLAUDE.md crosses ~50% of the φ-cap (~309K tokens) — today it is ~7K (~1%), so a budget CHECK now would be machinery guarding a condition that cannot fire. The LIVE-STATE block already reports φ-headroom; the check + the REFLECTION P0 wiring land when headroom actually narrows.)

### `R-conflict-structurally-visible` — A conflict names its axis, the context where its sides collide and its resolver.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-conflict-names-its-axis + R-conflict-names-its-context + R-conflict-names-its-resolver: three rules that the checks report one by one.

### `R-bijection-r-to-enforcer-draft` — Each ENFORCED Requirement shall name exactly one enforcer in its `enforced_by` after atomization is complete.

- **владелец:** `framework-reviewer`
- **почему:** REJECTED — SUPERSEDED by R-bijection-r-to-enforcer SETTLED (wave 3 outcome). The SETTLED version generalizes this claim: every SETTLED/ENFORCED requirement must name an existing check_* in ALL_INVARIANTS or a real test_*, enforced by check_bijection_r_to_enforcer. The original id was duplicated with the SETTLED version; renamed to R-bijection-r-to-enforcer-draft for history preservation.

### `R-agent-has-own-crystal` — Each domain-agent shall carry its own `CLAUDE.md` file as its operator-prompt crystal.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES R-sub-agent-crystal-triad + R-claude-md-consolidates-when-single-agent. The unconditional claim 'each domain-agent shall carry its own CLAUDE.md file' is now false: the domains/hotam-spec-self/agents/ scaffold (director + framework-agent) was deleted in task #101 down to a bare scope.py identity marker, with zero actively-spawned sub-agents holding their own CLAUDE.md. R-agent-has-own-crystal was PROSE, promoted DRAFT->SETTLED on the now-deleted framework-agent scaffold; that evidence no longer exists. R-sub-agent-crystal-triad records the governing content-shape rule for WHEN a real sub-agent is spawned; R-claude-md-consolidates-when-single-agent records that until then, one file suffices. — (was: The agent's prompt is independent of the director's. BUILD-TRIGGER: same as R-agent-is-a-directory. Promoted DRAFT→SETTLED on first instantiation: spec/agents/framework-agent/CLAUDE.md generated and populated.)

### `R-agent-imports-framework` — An agent's code shall import the framework body (`hotam_spec.*`) as shared infrastructure; the framework body is owned by no single agent.

- **владелец:** `framework-author`
- **почему:** REJECTED -- REPLACES split into R-agent-code-imports-framework + R-framework-owned-by-no-agent (Wave 2 burn-down, decided by framework-author 2026-07-02) per atomicity discipline (R-requirement-claim-is-atomic). audit_atomicity.py flagged this claim COMPOUND (semicolon splits 2 segments): (1) an agent's code shall import hotam_spec.* as shared infrastructure, and (2) the framework body is owned by no single agent. These are two distinct concerns -- (1) is a mechanically checkable import-direction fact about agent source files, (2) is a non-code ownership/governance stance about the framework body. Splitting lets (1) reach a real enforcer (a static AST import-direction scan, mirroring R-core-imports-stdlib-or-hotam-spec-only's pattern) without diluting it with the unenforceable ownership half. — (was: Keeps the framework content-free (R-content-free-framework) while letting agents specialize. BUILD-TRIGGER: same as R-agent-is-a-directory.)

### `R-task-spawn-is-ephemeral` — A task-agent invocation (a sh/Agent-tool call) is a hand: it returns conclusions and does not persist between invocations.

- **владелец:** `ai-agent`
- **почему:** REJECTED -- REPLACES split into R-task-spawn-is-a-hand + R-task-spawn-no-cross-invocation-persistence (Wave 2 burn-down, decided by ai-agent 2026-07-02) per atomicity discipline (R-requirement-claim-is-atomic). audit_atomicity.py flagged this claim COMPOUND ('and' connects clause with verb, 'and does'): (1) a task-agent invocation IS a hand (a classification claim), and (2) it returns conclusions and does not persist between invocations (a behavioral claim). Splitting separates the naming/classification half from the persistence-behavior half so each can be honestly graded on its own enforceability -- the classification is discipline/naming, the non-persistence half is closer to (but not fully) checkable via the spawn-log's structure. — (was: The user's distinction today: hands vs agents. BUILD-TRIGGER: D3's spawn-log writer exists — the log is the structural recording of this ephemeral act.)

### `R-domain-delegation-persists` — A domain-delegation shall persist as a directory + a substrate node (`Delegation`).

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-delegation-is-a-file: resolver chose file-based delegations (delegations/DG-\<n>.md, versioned in git) over substrate-node persistence. The directory + tool mechanism replaces the envisioned Delegation node type. — (was: Distinct from task-spawn: domain-delegation is recorded in the graph and resolverable. BUILD-TRIGGER: the `Delegation` node type (R-domain-delegation-as-node) is built.)

### `R-tree-of-crystals-cognitive-trigger` — Tree-of-crystals delegation shall fire when a sub-domain's detail granularity exceeds the director's altitude, independently of the φ-cap size trigger.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES R-claude-md-tree-of-crystals: the cognitive-trigger framing rested on the already-REJECTED φ-cap notion; the only real delegated trigger that survives is the CRYSTAL_CHARS warn threshold on the resident crystal (contextbudget), which is already first-class. No separate cognitive-trigger node is needed. — (was: Second trigger besides R-claude-md-budget-phi-cap: cognitive load, not token load. BUILD-TRIGGER: a heuristic detector exists (planned: count of distinct concerns per sub-domain crossing a threshold).)

### `R-domain-delegation-as-node` — A domain-delegation shall be recorded as a `Delegation` substrate node with fields parent_op, child_op, scope, border, returns_contract, crystal_path.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-delegation-is-a-file: resolver chose file-based delegations (delegations/DG-\<n>.md, versioned in git) over a new Delegation graph-node type. Git history on committed files carries the audit trail; a dedicated dataclass is unnecessary overhead. — (was: Makes the delegation persistent and resolverable, unlike task-spawn ephemera. BUILD-TRIGGER: R-agent-is-a-directory through R-agent-imports-framework have landed (agents exist as directories) AND a first real delegation is performed.)

### `R-setup-claude-generates-settings` — The file `.claude/settings.json` shall be generated by `spec/tools/setup_claude.py` deterministically; hand-edits are forbidden by a meta-test.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES the point-installer requirements (R-tool-setup-context-hook et al.): the envisioned single setup_claude.py that would generate settings was never built; the surgical, per-concern installers (setup_context_hook.py --patch-global and friends) won on the ground — configuration is applied one concern at a time, opt-in and user-run, not by one settings-generating entry point. — (was: Single source of truth: Python file generates the JSON; meta-test enforces equality. BUILD-TRIGGER: the prerequisite atomization (R-requirement-claim-is-atomic and R-check-method-is-atomic) has landed — without it, setup_claude.py easily slides back into compoundness.)

### `R-context-hook-piggybacks-cah-stamp` — The project-local hook (context_producer.py, wired via PostToolUse + Stop in .claude/settings.local.json) shall read a context-cache.json written by the global statusline script and write spec/.runtime/context.json.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-work-within-launch-dir + the local-only context bridge. The claim required the project-local hook to READ a context-cache.json written by the global statusline script — i.e. it depended on patching/reading the sovereign host (~/.claude/cah-bin). Resolver verdict 2026-07-05 (verbatim): 'cah вообще нельзя трогать - он ведь обновится всё сотрет. И он в праве быть собой, без наших вмешательств'. The --patch-global mechanism and the global-cache read were removed from setup_context_hook.py / context_producer.py; the honest local design is: context_producer reads ctx_pct ONLY from the local stdin payload, writing nothing when absent. This claim is now structurally impossible under R-work-within-launch-dir and is preserved for history. — (was: Design refined by the 2026-07-02 --patch-global investigation: the global cah-stamp/cah-status pipeline had NO existing on-disk cache for ctx_pct (rate-limits.json holds only 5h/weekly/effort, never context %) -- so this cannot honestly 'read the global cah-stamp cache' as originally worded. Instead spec/tools/setup_context_hook.py --patch-global (a separate, user-run, opt-in tool -- never applied automatically) surgically patches the global cah-status.js to ALSO write a sibling ~/.claude/cah-bin/cache/context-cache.json = {ctx_pct, model, stamp}; context_producer.py now reads that path (CAH_CONTEXT_CACHE override) as a fallback when its stdin payload lacks ctx_pct. Stays DRAFT: the patch exists and is tested hermetically, but no user has yet run --patch-global --apply against the real global script, so the end-to-end chain is not yet proven live. BUILD-TRIGGER unchanged: R-setup-claude-generates-settings has landed.)

### `R-seed-in-src` — The framework shall ship with a seed graph baked into spec/src/hotam_spec/graph.py so the demo runs without setup.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-content-free-framework. The framework must ship blank; the seed graph leaked business content (R-87, A-single-customer, axes like latency-vs-completeness) into the framework package, breaking the framework / content split.

### `R-rdf-store` — The tension graph shall be persisted in an RDF triplestore with SHACL shapes and SPARQL traversal.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by storage = the Python code itself. RDF adds a heavy parallel substrate over what frozen dataclasses + plain-function traversal already do; SHACL duplicates the check_* invariants; SPARQL is unnecessary at the in-memory graph sizes we serve.

### `R-axes-as-module-constant` — The controlled vocabulary of axes shall live as a module-level REGISTRY in hotam_spec.axis.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by per-graph TensionGraph.axes. A module-level registry bakes a specific business vocabulary (latency-vs-completeness, privacy-vs-analytics, ...) into the content-free framework. Each domain owns its own vocabulary.

### `R-repo-map-generated` — CLAUDE.md shall contain a REPO-MAP block listing every spec/src/hotam_spec/*.py, spec/tools/*.py, docs/gen/*.md, and spec/content/*.py with a one-line role from its module docstring or front matter.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES: REPO-MAP offloaded to docs/gen/REPO-MAP.md — duplicated EMBEDDED-TOOLS and bloated crystal — (was: The operator needs a map of the substrate to navigate without grep. Hand-written file lists in CLAUDE.md drift from reality (the 'Files (layers)' section already has). Generating the map from the filesystem + module docstrings makes drift structurally impossible (new file without map entry = red test) and removes a hand-written section from CLAUDE.md. Realizes R-repo-map-generated as the next layer of substrate-generates-operator.)

### `R-domain-owns-claude-md` — Each `domains/<name>/CLAUDE.md` is the domain-scoped operator-prompt, generated by `gen_spec.py`.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. The unconditional claim 'each domains/\<name>/CLAUDE.md is the domain-scoped operator-prompt' no longer holds: domains/hotam-spec-self/CLAUDE.md was deleted in the P22.C consolidation (task #101) and gen_spec.py now generates exactly one CLAUDE.md at repo root containing the domain content inline. Per-domain CLAUDE.md files return only when a second domain makes a shared root file overloaded. — (was: The CLAUDE.md is the director-operator's crystallized substrate (R-operator-crystal-is-claude-md). For a domain director this means the three-cipher pulse, top action, and debt figures must be domain-local, not framework-global. Generation by gen_spec.py prevents hand-written drift (R-drift-structurally-impossible). ENFORCED in P17 by test_domain_claude_md_has_all_5_blocks.)

### `R-framework-claude-md-is-domain-free` — The root `CLAUDE.md` shall contain only framework-level content, referencing domains exclusively through the DOMAIN-MAP block.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. The claim 'root CLAUDE.md shall contain only framework-level content' contradicts the current single-file design: root CLAUDE.md now deliberately embeds the active domain's CONSTITUTION, EMBEDDED-THINKING, and EMBEDDED-TOOLS content directly (task #101), not merely a DOMAIN-MAP index. Domain-purity-of-root was the correct discipline under the old two-file (root + per-domain) model; under the consolidated single-file model it is superseded by the discipline that domain content lives in clearly sentinel-delimited generated blocks within the one file, per R-claude-md-consolidates-when-single-agent. — (was: Mixing domain atoms into the framework CLAUDE.md recreates the single-file coupling that domain isolation is designed to break. The DOMAIN-MAP block is a generated index (R-domain-map-generated), not inline content; every domain-specific atom stays inside domains/\<name>/. ENFORCED in P17 by test_framework_claude_md_no_domain_atoms.)

### `R-method-matches-docstring` — Each check_* function registered in the invariant registry shall carry a Claim/Rule/Why text that shares non-trivial lexical overlap with its Violation messages.

- **владелец:** `framework-author`
- **почему:** REJECTED — no check compares the wording, and none is planned: an invariant keeps its Claim, Rule, Why and Check in one registry entry, reviewed in one diff, so check_method_matches_docstring is a declared no-op.

### `R-root-claude-md-contains-domain-crystal` — Root CLAUDE.md shall embed the full content of the active domain's CLAUDE.md inside a DOMAIN-CRYSTAL sentinel block generated by gen_spec.py.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. This claim described embedding a SEPARATE domains/hotam-spec-self/CLAUDE.md inside root CLAUDE.md via a DOMAIN-CRYSTAL sentinel block. That separate file no longer exists (deleted in task #101's consolidation) — there is nothing left to embed, since the domain content is generated directly into the single root CLAUDE.md rather than composed from a nested crystal. The two-file DOMAIN-CRYSTAL composition pattern returns only when a second domain is created and root CLAUDE.md can no longer hold all domains inline. — (was: Closes the sensor-substrate gap: Claude Code auto-loads root CLAUDE.md on session start; embedding the domain's CLAUDE.md (the canonical entry point of the domain, and the base from which all sub-agents derive scoped versions) means the operator boots from substrate (R-operator-prompt-from-substrate) rather than from raw weights + session memory. The substrate writes the operator's prompt physically, not aspirationally.)

### `R-operator-prompt-loaded-at-session-start` — A SessionStart hook shall run `hotam gen-spec` before the operator's first turn of any session, ensuring root CLAUDE.md is current substrate-derived state.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-claude-md-current: the committed crystal stays byte-identical to a fresh render (check_domain_claude_md_current, and the CI gen-spec-idempotency job), so a fresh session loads a current crystal without a hook; a regen at every session start would also cost a diagnosis run before the first turn. Decided 2026-12-15 under delegation DG-6 (delegations/DG-6.md). The crystal can be stale only between an edit and its regen, and in that window an automatic gen-spec does harm: it rewrites generated files while a test run or check-gen holds the tree, builds an engine that may be half-edited, and changes generated files the operator did not ask to regenerate. After an edit the session regenerates by hand, as the LAND step prescribes (gen-spec after every change), once no test run or check-gen holds the tree. — (was: Not yet implemented: the Go CLI (cmd/hotam) is a pure command-line tool with no host-hook / SessionStart integration, so there is no mechanism that automatically runs gen-spec at session boot. Closes the boot edge of the sensor-substrate inversion (R-operator-prompt-from-substrate): without SessionStart regen, the host may auto-load a stale CLAUDE.md whose DOMAIN-CRYSTAL / LIVE-STATE blocks reflect an older graph state. The equivalent would invoke `hotam gen-spec` from a host-side hook, but no such hook is wired. (Historical Python mechanism: a SessionStart hook in .claude/settings.local.json ran gen_spec.py.) PROSE (not ENFORCED): no enforcer exists. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.)

### `R-post-compact-regen-from-substrate` — A PostCompact hook shall run `hotam gen-spec` after every auto-compact so the post-compact prompt reload reads fresh substrate-derived CLAUDE.md, not the stale pre-compact version.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-claude-md-current: the committed crystal stays byte-identical to a fresh render (check_domain_claude_md_current, and the CI gen-spec-idempotency job). The host re-reads CLAUDE.md from disk when it compacts, so a compacted session does not keep the pre-compact crystal. Decided 2026-12-15 under delegation DG-6 (delegations/DG-6.md). The crystal can be stale only between an edit and its regen, and in that window an automatic gen-spec does harm: it rewrites generated files while a test run or check-gen holds the tree, builds an engine that may be half-edited, and changes generated files the operator did not ask to regenerate. After an edit the session regenerates by hand, as the LAND step prescribes (gen-spec after every change), once no test run or check-gen holds the tree. — (was: Not yet implemented: the Go CLI (cmd/hotam) is a pure command-line tool with no host-hook / PostCompact integration, so there is no mechanism that automatically runs gen-spec after an auto-compact event. Auto-compact rewrites session context but does not re-read CLAUDE.md unless triggered. Without this hook, the operator post-compact runs on summary + stale CLAUDE.md. The equivalent would invoke `hotam gen-spec` from a host-side hook, but no such hook is wired. (Historical Python mechanism: a PostCompact hook in .claude/settings.local.json ran gen_spec.py.) PROSE (not ENFORCED): no enforcer exists. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.)

### `R-operator-crystal-embeds-thinking` — The operator's CLAUDE.md shall embed the full content of its scope-relevant thinking documentation inline, not as markdown links, so the operator holds the methodology itself rather than a table of contents.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-operator-crystal-embeds-thinking-distilled: full-text embedding contradicted R-crystal-reload-by-reference and breached the 150k host limit (CLAUDE.md reached ~200k chars); the crystal now carries a RULE+WHY distillate + Tier-3 pointer instead. — (was: A link the operator must separately fetch is a re-derivation tax on every turn; inlining the methodology content means it is present in the loaded substrate from the first token (R-operator-prompt-from-substrate). Task #98 (A1) built the EMBEDDED-THINKING block; ENFORCED by test_embedded_thinking_sentinels_present (sentinels exist) and test_embedded_thinking_contains_full_topic_content (content is the full topic text, not a link).)

### `R-operator-crystal-embeds-tools` — The operator's CLAUDE.md shall embed the full content of its scope-relevant tool documentation inline, not as markdown links.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-operator-crystal-embeds-tools-distilled: full-text embedding contradicted R-crystal-reload-by-reference and breached the 150k host limit (CLAUDE.md reached ~200k chars); the crystal now carries a RULE+WHY distillate + Tier-3 pointer instead. — (was: Same rationale as R-operator-crystal-embeds-thinking applied to tool docs: an operator deciding whether to invoke apply_proposal.py should not have to fetch a separate file to learn its contract. ENFORCED by test_embedded_tools_sentinels_present (sentinels exist) and test_embedded_tools_contains_full_tool_content (content is the full tool doc text, not a link); test_embedded_blocks_regen_byte_identical guards against drift between the embedded copy and the regenerated source.)

### `R-unmeasured-cipher-names-user-action` — While the context cipher is UNMEASURED, the generated LIVE-STATE shall name the exact user-run command that activates measurement.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES by R-unmeasured-cipher-names-host-boundary. The claim required the UNMEASURED cipher to name the EXACT user-run command that activates measurement — but the only such command was setup_context_hook.py --patch-global --apply, which patched the sovereign host and is now forbidden (R-work-within-launch-dir, resolver verdict 2026-07-05). There is no in-bounds command that activates measurement, so naming one would be dishonest. The replacement claims the honest form: while UNMEASURED, the cipher explains WHY there is no number (host cooperation the framework will not touch), naming no command-to-call. — (was: R-ai-presents-not-decides means the operator cannot self-install a hook that touches the user's GLOBAL ~/.claude config -- that is a resolver decision (spec/tools/setup_context_hook.py --patch-global --apply). Leaving the UNMEASURED cipher as a bare status word made the gap invisible: the operator knew context was unmeasured but never told the user what to run to fix it, so the gap persisted turn after turn with no forcing function. tools/context.py's render_line() now embeds the exact command in the UNMEASURED line itself, and gen_spec's LIVE-STATE + emit_cipher's pulse both surface it verbatim (R-boot-cite-in-first-sentence then forces the operator to cite it every turn until the user runs the command and the cipher measures for real).)

### `R-unresolvable-conflict-carries-variants` — A Conflict unresolvable by amending its member requirements shall carry at least two elaborated behavior variants; the operator presents the variants, the resolver chooses.

- **владелец:** `framework-reviewer`
- **почему:** REJECTED -- REPLACES split+answered by R-conflict-held-state + R-held-carries-variants + R-variant-choice-is-decision + R-unresolvable-classified-by-human (Wave 3, decided by framework-reviewer 2026-07-02). Both OPEN design questions are now answered: (1) attachment shape -- Variant is a payload field on Conflict.variants (frozen dataclass, anti-RDF, NOT a new graph node), landed via R-held-carries-variants; (2) when a conflict is classified unresolvable-by-members -- this is a human judgment recorded via the HELD lifecycle's decided_by signoff lock (check_held_has_decided_by family), never an AI inference, landed via R-unresolvable-classified-by-human. The original claim's three concerns (variants attach to Conflict; operator presents; resolver chooses) are now separately atomized: R-held-carries-variants (the payload shape), R-conflict-held-state (the lifecycle state that carries it), and R-variant-choice-is-decision (the resolver's choice moving HELD to DECIDED). REJECTED rather than promoted to SETTLED because the original claim's own OPEN(question) is a compound design-question node whose answer is now four separate, atomic, honestly-graded requirements -- keeping the original as a live SETTLED atom would duplicate their claims (R-requirement-claim-is-atomic). — (was: Resolver-approved draft, his idea verbatim 2026-07-02: «ось превращается в сущность, если невозможно разрешить противоречие через изменения в конфликтующих сторонах. Возможно нужно порождать варианты поведения -- т.е не один вариант, а два у каждой сущности. Т.к главное чтобы модель смогла это увидеть, а решать уже с пользователем» (English: 'the axis turns into an entity if the contradiction cannot be resolved through changes in the conflicting parties. Perhaps it is necessary to generate behavior variants -- i.e. not one variant, but two for each entity. Because the main thing is that the model be able to SEE this, and the deciding is then done with the user'). Design not yet done -- recorded as the candidate-missing-capability per R-uncrystallizable-is-missing-type: no code, no new type until the design questions in the OPEN status are answered (attachment shape on Conflict; the unresolvable-by-members classification test).)

### `R-boot-cite-measured` — A Stop hook shall lexically check whether the first sentence of the operator's last reply in the transcript contains a typed anchor (R-/C-/A-/OP-/GOAL-/section-sign), logging the result to spec/.runtime/boot-cite-log.jsonl, checked as a form-level (not substance-level) signal.

- **владелец:** `ai-agent`
- **почему:** REJECTED — REPLACES by R-agent-conduct-is-rules-not-tests: измеритель мерил форму (лексический чек первого предложения), не суть заземления; 10-13% "соблюдения" писались в журнал, который ничто не читало — form-metric theatre. Правило R-boot-cite-in-first-sentence остаётся честным PROSE. — (was: R-boot-cite-in-first-sentence (PROSE) has never had any mechanical trace of compliance. tools/boot_cite_status.py's writer half reads the Stop hook's transcript_path payload, extracts the last assistant text block's first sentence, and lexically tests it for an anchor token; the reader half (compute_boot_cite_status) answers what fraction of the last N logged replies complied. HONESTY BOUNDARY, explicit in the tool docstring: this measures the citation RITUAL (a token-shaped string appears), never the citation's TRUTH (that the anchor is relevant or that graph reality was actually confronted) -- R-boot-cite-in-first-sentence itself stays PROSE/STRUCTURAL; this atom only claims the measurable slice exists and is tested.)

### `R-sensorium-committed` — The universal sensorium hooks (SessionStart/PostCompact gen_spec, UserPromptSubmit emit_cipher+claude_md_diff_watch+attention_hook, PreToolUse graph-guard, Stop context_producer) shall live in a committed project settings.json generated by a setup tool with commands portable via $CLAUDE_PROJECT_DIR, never only in the personal git-ignored settings.local.json.

- **владелец:** `framework-author`
- **почему:** REJECTED — the Python hooks this described (SessionStart/PostCompact gen_spec, UserPromptSubmit emit_cipher+claude_md_diff_watch+attention_hook, Stop context_producer) ran spec/tools/*.py, which no longer exist; commit f61a574 removed them from the committed .claude/settings.json (now an empty object), and setup-hooks plus all four adapter tools are Planned-only in methodology.Tools. No successor requirement: the framework no longer ships a committed hook sensorium, and the generated crystal (LIVE-STATE pulse, R-three-cipher-pulse-structurally-injected) is the in-bounds way to start a fresh clone oriented. — (was: hooks that live only in the personal git-ignored settings.local.json leave a fresh clone with no pulse and no graph-guard; the generator was tools/setup_hooks.py.)

### `R-attention-claude-adapter` — The committed sensorium generator shall wire the Claude attention adapter onto UserPromptSubmit, and that adapter shall delegate to the attention core rather than re-implement sensing.

- **владелец:** `framework-author`
- **почему:** REJECTED — the Claude UserPromptSubmit adapter (tools/attention_hook.py, wired by tools/setup_hooks.py) no longer exists: commit f61a574 removed the Python hooks from the committed .claude/settings.json, and R-sensorium-committed (the generator it refined) is REJECTED for the same reason. The agent-agnostic core requirements (R-attention-agent-agnostic-core, R-attention-registry) stay; a future platform adapter would be a new requirement. — (was: resolver verdict 2026-07-03 'at the seam make an API for Claude': a thin UserPromptSubmit hook calling the attention core's collect() and printing the rendered list to stdout.)

### `R-per-node-json-store` — Each graph node (Requirement/Conflict/Assumption/...) shall be persisted in its own separate JSON file, with a schema validating each file on load, instead of living in the single graph.py.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by storage = the Python code itself. (a) Technically this is NOT R-rdf-store: no RDF triples, no SHACL shapes, no SPARQL — just one plain JSON file per node plus a load-time schema check. (b) It is rejected anyway because it violates the same underlying principle the RDF proposal violated: storage = the Python code itself. Per-node JSON would introduce a parallel source of truth (files that can drift from graph.py's build_graph()) and a schema layer duplicating the frozen-dataclass constructors — the exact anti-pattern criticized in SHACL (validation that re-states the check_* invariants / the constructors). The generated docs/gen/graph.json snapshot already gives any reader a machine-readable export, read-only, with the Python code remaining the single writer. (c) REVISIT WHEN either of two triggers appears: a SECOND legitimate writer of the graph emerges (something other than apply_proposal.py editing graph.py), OR a real non-Python consumer appears for which the generated export is insufficient and needs the store itself to be language-neutral. — (was: External product review proposed per-node JSON files as the primary store.)

### `R-wheel-build-atomic-verified` — A release artifact shall be produced by a single atomic build command that fuses population + build + a self-check refusing to emit an artifact whose shipped tool-member names do not match the source-of-truth tool set on disk.

- **владелец:** `framework-author`
- **почему:** REJECTED — the requirement was written for the Python wheel: one build command with a self-check of the tool names inside the artifact. The engine is now built by `go build`, which fails on a missing command by itself, so nothing is left to require.

### `R-binary-enforcement-gradient` — The three-level enforcement gradient (PROSE/STRUCTURAL/ENFORCED) shall be collapsed into a binary ENFORCED/NOT_ENFORCED distinction plus a separate inherently_prose flag, because the middle STRUCTURAL tier is redundant.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by enforceability (ENFORCEABLE | INHERENTLY_PROSE) + Requirement.is_closeable_debt(). The ratchet pressure the binarization was meant to deliver is ALREADY binary and lives on a different axis than the descriptive enforcement gradient. is_closeable_debt() returns `enforcement != ENFORCED and enforceability == ENFORCEABLE` — it ignores the PROSE-vs-STRUCTURAL distinction entirely and keys the only normative pressure (real, closeable debt) off enforceability, not off which of the three descriptive tiers a claim sits in. Concretely: most STRUCTURAL nodes already carry enforceability=INHERENTLY_PROSE and are therefore NOT counted as debt; after Этап T (#122) real closeable debt is down to 2 nodes. Binarizing PROSE/STRUCTURAL/ENFORCED would be a ~50-site code refactor (proposal.py, apply_proposal.py, gen_spec.py, PROPOSAL-REFERENCE.md, ~270 existing graph nodes) for exactly zero change to the debt metric. The three-level enforcement value is retained as a DESCRIPTIVE, non-normative scale (how deeply a claim is crystallized: recorded / addressable / auto-checked) — useful for reading and reporting — while all normative convergence pressure stays on the already-binary enforceability + is_closeable_debt() pair. REVISIT WHEN a second, independent normative consumer of the STRUCTURAL tier appears (something that must treat STRUCTURAL differently from PROSE for a gate/metric, not merely for display). — (was: external-review backlog item D3 — binarize the enforcement gradient.) — (was: External-review backlog item D3. Proposed to binarize the enforcement scale.)

### `R-engine-docs-fingerprint-current` — A domain's committed docs/gen/ENGINE-VERSION.md, if present, SHALL carry a stamped engine content fingerprint matching the current engine's own fingerprint (gate.EngineDocsFingerprint), so that a domain whose generated docs were produced by a different engine build is mechanically surfaced as stale.

- **владелец:** `framework-author`
- **почему:** REJECTED — REPLACES by R-drift-structurally-impossible: check_gen_docs_current compares every committed document with what the running engine renders, so documents of another engine build show up as the documents that really differ. Decided 2026-12-25 under delegation DG-7 (delegations/DG-7.md). The stamp never worked where it was meant to: a consumer has no engine source, so no stamp was written there, while here every engine edit made the file stale without changing a document. — (was: Consumer-generated documentation can silently lag behind engine evolution: the engine changes in its own commits, the consumer's generated docs sit in a separate repository, and no mechanism told the consumer's resolver 'the engine that produced these docs is not the engine you have now.' This exact class of problem caused the W0.1 regression (task #369's engine upgrade retroactively broke domains in another repository with zero warning). Task #400 closes that gap: gate.EngineDocsFingerprint computes a deterministic sha256 content-hash over internal/generator, internal/ontology, internal/loader (the packages whose changes affect generated-doc shape/content) -- deliberately NOT a raw git commit SHA (too noisy, invalidates on every unrelated commit) NOR a manually-bumped version number (defaults to 'dev' for local builds). generator.BuildEngineVersionMD stamps the short 16-char fingerprint into every domain's docs/gen/ENGINE-VERSION.md on genSpec; check_engine_docs_fingerprint_current fires one violation when the stamped fingerprint disagrees with the current engine's own. ENFORCED by check_engine_docs_fingerprint_current (internal/invariants/engine_version_current.go): unconditional for every domain, honest no-op when the file is absent (same class as check_spec_md_current) or when the current engine's fingerprint cannot be computed (a consumer repo whose engine is a compiled binary without source). No opt-in trigger needed: this is NOT a new obligation riding an already-spent trigger, it is the same class of unconditional staleness check check_spec_md_current/check_domain_claude_md_current already are.)

## Решённые конфликты DECIDED

### `C-186c4347` — ось `agent-autonomy-vs-human-control`

- **контекст:** the agent develops requirements, integrates new ones, finds contradictions, proposes resolutions, formalizes back into code, runs tests
- **участники:** `R-agent-never-lost`, `R-ai-presents-not-decides`
- **resolver:** `framework-author`
- **обоснование:** structured proposal protocol — the AI emits ProposedRequirement / ProposedConflict / ProposedResolution as JSON; the human resolver approves; tools/apply_proposal.py mechanically writes the change into spec/content/; see derived R-active-loop-playbooks
- **решение принял:** `framework-author`
- **общее допущение:** `A-stakeholders-care`
- **созданные производные:** `R-active-loop-playbooks`
- **пересмотреть при:** REVISIT if domain-users report the playbook overhead negates the harness's directness (the loop becomes slower than free manual editing) — then re-calibrate band-by-band.

### `C-d20cf537` — ось `reviewability-vs-code-authority`

- **контекст:** Before RAC-B (task #346), a resolver on hotam-spec-self reviewed a Requirement/Rejection change by reading the ProposedRequirement/ProposedRejection JSON artifact itself before signing off -- the artifact under review and the artifact that gets written to graph.json were the SAME file. RAC-B3 (task #350) now refuses that path for Requirement/Rejection on this self-hosting domain: the authored change lives as a Go `ontology.Requirement` literal in internal/selfspec/requirements_\<topic>.go, and the resolver's PRESENT-step artifact is `hotam sync-self`'s dry-run render (a rendered SyncReport diff) rather than the literal Go source or the eventual graph.json bytes. Trust shifts from 'I approve the exact artifact I am looking at' to 'I approve a RENDER that I trust BY CONSTRUCTION, because internal/selfspec's byte-identity/append-only guarantees are proven by tests (embed_test.go, merge_test.go, sync_test.go), not because I re-derived them myself this time.' For a programmer-resolver this is a small, well-understood step -- reading a Go diff via `hotam sync-self --dry-run`'s field-level FieldDiff render is ordinary code review, and the byte-identity proof is independently mechanically checked (check_self_requirements_match_registry). The open question is architectural, not urgent: if this same pattern (author-in-code, resolver-signs-a-rendered-projection-not-the-source) is ever extended from this framework-internal self-hosting domain to a CONSUMER domain whose resolver is NOT a programmer (e.g. gpsm-pm, who reads REQUIREMENTS.md/TENSIONS.md prose, not Go source) -- would that resolver be able to meaningfully evaluate a Go-literal diff or a sync-render at all, or does the pattern silently assume programmer-literacy that does not generalize? This tension is recorded here, unresolved, BEFORE any consumer domain proposes adopting the sync-self pattern, so the question is not lost or discovered only after the fact.
- **участники:** `R-ai-presents-not-decides`, `R-requirement-update-signoff-typed`
- **resolver:** `framework-reviewer`
- **обоснование:** the resolver signs a render, not the source, on any domain, provided the render is in the resolver's language: the FieldDiff render for a programmer resolver; a business-language render of phrase plus input-to-result examples, with acceptance bound to the reviewed pair, for an analyst resolver - built in T-18 and T-21
- **решение принял:** `framework-reviewer` (2026-12-15, DEL)
- **дословно:** реши все вопросы сам в лучшем виде. Выбери мудрые решения. И приступай к реализации
- **общее допущение:** `A-stakeholders-care`
- **пересмотреть при:** REVISIT if the business-language render fails to show a requirement change faithfully in the analyst pilot (T-9)

### `C-c3911f28` — ось `framework-purity-vs-helpfulness`

- **контекст:** the methodology's own design needs to be modeled to demonstrate the framework end-to-end
- **участники:** `R-content-free-framework`, `R-empty-content-is-legitimate`
- **resolver:** `framework-reviewer`
- **обоснование:** the meta-domain lives in spec/content/graph.py exactly as any user's domain would; the framework code stays empty of business data; the worked-example fixture stays under spec/tests/fixtures/. The framework's own design is content for the methodology's reference domain.
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-content-free-honest`
- **пересмотреть при:** REVISIT if a fresh framework clone needs the meta-domain to self-bootstrap (cf. M8 content-layout evolution).

### `C-8600b1b8` — ось `core-vs-aspect`

- **контекст:** extending the framework to surface behavioral contradictions (dead states, two processes one entity)
- **участники:** `R-content-free-framework`, `R-agent-never-lost`
- **resolver:** `domain-user`
- **обоснование:** The framework ships content-free and the agent still never gets lost: the initiator supplies the agent its domain content at boot, and the agent crystallizes that content into the domain code-spec. Агент должен получать от инициатора контент о своей области и должен его кристаллизовать в код-спеке. Decided by domain-user, 2026-07-02.
- **решение принял:** `domain-user`
- **общее допущение:** `A-text-grounded-in-models`
- **пересмотреть при:** REVISIT when a fifth opt-in aspect is proposed OR the first inter-aspect conflict is observed — at that point the core-vs-aspect boundary must be formally re-decided. Boundary re-affirmed at three aspects (2026-07-03): no inter-aspect conflict observed; alarm re-armed. shared_assumption re-pointed from the now-DEAD A-prose-suffices onto its live replacement A-text-grounded-in-models (V2).

### `C-06e2d84e` — ось `apparatus-weight-vs-coverage`

- **контекст:** crystallizing the full accumulated design into the methodology vs keeping the framework minimal
- **участники:** `R-crystallize-knowledge-to-code`, `R-content-free-framework`
- **resolver:** `framework-reviewer`
- **обоснование:** crystallize the design as DRAFT/OPEN requirements — recorded but UNBUILT; the status itself marks them proposed-not-built, so coverage rises without adding apparatus weight to src/hotam_spec. The substrate grows; the framework code stays minimal.
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-content-free-honest`
- **пересмотреть при:** REVISIT if the DRAFT backlog grows faster than it is built — then prune or promote.

### `C-d210d6d0` — ось `horizontal-vs-vertical-relief`

- **контекст:** an operator approaching its context budget must choose how to relieve pressure
- **участники:** `R-context-bounded-delegation`, `R-crystallize-knowledge-to-code`
- **resolver:** `domain-user`
- **обоснование:** crystallize-before-split — the operator crystallizes first and re-measures (see R-crystallize-before-split); delegation/splitting is the vertical lever of last resort, used only when knowledge is irreducible and the operator is still over budget.
- **решение принял:** `domain-user`
- **общее допущение:** `A-finite-context-operators`
- **созданные производные:** `R-crystallize-before-split`

### `C-d4f3eadf` — ось `sequential-vs-parallel`

- **контекст:** splitting an over-budget operator domain for parallel sub-operators when some sub-parts are coupled by dependencies
- **участники:** `R-context-bounded-delegation`, `R-dependency-graph-parallelism`
- **resolver:** `framework-reviewer`
- **обоснование:** the dependency graph decides — parallelize independent components, sequence coupled chains; cut the domain along lines of independence, never arbitrarily.
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-finite-context-operators`

### `C-be22cdd1` — ось `core-vs-aspect`

- **контекст:** R-speculative-aspects-frozen freezes the Entity aspect (no inward development until a real business domain demonstrates concrete need), while R-entity-derived-requirement's own enforcement expects EntityType declarations to keep projecting into the domain's CLAUDE.md CONSTITUTION block -- new domain content under the Entity aspect is exactly the kind of inward development the freeze forbids, yet the aspect's enforceability claim presumes it stays live enough to receive new EntityType projections as domains populate it.
- **участники:** `R-speculative-aspects-frozen`, `R-entity-derived-requirement`
- **resolver:** `framework-reviewer`
- **обоснование:** chosen variant V-unfreeze-entity-projection per explicit campaign delegation 2026-07-02 ("все вопросы решай в сторону совершенства")
- **решение принял:** `domain-user` (2026-07-02, DEL-1)
- **выбранный вариант:** `V-unfreeze-entity-projection`

### `C-7f86e41d` — ось `offload-vs-carry`

- **контекст:** every newly SETTLED atom adds resident weight to the operator crystal: R-operator-prompt-from-substrate + R-constitution-is-index project ALL SETTLED requirements into root CLAUDE.md (~64k chars at 198 atoms), while R-budget-measure caps that same crystal at 130000 warn / 150000 hard (CRYSTAL_CHARS) -- crystallization pressure and the residency cap collide monotonically as the graph grows, with no eviction mechanic beyond tiered distillation
- **участники:** `R-operator-prompt-from-substrate`, `R-budget-measure`
- **resolver:** `framework-reviewer`
- **обоснование:** DECIDED by tree-of-links law: the root instruction holds only links; when a level is full, links descend to second-level docs and deeper -- growth is unbounded because eviction is structural. Resolver verdict 2026-07-03 (V4), verbatim: «у нас есть файлы, на которые только ссылкается коренвая инстуркуция. Если корневая инсррукуция полна ссылками до предела, то нужно писать ссылки в доках второго уровня и тд». The crystallization-pressure vs residency-cap collision (R-operator-prompt-from-substrate vs R-budget-measure) is resolved not by evicting knowledge but by making the resident crystal a tree of links: the root CLAUDE.md carries references, and when it saturates, references cascade into second-level docs (and deeper), so total addressable substrate grows without bound while the RESIDENT char-count stays under the cap. Decided by domain-user, 2026-07-03.
- **решение принял:** `domain-user`
- **общее допущение:** `A-finite-context-operators`

## Отложенные решения (REVISIT_WHEN)

_Нет._
