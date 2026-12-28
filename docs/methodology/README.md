# Methodology — the tension graph and its closed loop

This is the human-written companion to the executable model in `internal/ontology` and `internal/invariants`. It explains
one part of HotamSpec: how contradictions between requirements are kept visible. How a requirement is written as code is
in [AUTHORED-SPEC-CONTRACT.md](../AUTHORED-SPEC-CONTRACT.md); the generated detail is in
[`domains/hotam-spec-self/docs/gen/`](../../domains/hotam-spec-self/docs/gen/).

## 1. Why contradictions are kept

Business requirements are many, change constantly and contradict each other. The goal is not to eliminate contradictions
but to make them **visible and keep them visible over time**. So a contradiction is a first-class object with a status, a
resolver, a rationale and a history. It is never silently "fixed"; it moves through a lifecycle.

The invariants do not assert "no contradiction". They assert that contradictions are **well-formed and visible**: every
conflict has an axis, a context and a resolver, no edge dangles, every open hole states its question, every decision
justifies itself. The one forbidden thing is an *invisible* contradiction.

## 2. Conflict is a connector node

A naive model makes a conflict an edge `conflicts_with` between R-87 and R-203.
The edge holds nothing: remove it and the two requirements fall apart into
isolation. Hotam-Spec makes a **Conflict a first-class node** — a mediator through
which the two otherwise-unconnectable requirements first come to lie in one
structure:

```mermaid
graph TD
    R87["R-87<br/>decision in < 200ms"]
    R203["R-203<br/>full synchronous AML check"]
    C{"C-267c08a0<br/>latency-vs-completeness"}
    R300["R-300<br/>async pre-screen + fast-path"]
    R87 --> C
    R203 --> C
    C -.spawns.-> R300
```

The node carries what belongs to **neither** requirement:

- the **tension axis** — the dimension of divergence (latency vs completeness).
  It exists only because the two met; neither requirement "has" an axis alone.
- the **shared context** — the precise scenario where they collide (approving a
  payment at checkout). Outside it they might coexist peacefully.
- the **shared assumption** — the belief they interpret differently
  (`A-sync-budget`), frequently the real root of the dispute.

Because the knowledge lives on the node, three things become representable that an
edge-list cannot express:

- **Clustering.** Group conflicts by axis. A cluster of size > 1 is one
  unresolved *architectural* choice, surfaced as such in `TENSIONS.md`.
- **Lineage.** A conflict can *spawn* a requirement (`Conflict.derived`) that
  dissolves the tension — R-300 above is the child of the conflict, not a free
  requirement.
- **Inherited drift.** If the shared assumption dies, every conflict resting on
  it revives at once — one trigger re-opens a whole semantic cluster.

The ontology enforces the insight structurally: a `Requirement` has only
*supportive* relations (`supports`, `refines`, `depends_on`). A conflict belongs
to neither requirement, so it **cannot** be written as a requirement field — the
naive `conflicts_with` edge is unwritable by construction.

### Detection redefined

Surfacing a contradiction = **materializing the missing connector node**. The
detector therefore hunts requirement pairs that *should* have a node but don't —
latent connectors — which is stronger than checking already-recorded invariants,
because it points at the invisible. The current heuristic
(`hotam inspect`: two non-rejected requirements share an
assumption and have no node between them) is a deliberate stub; the real semantic
detector is deferred (see the roadmap). The hard boundary holds throughout: a
suspect is presented to a human, never auto-materialized.

## 3. The three invisibilities

1. **Direct contradiction** — two requirements that cannot both hold. Caught by a
   machine check where the claim is machine-readable, otherwise materialized as a
   node by a human/AI.
2. **Hidden dependency** — requirement A silently relies on an assumption that
   requirement B negates. This is a contradiction *through a chain*; it needs the
   graph, not a flat list (`hotam brief A-...` shows who rests on an assumption).
3. **Context drift** — a requirement was meaningful under assumption X, X has long
   been false, nobody revisited it. This is a contradiction *with time*; it is
   catchable only because each `Assumption` carries its own lifecycle
   (HOLDS / UNCERTAIN / DEAD). When an assumption flips to DEAD, its dependents
   light up.

## 4. The closed loop — the operating procedure

One deterministic question — *what now?* — is answerable from any state:

```mermaid
graph LR
    S["State<br/>graph + generated docs + tests"] --> D["Diagnosis<br/>hotam what-now"]
    D --> N["Next-action<br/>typed + prioritized"]
    N --> A["Action<br/>apply proposal"]
    A --> R["Regenerate<br/>hotam gen-spec"]
    R --> S
```

`hotam what-now` (`internal/diagnose` + `cmd/hotam/what_now.go`) loads the
whole graph and emits a priority-ordered list of typed actions, each with a
kind, a target object id, a human imperative and a priority band:

1. **STRUCTURE** — failing structural invariants. Highest priority: a malformed
   graph makes every softer diagnosis unreliable.
2. **DRIFT_FALLOUT** — dead assumptions with live dependents (the revived
   cluster).
3. **CONFLICT_STALLED** — conflicts still DETECTED/ACKNOWLEDGED with no resolver
   resolution.
4. **OPEN_ITEM** — `OPEN(question)` requirements awaiting a decision.
5. **LATENT_CONNECTOR** — heuristic missing-connector suspects, for AI review
   only.

Two more bands frame these: REFLECTION, the framework's or operator's own debt, and ADVISORY, reminders such as overdue
reviews that never block. A violation always comes before both.

An empty list is itself an answer: the graph is well-formed and every
contradiction is visible, resolvered and current.

## 5. The AI's three roles and the hard boundary

- **Detector** — proposes materializing a missing connector node, with a concrete
  collision scenario.
- **Socratic partner** — surfaces hidden assumptions; it questions, it does not
  resolve.
- **Historian** — every decision carries rationale plus a revisit condition, so
  the AI can say "you decided this in Q2 for reason Y; the revisit condition has
  now triggered."

**Hard boundary:** the AI never closes a conflict silently. It presents,
justifies, asks; the decision and its recording stay with the human resolver —
otherwise invisibility returns, now AI-authored. The boundary is also structural:
the resolver of a conflict is, by invariant, not the owner of any member
requirement, so a tension is never adjudicated by an interested party.

See [`../development/ROADMAP.md`](../development/ROADMAP.md) for the deferred
formal layers and the external trust-anchoring ritual that binds this entire
internal contour to a living stakeholder.
