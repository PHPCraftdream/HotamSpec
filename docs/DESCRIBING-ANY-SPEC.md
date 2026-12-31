# Describing any spec with Hotam-Spec

[QUICKSTART-CONSUMER.md](QUICKSTART-CONSUMER.md) shows the shortest path: one
zero-argument method, one `Fact`, one generated sentence. This page answers the
next question: **how do I describe a spec that does not look like that** —
functions with parameters, state that changes, tables of cases, rules that
cannot be tested, decisions that were rejected?

Every pattern below was run end to end on foreign domains (a lending library,
an order workflow, tax and pricing rules, a clinic with prose-only policy, a
two-language counter) with `init-project` → `go test` → `sync-domain` →
`gen-spec --spec` → `all-violations`. None of them needs engine changes.

## The one rule behind all of it

An **atom** is a *bound method value with zero arguments*: `recv.Method`, where
`recv` is a value you construct in the test. The test proves the method; the
method's doc comment is the sentence that is generated. Everything else is a way
of turning "a function with arguments" or "something that happens over time"
into such a method.

| You want to say | Write |
|---|---|
| a computed value | `func (x T) Value() V` + `hotamspec.Fact(t, T{...}.Value, want)` |
| a yes/no relation | `func (x T) Is…() bool` + `hotamspec.Holds(t, T{...}.Is…)`; for a false case add `hotamspec.Expect(false)` |
| a function of several inputs | put the inputs in a struct (the **operand object**) and make the function its method |
| an operation that can be refused | **fact, rule, decision, action, result**, one small method each |
| a story of several operations | a **journey object** holding the state before, with one query method per fact about the result |
| a table of cases | one atom, many `WithCase` calls |
| an object in a state several tests need | a **state factory**: one function named after the state |
| a rule that cannot be run | a prose requirement in `spec/requirements.go` |
| something you decided *not* to do | a `REJECTED` requirement that `replaces` its successor |

## Functions with parameters: the operand object

`Fact` takes `recv.Method`, never `Method(args)`. Make the arguments the
receiver:

```go
// Sale is an amount and the VAT rate that applies to it.
type Sale struct {
	AmountCents  int64
	RatePermille int64
}

// Tax in cents, rounding half up (away from zero for refunds)
func (s Sale) TaxHalfUp() int64 { … }
```

```go
hotamspec.Fact(t, Sale{1000, 190}.TaxHalfUp, int64(190))
hotamspec.Fact(t, Sale{5, 500}.TaxHalfUp, int64(3))   // 2.5 rounds up
```

The generated sentence is about the *operation*; the cases are its evidence.
Several cases on one method are normal and never create new requirements.

A lookup that can fail returns two facts, so give each its own atom:

```go
// Standard VAT rate of a country in permille
func (c Country) VATPermille() int64 { return lookupVAT(c).Rate }

// Looking up the VAT rate of a country outside the table fails with the unknown-country error
func (c Country) VATError() error { return lookupVAT(c).Err }
```

Errors are compared by message, so two different errors with the same text are
not told apart: give distinct failures distinct messages.

## Behaviour: fact, rule, decision, action, result

Most operations are "may this happen, and what happens then". Build them from
small methods, each calling the ones before it, and make every one an atom. The
whole example is [worklog](../cmd/hotam/testdata/corpus/worklog/spec/model/work.go),
taking a task into work:

| Step | Answers | In the example | Form |
|---|---|---|---|
| fact | what is true now | `Task.IsCompleted`, `Task.IsInProgress` | `Holds`, yes and no |
| rule | what is allowed, over the facts | `Task.IsOpen`, `Work.HasFreeHands` | `Holds`, yes and no |
| decision | which rule refuses, by name | `Work.Refusal() Refusal` | `Fact`, a case per reason and one for "not refused" |
| action | does what the decision allows | `Work.Start() Work` | `Fact` on the whole object after |
| result | what the action changed and what it left alone | `Work.ChangedByStart() bool`, `Work.RestKeptByStart() bool` | `Holds`: changed when allowed, unchanged when refused; the rest kept always |
| journey | where several actions in a row lead | `TwoTasks.InTurn() Work` | `Fact` on the object at the end, and a scenario that tells the steps |

```go
// A refused start names the first reason that applies: the task is completed, then a task is in progress
func (w Work) Refusal() Refusal {
	if !w.Next.IsOpen() {
		return TaskCompleted
	}
	if !w.HasFreeHands() {
		return WorkInProgress
	}
	return NotRefused
}

// Starting the next task puts it in progress unless the start is refused
func (w Work) Start() Work {
	if w.Refusal() == NotRefused {
		w.Next.State = InProgress
	}
	return w
}
```

- The action asks the decision and repeats no condition, so the sentence about a
  rule and the behaviour of the action cannot drift apart.
- The receiver is a value: the action returns the object after it and the
  caller keeps the one before, which is how the result is checked.
- A reason is a constant of its own type. `hotam gaps` asks for an example of
  every reason. When two reasons apply at once, the phrase says which is named.
- The production code calls the same methods: `Refusal` for the message to the
  user, `Start` for the change.
- "Something changed" is a weak result on its own: it stays true when the action
  changes the wrong thing. The action atom compares the whole object after, and a
  law (`//hotam:invariant`) says what the action never touches.
- Every action returns the object, so a journey is a chain of the same methods
  (`….Start().Postpone()`), a refused step included. It needs no rule of its own.

A fact and a rule over that one fact are two atoms: "the task is completed" says
what is, "a completed task cannot be started" says what is allowed, and only the
second changes when the business changes its mind. Leave out a step whose
sentence would repeat its neighbour's.

Limits of the pattern today:

- An atom has one result, so the action does not return the reason beside the new
  object. Ask `Refusal` first, or give the result a struct that holds both.
- A slice inside the object is shared by the object before and after. An action
  that changes an element copies the slice first (`slices.Clone`), or the
  "before" changes too. For the same reason `RestKeptByStart` compares with a copy
  taken before the start.
- The rule page groups atoms by object, not by step.

## State that changes: the journey object

A method on a value cannot mutate it, and an atom must be a pure question. Model
the *sequence* as a value and ask questions about where it ends:

```go
// HappyPath is an order that is paid, shipped and delivered, in that order.
type HappyPath struct{ Shop Shop }

// Final state of the order after payment, shipping and delivery
func (h HappyPath) FinalState() State { … }
```

```go
hotamspec.Fact(t, HappyPath{stocked(big, 5)}.FinalState, Delivered)
```

Use one journey object per story (`HappyPath`, `CancelAfterPay`,
`PayTwice`…) and one atom per thing you want to say about its outcome. For the
step-by-step narrative, add a scenario that **shares the atom's ID**:

```go
s := hotamspec.NewScenario(t, "R-happy-path-final-state", "An order is paid, shipped and delivered")
s.Given("a created order of a desk and two pens", "total_cents", big.TotalCents())
s.When("the customer pays")
sh, err = sh.Pay()
s.Then("payment is accepted", err == nil)
```

A scenario whose ID matches no atom and no existing requirement is **refused**
at discovery (it would appear in no generated text): give it a `Fact`/`Holds`
atom with the same ID, point it at an existing requirement ID, or delete it.
Use `Then(label, condition)` for outcomes; `Eq(label, got, want)` renders as a
"Then" line too, so `s.Eq("cents charged", got, 11070)` reads "Then cents
charged 11070".

## Objects in a named state: the state factory

Tests of behaviour keep asking about the same few states: a person who is busy,
an order that is paid. Build each of them in one function, named after the state
in the words of the domain, and keep the functions together in `states_test.go`
beside the tests:

```go
// A person whose other task is in progress.
func busy() Work { return Work{Next: planned(), Rest: []Task{completed(), started()}} }

// A person who has started their only task.
func begun() Work { return alone().Start() }
```

```go
hotamspec.Holds(t, busy().HasFreeHands, no("another-task-in-progress", busy())...)
hotamspec.Fact(t, begun().Finish, finished(), example("finish-completes-started", begun())...)
```

(`example` and `no` attach the case and its input.) The test then says which state it is about, and when the object gets a new field
or the state a new meaning, one function changes instead of every test. The whole
example is [worklog](../cmd/hotam/testdata/corpus/worklog/spec/model/states_test.go).

- **A function, not a variable.** Every call builds the object anew. A slice or
  map inside a shared variable is shared too, and one test could change it for
  the next. Where a state holds a slice or a map, a short test shows it: call the
  function twice, change one object, look at the other (`TestStatesAreBuiltAnew`
  in the example).
- **One function, one state.** Write `paidShop()`, not `shop(paid, stocked, …)`: a
  factory with switches is a second model nobody checks. A parameter is for a value
  that does not change what the state is, such as how many units are in stock.
- **What the rule turns on stays in the test.** At a limit write the number where
  the reader looks for it: `Parcel{Grams: 30001}`. The rule page shows the whole
  object anyway, if the case passes it to `WithInput`.
- **Reach a later state by the actions that lead to it**: `begun()` starts the task,
  it does not set the field. A state no action leads to cannot then slip into the
  examples. The exceptions are the first state, a state that is wrong on purpose,
  and the expected result of the very action: `Start` is compared with an object
  written out by hand, or it would be compared with itself.
- **Only what is shared.** A state one test needs, or an operand of a value or two
  (`Sale{1000, 190}`), stays a literal in the test.
- One function per state also keeps a reading narrow: `hotam mirror` follows a test
  into the functions it calls, so a changed state asks to reread only the rules
  shown on it.

The factories live in test files. A constructor the product itself needs, such as a
new order, belongs to the model, and the factory calls it.

## A table of cases: `WithCase`

When one rule has many rows, keep **one atom** and add a `WithCase` per row.
Turn the mode on once in `manifest.json`:

```json
"conformance": {"rule_cases": true}
```

```go
func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "compute", Target: "pricing"})
}

for _, tc := range rows {
	hotamspec.Fact(t, tc.sale.TaxBankers, tc.want, c(tc.id),
		hotamspec.WithInput(saleInput(tc.sale)))
}
```

- `ID` is the stable identity of the case. On the rule page it is the first
  column of the rule's example table; the sentence itself never carries it.
- `Producer` is optional. Declare it only if the execution really reports it.
- Without `WithInput` the page shows the *expected* value but not the input
  that produced it; add `WithInput` whenever a reader needs to see the row.
  Pass the operand object itself (`hotamspec.WithInput(tc.sale)`): a struct with
  exported fields and no `String` method is shown field by field, and when every
  row's input has the same few short fields the table gives each field its own
  column, in declaration order.
- A **rule atom** shows "unverified" in evidence coverage **by design**: passing
  examples cannot prove a rule for every input. The sentence is the rule, the
  cases are what it was checked against. This is not a failure.

If the engine says a `WithCase` call needs `rule_cases`, the message names the
exact manifest key to add.

## What the analyst reads: the rule page

`hotam gen-spec --spec` writes the rule page (`docs/gen/spec/<package>.md`) in
the reader's language, without requirement ids, statuses or test paths — those
stay in the technical evidence it links to. For a domain with
`self_executing_atoms` or `rule_cases` it reads like this:

- rules are **grouped by the object** their method belongs to, objects in the
  order of their first rule; each object shows its doc comment and exported
  fields;
- each rule shows its phrase (the method's doc comment), the domain operation
  (`Line.TotalCents`), and a **table of its examples** in the order the test
  ran them: case, supporting facts, input (by field when it fits), the required
  result, and — only for a failed case — what the code returned;
- a `true`/`false` result reads yes/no in the page's language; a constant with a
  translated doc comment reads as its translation;
- object and field doc comments take the same `>>>>> lang=` blocks; an unmarked one
  is shown on the default-language page only;
- a scenario sharing the rule's ID follows the table as a short narrative
  without per-step "held" marks; a failed step still shows what went wrong.

A specification whose claims start with section keys (`§1 …`) keeps its flat
section order instead of the grouping. Inputs that do not fit a table cell
(source text, long values) fall back to the value blocks.

## Requirements that cannot be run

Policy, legal duties, human procedures and performance targets have no
`go test`. Declare them as requirements in `spec/requirements.go`; they live in
the graph, owned and anchored, and are honest about not being executable:

```go
prose(hotamontology.Requirement{
	ID: "R-privacy-retain-nothing", Owner: "dpo", Enforceability: "INHERENTLY_PROSE",
	Claim:      "Personal data of a patient MUST NOT be retained after the appointment is completed.",
	Why:        "Data minimisation: keep nothing that is not needed.",
	SourceRefs: []string{"GDPR Art. 5(1)(c)(e)"},
})
```

A prose requirement needs, besides the ID, owner and claim: `Enforcement:
"PROSE"`, `Enforceability` (`INHERENTLY_PROSE` for what can never be a test,
`ENFORCEABLE` for what could be once a harness exists), `DeclOrder` (source
order), and the `CreatedAt`/`SettledAt` dates. Fill them once in a helper
instead of by hand each time:

```go
var order = 0

func prose(r hotamontology.Requirement) {
	order++
	r.DeclOrder = order
	if r.Status == "" {
		r.Status = "SETTLED"
	}
	r.Enforcement = "PROSE"
	r.EnforcedBy = []string{}
	r.Relations = append([]hotamontology.Relation{}, r.Relations...)
	if r.Assumptions == nil {
		r.Assumptions = []string{}
	}
	r.CreatedAt = "2026-12-14"
	if r.Status == "SETTLED" {
		r.SettledAt = "2026-12-14"
	}
	Requirements.MustRegister(r.ID, r)
}
```

`ENFORCEABLE` + `BlockedOn: "what is missing"` is the way to say "this should
become a test, and here is what stops it". Once the business has accepted the
requirement it may be `SETTLED` even under the atoms profile: it is exempt from
the carrier demand and listed in UNENFORCED.md with its blocker. Keep it `DRAFT`
while it is not yet accepted. A blank `BlockedOn` is no excuse.

## Atoms readable at a glance: `atom_shape: "strict"`

A domain can ask that every atom stays short enough to check against its phrase
at a glance: `"atom_shape": "strict"` in `manifest.json`. Every proven atom, and
every helper it reaches, then has at most 5 statements (nested ones included)
and one branching level; no loops, goroutines, `defer` or `select`; no writes
through a pointer receiver; and calls only to atoms, helpers of the same shape
or the standard library. A violation names the atom or helper, the line and the
way out.

When an atom is composite on purpose (a fold over lines is the rule itself),
mark it with the Go directive, no space after `//`, so it never enters the
phrase:

```go
// Copies on the shelf across all its books
//hotam:composite the sum over books is the rule itself
func (s Shelf) Copies() int { ... }
```

It is then exempt, and `hotam what-now` lists it as shape debt. The flag is
one-way: once `graph.lock` has seen it, dropping it is a violation.

Only the methods tests record stand as atoms. A documented method with no
parameters that no test records (an `EndMin` the overlap rule calls) is a
helper: its shape is checked as part of the atom that calls it.

## What the examples leave out: `hotam gaps`

Write the atom, write its examples, then ask what they have not shown yet:

```
hotam gaps --changed --domain domains/<name>     # the atoms you just touched
hotam gaps R-member-may-borrow --domain ...      # one atom, whole card
hotam gaps --domain ...                          # every atom; cards only where there are hints
```

Each card puts the claim, the method with its phrase, the helpers it calls and
the examples of a fresh run on one screen, then the hints:

| hint | what it asks |
|------|--------------|
| `uncovered` | a line of the atom, or of a helper, that no example reaches (from the coverage of the run; a helper line counts as reached when any atom using the helper reaches it) |
| `one-answer` | a yes/no atom whose examples all say yes (or all no), an error atom whose examples all fail (or all succeed) |
| `boundary` | `recv.Field < 18` and the examples give 16 and 30: none at 17 and 18, the two sides of the edge |
| `enum-unseen` | the atom decides on an enumeration (its result, or a field of its object, whose constants it reads) and some value appears in no example |
| `no-input` | a `WithCase` example without `WithInput`: the generated text shows the answer but not what went in |
| `no-examples` | the verifying tests never call the atom through `Fact` or `Holds` |
| `example-as-law` | the method reads its object, and the object was only built by bare `Fact`/`Holds` examples: the claim reads as a law while its condition is shown nowhere. Make the examples rule cases (`WithCase` with `WithInput`), narrate the condition (a scenario with `Given`), or mark the method `//hotam:invariant` if it holds for every object. Under `atom_shape: "strict"` this is a violation |

A law that holds for every input has no "no" case to show. Mark it, and
`one-answer` and `boundary` stop asking:

```go
// The same seed always draws the same winner
// not: Two draws with the same seed drew different winners
//
//hotam:invariant
func (d Draw) Replayable() bool { return d.Winner() == d.Winner() }
```

`hotam gaps --model` maps the structure instead, without running anything:
each type with its fields and the atoms that read them, and four holes —
`field-unread` (a field no atom reads: a rule is missing, or the field is not
needed), `state-unreached` (a state value no rule leads into and no example
starts from), `operation-unguarded` (a method that returns a changed object
with no case where it is refused), `shared-state` (an object in one state that
several tests write out field by field: give it a
[state factory](#objects-in-a-named-state-the-state-factory)). The last one asks
only about an object that sets a state, holds another object or has three fields
and more; an operand of a value or two may repeat.

Hints never block and never decide. A gap is usually a question for the
analyst — what happens to an IBAN with a stray symbol? is an unknown operation
a refusal? — and the answer becomes an example. Do not invent the business
value to silence a hint; a guess you are forced to make is an Assumption with
status `UNCERTAIN`. `--json` gives the same report to an agent.

## Decisions: rejected, replaced, in tension

- **Rejected.** An idea you chose not to follow stays in the graph so nobody
  proposes it again. Register it with `Status: "REJECTED"` and state in `Why`
  which requirement replaces it (`REPLACES R-…`). When you only rename an atom's
  method or type, keep the old ID: `sync-domain` prints the registry entry that
  binds it to the new name. When the rule itself changed, reject the old ID and
  give the new one a `replaces` relation: the graph is append-only.
- **Assumptions, axes, conflicts.** These are not requirements, so they go
  through the ordinary proposals (`hotam apply-proposal`, see
  [PROPOSAL-REFERENCE.md](PROPOSAL-REFERENCE.md)). Land the assumptions a
  requirement cites *before* syncing that requirement; `all-violations` names
  any dangling reference.
- **A real tension** between two requirements is a Conflict node with an axis,
  a context and a resolver. The resolver is a person, decided by a person; the
  AI presents, it does not decide.

## The analyst's task: a source and its points

Keep the analyst's message exactly as they wrote it, in the domain
(`sources/2026-12-15-orders.md`), and declare it with its SHA-256 in
`manifest.json`. Then list every point of the task as a **clause**:

```json
"specification_sources": [
  {"id": "task-2026-12-15", "path": "sources/2026-12-15-orders.md",
   "version": "2026-12-15", "sha256": "<sha256sum of the file>"}
],
"conformance": {
  "rule_cases": true,
  "clauses": [
    {"id": "orders-2", "strength": "MUST",
     "source_links": [{"source_id": "task-2026-12-15", "anchor": "L5"}]}
  ]
}
```

Link each atom to the point it answers, in `spec/requirements.go`:

```go
func init() {
	Requirements.MustRegister("R-order-discount-cents", hotamontology.Requirement{
		ID:          "R-order-discount-cents",
		ClauseLinks: []hotamontology.ClauseLink{{ClauseID: "orders-2"}},
	})
}
```

- A point that no atom answers is a violation, `clause_missing_decomposition`:
  the violation list is the list of what the task still asks for. A sync that
  links atoms for the other points still lands; the open point is carried over
  and named on every write until an atom answers it.
- The inventory is yours. The engine never guesses the points from the text:
  one demand per clause, so a sentence with two demands is two clauses.
- `strength` is MUST, SHOULD or MAY, as the analyst put it; `anchor` is the
  line (`L5`, `L5-L7`) or heading of the message.
- The saved message is never edited: its hash is checked
  (`check_specification_sources_current`). A new message from the analyst is a
  new source with its own clauses.

A whole worked example, kept green by the universality corpus:
`cmd/hotam/testdata/corpus/parcels` (the message in `spec/sources/`, its five
clauses in `corpus.json`, the links in `spec/requirements.go`).

## First time on a new domain

1. `hotam init-project <dir> --domain <name>`; add `"conformance":
   {"rule_cases": true}` if you will use `WithCase`.
2. Write the model, then the tests, in `domains/<name>/spec/model/`. Run
   `go test ./...` there until green — this is the proof. Then `hotam gaps`
   and `hotam gaps --model`: what they ask goes to the analyst.
3. `hotam sync-domain --domain domains/<name>`: the dry run lists exactly what
   would change and prints a `diff-hash`. Read it. Then repeat with
   `--today YYYY-MM-DD --confirm-hash <hash>` to land.
4. `hotam gen-spec --domain domains/<name> --claude-md CLAUDE.md --today
   YYYY-MM-DD --spec`.
5. `hotam all-violations --domain domains/<name>` must say `0 violations`
   once every point of the analyst's task has its atom.
6. Commit the whole tree, generated documents included. In CI, a plain
   `gen-spec` with the same pinned `--today` must leave it unchanged.

Later, whenever you add or change an atom, step 3 comes before step 4. If you
run `gen-spec` first, it stops and names the `sync-domain` command to run.

## What the mirror pair does and does not cover

`hotam mirror show <id>` prints the claim, the `implemented_by` source and the
`verified_by` source with one **pair hash**. A reviewer — a person or a model —
reads them, records a verdict, and the reading goes **STALE** the moment the
claim, either source or a declaration that code or test depends on changes. The engine
never issues a verdict itself.

```bash
hotam mirror record R-parcel-too-heavy --domain domains/parcels --pair-hash <hash> \
  --verdict matches --reviewer-kind human --reviewer "<name>" \
  --rationale "The method refuses above 30000 g, as the phrase says; the edge is shown."
```

`--verdict` is `matches`, `partial`, `mismatch` or `cannot_judge`; a model records
`--reviewer-kind llm` and its name.

In a domain with several languages the claim is shown and hashed in all of them: the
reading says that each wording matches the code.

For an atom, the pair also shows the helpers it calls: the package functions
and methods its body reaches, followed through further helpers but never into
another requirement's atom (that atom has its own phrase and its own pair). A
documented method that no requirement implements is a helper too. A change in
a helper marks the reading stale. The walk is syntactic: a method call counts
every method of that name declared in the package.

The pair also covers the **declarations** the atom depends on, shown as `DECL`:
package-level consts, vars (rate tables included, with the `init` functions
that fill them), types, and functions of other packages of the domain module,
followed transitively and again never into another atom. So changing the VAT
rate marks every rule that reaches it, and changing an unrelated const marks
none. An `implemented_by` that names a plain function is followed the same way.
In an `iota` group a const changes only when its own value can. Comments,
layout, line endings and file order do not count.

What the body of a `verified_by` test reaches is followed too and shown apart,
as `TEST_DECL`: example tables, constants and helpers in `_test.go` files of the
tested package or of its `_test` package, and fixtures in other packages of the
module. It errs toward more, so editing a test helper that changes no example
also marks the reading stale.

Not covered, so reread by hand when these change: code and values outside the
domain module (the standard library, other modules), data read from files
(`go:embed` included), methods called only implicitly (a `String` method used
by `fmt`, a `TestMain`), the recorder, and the declaration of a type that
`implemented_by` names without a function.

The fingerprint has a version. A reading or acceptance recorded with an earlier
one cannot be checked: `mirror todo` lists it as stale or changed since
accepted and says why. Read it, or show the rule, again.

`hotam mirror todo` says where reading is owed: the atoms nobody has read,
the readings that went stale, and the current readings whose verdict is not
`matches`. A `mismatch`, `partial` or `cannot_judge` is a question for the
analyst — the phrase says one thing and the code does another, and only the
analyst knows which one is right; never fix either quietly. `hotam what-now`
shows the same as a short `[reading]` band under the diagnosis. The band is
computed live from the source and the mark store: it is not a violation, it
is not in the diagnosis and it never enters the generated documents.

The unit of reading is the requirement. In an atom domain a requirement is one
atom, and its pair stops at every other atom, so a reading is a reading of that
atom. A test shared by several atoms is part of each of their pairs: when it
changes, all of them go stale. One test per atom, as the scaffold writes them,
keeps a change to one rule from asking to reread the others.

## The analyst accepts the rule as shown

Reading is the agent's step; accepting is the analyst's. Show the analyst the
rule as it reads on the rule page — its phrase with its examples — and when
they answer that it is right, record their words:

```bash
hotam mirror show R-parcel-too-heavy --domain domains/parcels   # prints the pair hash
hotam mirror accept R-parcel-too-heavy --by analyst --pair-hash <hash> \
  --words "Yes, that is right: nothing over 30 kg ships." --domain domains/parcels
```

- The acceptance is a `gate_signoffs` entry on the requirement, stage
  `acceptance`, SIGNED, with the analyst's words verbatim and the current pair
  hash as evidence. It lands like `hotam land`: a refused write leaves nothing.
- `--by` must be a declared stakeholder: the analyst resolves questions about
  the rules and owns none of them, so declare them beside the business owners.
- `--pair-hash` (from `hotam mirror show`) is required, one rule per call: a
  rule that changed between showing it and recording the answer is refused.
- From the first acceptance on, `hotam mirror todo` and the `what-now` band
  list the atoms **not accepted** and those **changed since accepted** — the
  phrase, the code or the examples changed after the analyst said yes. Show
  those again. A domain that never records an acceptance is not asked for one.
- Acceptance is a signal, not a gate. A domain that wants it as a gate puts
  `acceptance` in its `gate_stage_order`; otherwise the stage stays outside
  the order and `check_gate_signoff_monotonic` leaves it alone.
- When the analyst says no, nothing is recorded: change the phrase, the code or
  the examples with them, then show the rule again.

## Known limits (honest list)

- An atom's subject is `recv.Method` with zero arguments. There is no way to
  hand `Fact` a function call; the operand object is the pattern, not a
  workaround.
- Structs are compared field by field, strictly, and shown as `{Name:value …}`
  (or a field-by-field object in rule cases) when every field is exported and
  the type has no `String` method; a type with unexported fields or a
  `String`/`Format`/`Error` method is shown through that method or `%v`.
- An expected error matches a returned error when `errors.Is` holds, so a
  wrapped sentinel passes (not in a rule case, which compares exact typed
  values); otherwise errors compare by message. Values compare by their data,
  not their printed text; a nil slice and an empty slice are equal. Put what matters into a comparable scalar (a
  string, a count, a state) when the difference is the point of the
  requirement.
- Floats compare exactly unless the `Fact` carries
  `hotamspec.WithTolerance(0.005)`; the page then shows `want ± 0.005`.
  Tolerance is for fact mode only: a rule case compares exact typed values.
  Integers (cents, permille) remain the clearer choice where they fit.
- Case IDs are never part of a rule's sentence; on the rule page they label the
  rows of its example table.
- Rule atoms are listed as "unverified" in evidence coverage by design.
