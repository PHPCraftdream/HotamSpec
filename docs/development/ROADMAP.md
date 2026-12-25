# ROADMAP — phased rollout

Hotam-Spec ships the CORE now and DEFERS the heavy formal layers. The governing rule
(from [`../../CLAUDE.md`](../../CLAUDE.md)) is the calibration principle: **the
weight of the apparatus is proportional to the cost of an unnoticed conflict.**
Heavy formal machinery is justified only for the critical core (money, access,
SLA, workflow); everywhere else the graph + structural invariants + an AI/heuristic
detector is the right weight.

## Phase 0 — CORE (built, green)

The minimal core from which the "agent is never lost" property is demonstrable:

- **Layer 1 — form.** Go ontology types (`internal/ontology/`): `Requirement`,
  `Conflict`, `Assumption`, `Axis`, `Stakeholder`, `Entity`, `Operator`,
  `Lifecycle`, `Process`, `Goal`, `Signoff`.
- **Layer 2 — structural graph invariants.** `internal/invariants.check_*`
  returning `[]Violation`: referential integrity, conflict has axis/context/
  resolver, ≥2 members, axis ∈ registry, id == `hash(axis, context)`, resolver ≠
  member owner, OPEN states its question, DECIDED justifies itself. Each invariant
  has a deliberately-broken fixture proving it fires (anti-phantom).
- **Layer 3 — visibility of the open.** `OPEN(question)` requirements +
  unresolved conflicts → generated `docs/gen/OPEN.md` and the CLAUDE.md LIVE-STATE
  block.
- **Layer 9 — human layer + anti-drift.** `hotam gen-spec` → `REQUIREMENTS.md`,
  `TENSIONS.md` (tension map: nodes, clusters by axis, Mermaid), `OPEN.md`;
  the meta-test makes regeneration == committed, byte-for-byte.
- **The harness.** `hotam what-now` — the Diagnosis step of the closed loop,
  emitting a typed, prioritized next-action list from any graph state.
- **The operating contract.** `CLAUDE.md` — the loop, the three-layer rules, the
  AI roles + hard boundary, the OPEN methodology decisions.
- **The gate.** `hotam land` — single CLI entry point over `apply-proposal` →
  `gen-spec` → `all-violations`; `hotam gate <anchor>` for targeted T1 test
  selection.

## Phase 1 — DEFERRED formal layers (critical core only)

Switched on per critical-core domain, not globally. The original Python-era plan
named specific libraries (Z3, Hypothesis, cosmic-ray); the Go-port equivalents
are not yet selected. The conceptual layers remain:

- **Layer 4 — property-detector of latent conflicts.** Generate
  requirement tuples and hunt for *missing connector nodes*: pairs that should be
  mediated by a Conflict but aren't. Promotes the current heuristic stub
  (`hotam inspect`, the shared-assumption and lexical-overlap signals) into
  generated, adversarial search over the claim predicates. Output remains "for AI
  review" — never an auto-materialized conflict (the hard boundary).
- **Layer 5 — formal conflict detector (SMT).** The inversion of the predecessor project's "prove
  the economics hold for all values." An SMT solver is a *conflict detector*: for a
  pair of machine-readable claims (e.g. `latency_ms < 200` vs
  `latency_ms >= aml_check_ms` with `aml_check_ms >= 800`), produce a **model
  where both are jointly violated** — a concrete witness scenario the resolver
  cannot dismiss. Applied only to the critical-core claims that carry machine
  predicates (`Requirement.claim` / `Assumption.machine_check`).
- **Layer 6 — behavioral/temporal conflicts.** For *process*
  requirements (workflows, state machines): two requirements that are
  individually satisfiable but jointly produce a deadlock or an unreachable
  required state. Symbolic, no enumeration.
- **Layer 7 — stateful PBT of graph evolution.** Model the
  graph as a state machine and assert the evolution invariants across histories,
  the key one being: **flipping an assumption to DEAD revives every dependent
  Requirement and Conflict** (one trigger, one cluster). The independent oracle is
  a hand-rolled dependency map vs `graph.dependents`-style traversal.
- **Layer 8 — mutation testing of the detectors.** Guards against
  *phantom detectors* — detectors that stay green on broken data. Generic mutation
  operators are not enough; Hotam-Spec needs **semantic mutation operators** that
  perturb the meaning of a requirement/assumption and assert the detector
  notices:
  - **weaken assumption** — flip a `machine_check` bound to a strictly weaker one
    (`>= 800` → `>= 0`); a conflict that depended on it should stop being detected.
  - **tighten bound** — strengthen a claim's numeric bound (`< 200` → `< 50`); a
    latent collision should newly appear.
  - **swap actor** — replace a `Requirement.owner` / `Conflict.resolver` with
    another stakeholder; `check_resolver_not_a_member_owner` should fire or clear.
  - **invert cardinality** — change a "single X" assumption to "many X"
    (`A-single-customer`), which is exactly the drift that should revive a cluster.
  A surviving mutant = a detector that is not actually testing what it claims.

## Phase 2 — Trust-anchoring ritual (described, not built)

The whole `State → Diagnosis → Next-action → Action → State` loop is an
**internal contour**: it is self-consistent but, by itself, floats free of the
living organization. The answer is an **external anchor**:

- **The ritual.** Periodically (per release / per quarter), the human stakeholder
  accountable for a **domain** (`Stakeholder.domain`) reviews the tension map for
  their domain and applies a **cryptographic signature** over the generated
  `TENSIONS.md` slice for that domain (e.g. a detached signature over the
  canonical bytes of the domain's conflict nodes + their lifecycles).
- **What it buys.** A signature is a timestamped, attributable assertion "as of
  this state, I, the accountable human, have seen these tensions and their
  current resolutions." It converts the internal loop's "everything is visible"
  into an external "a named human has actually looked." Drift in *attention*
  (nobody re-signs while the graph changes underneath) becomes detectable: the
  harness can add a band — **stale/unsigned domain** — when a domain's tension map
  has changed since its last signature, or a signature has aged past its cadence.
- **Why it is deferred.** It needs a key-management and verification mechanism and
  a per-domain canonicalization of the tension map; both are out of scope for the
  CORE. The seam is ready: `Conflict.resolver` and `Stakeholder.domain` already
  give the binding between a tension and the human who must sign for it.

This ritual is decision **M5** in the CLAUDE.md OPEN list — the signature
mechanism and cadence await user confirmation.

## Open methodology decisions

M1–M31 are catalogued in the "OPEN methodology decisions" table of
[`../../CLAUDE.md`](../../CLAUDE.md). The original M1–M9 cover the pre-operator
core; the following new decision layers were crystallized as DRAFT requirements
(UNBUILT per `C-06e2d84e`) during the operator/context dossiers:

- **Operator/budget/delegation** (M17–M18, M20, M24–M25): `R-operator-acting-
  facet`, `R-context-budget-rule`, `R-delegation-conclusions-only`,
  `R-context-bounded-delegation`, `R-dependency-graph-parallelism`,
  `R-operator-crystal-is-claude-md`.
- **Goal/gap** (M19, M23): `R-goal-as-target-state`, `R-goal-type-vs-facet`.
- **Lifecycle aspects** (M10–M13, M16): `R-lifecycle-abstraction`,
  `R-process-aspect-first`, `R-task-vs-action-distinct-altitudes`,
  `R-statemachine-wellformedness`.
- **Crystallization + anchoring super-rules** (M22, M26–M31):
  `R-crystallize-knowledge-to-code`, `R-anchor-everything`,
  `R-speak-by-reference`, `R-crystallize-before-split`,
  `R-working-vs-substrate-budget`, `R-enforcement-gradient`,
  `R-requirement-enforced`, `R-uncrystallizable-is-missing-type`,
  `R-stale-substrate`, `R-enforcement-first-class`, `R-anchor-taxonomy`,
  `R-uncrystallizable-automated`.

All decisions are implemented with sensible defaults and remain open until the
user confirms or overrides — the framework practicing its own discipline of
visible openness.
