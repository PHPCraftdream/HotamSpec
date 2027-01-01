<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# MODELS.md — Обзор авторской модели объектов (Hotam-Spec)

Создано разбором авторского дерева `spec/` домена через `go/ast`: объекты (struct/type), поля, методы и типизированные sentinel-ошибки в порядке от общего к частному. Это обзор только для чтения: он не запускает и не проверяет типы исходного кода, а лишь перечисляет объявления.

**Просканировано файлов: 64; объектов: 126; функций верхнего уровня: 83; типизированных ошибок: 0.**

---

## `cmd/hotam/apply_proposal.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/carried_violations.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/gen_docs_current_wiring.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/gen_spec.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/land.go`

пакет `main`

### `LandResult` (struct)

LandResult is the --json envelope for a successful `hotam land` (or `hotam propose --land`) invocation: whether the graph was applied, the anchor landed (empty for batch mode), the graph path written, how many docs were regenerated, and any violations found. On the failure path no LandResult is produced — the error is returned to main.go which routes it to stderr and exits non-zero, consistently with every other command.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Landed` | `bool` | `json:"landed"` |  |
| `Anchor` | `string` | `json:"anchor,omitempty"` |  |
| `GraphPath` | `string` | `json:"graph_path,omitempty"` |  |
| `RegeneratedDocs` | `int` | `json:"regenerated_docs"` |  |
| `Violations` | `[]string` | `json:"violations"` |  |

## `cmd/hotam/language_freshness_wiring.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/mirror.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/mirror_accept.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/status.go`

пакет `main`

### `StatusReport` (struct)

StatusReport is the JSON/text-rendered shape of `hotam status`'s output. Field names are flat and explicit so an agent can consume them in one pass without further processing (R-agent-never-lost's single-shot-pulse counterpart to the LIVE-STATE crystal block).

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Today` | `string` | `json:"today"` |  |
| `TopAction` | `string` | `json:"top_action"` |  |
| `SettledCount` | `int` | `json:"settled_count"` |  |
| `EnforcedCount` | `int` | `json:"enforced_count"` |  |
| `CloseableDebtCount` | `int` | `json:"closeable_debt_count"` |  |
| `WaitingDebtCount` | `int` | `json:"waiting_debt_count"` |  |
| `OverdueCount` | `int` | `json:"overdue_count"` |  |
| `NeverReviewedCount` | `int` | `json:"never_reviewed_count"` |  |
| `ViolationCount` | `int` | `json:"violation_count"` |  |
| `NodeCount` | `int` | `json:"node_count"` |  |

## `cmd/hotam/sync_common.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_domain.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_lost.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_self.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/upgrade.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/what_now.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/write_tx.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/diagnose/signal.go`

пакет `diagnose`

### `Signal` (struct)

Signal is one actionable item produced by DiagnoseSignals.  Check names the predicate/source that produced this signal (e.g. an invariant check name, a reflection condition, or a fixed producer label). It is the grouping key the what-now renderer uses to collapse several identical-kind signals affecting different nodes into one line, so every producer MUST set it.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Source` | `string` | `json:"source"` |  |
| `Priority` | `int` | `json:"priority"` |  |
| `Check` | `string` | `json:"check"` |  |
| `Target` | `string` | `json:"target"` |  |
| `Message` | `string` | `json:"message"` |  |
| `phrase` | `phrase` |  |  |

**Методы:**

- `func (s Signal) Say(text func(template string, args ...any)) string`
  Say renders the message with text, a translator of Sprintf templates.
- `func (s Signal) saying(template string, args ...any) Signal`

**Функции:**

- `func Actions(signals []Signal) []Signal`
  Actions leaves out the roadmap note: a requirement waiting for a feature that does not exist is worth listing, but there is nothing to do about it now.
- `func ActionsFirst(signals []Signal) []Signal`
  ActionsFirst puts what can be done before the roadmap note, so that a short list starts with NextAction.
- `func DiagnoseSignals(g *ontology.Graph, today string) []Signal`
  DiagnoseSignals derives the full prioritized signal list for a graph as of today (YYYY-MM-DD). today is threaded through explicitly (rather than computed internally via time.Now()) so callers — and ultimately the generated docs/gen/*.md + root CLAUDE.md/AGENTS.md/GEMINI.md crystals that embed FreshnessSignals' OVERDUE/NEVER-REVIEWED messages — are reproducible and byte-identical when regenerated twice with the same today (R-... idempotency; see gen-spec's --today flag). Every caller not itself exposing a --today flag defaults to time.Now().Format("2006-01-02").  This is a thin wrapper over DiagnoseSignalsWithViolations, computing its own invariants.AllViolations(g) pass — the right default for every existing caller (hotam what-now/status, internal/generator's doc projections), all of which want signals derived from a FRESH violation scan of g. See DiagnoseSignalsWithViolations's own doc comment for the one caller that must NOT take this path (check_domain_claude_md_current, internal/invariants/claude_md_current.go), which supplies an already-computed violation set instead to avoid re-entering invariants.AllViolations while it is itself still running.
- `func DiagnoseSignalsExcludingDiskProjection(g *ontology.Graph, today string) []Signal`
  DiagnoseSignalsExcludingDiskProjection is DiagnoseSignals' EXCLUDING-variant sibling: it computes signals from invariants.AllViolationsExcludingDiskProjection(g) instead of the full invariants.AllViolations(g) — i.e. every ComparesOnDiskProjection check (check_spec_md_current, check_domain_claude_md_current) is left out of the violation set feeding this signal list.  The ONLY caller is internal/generator's domainPulse, for a SIBLING domain's pulse line inside a DOMAIN-MAP block render (see invariants.AllViolationsExcludingDiskProjection's own doc comment for the full rationale: a sibling pulse line has never needed check_spec_md_current/check_domain_claude_md_current's byte-comparison staleness signal, and calling the FULL AllViolations there created real, observed mutual recursion between sibling domains once check_domain_claude_md_current existed — confirmed via a captured goroutine stack trace). The ACTIVE domain's own LIVE-STATE block (this function's sibling, DiagnoseSignalsWithViolations via BuildLiveState) is unaffected — it always receives the full, precise violation set, either computed fresh (BuildLiveState's own plain path) or supplied via ViolationsOverride when check_domain_claude_md_current itself is the caller.
- `func DiagnoseSignalsWithViolations(g *ontology.Graph, today string, violations []invariants.Violation) []Signal`
  DiagnoseSignalsWithViolations is DiagnoseSignals' core, parameterized over an already-computed violations slice instead of calling invariants.AllViolations(g) itself. It exists for exactly one reason: internal/invariants/claude_md_current.go's check_domain_claude_md_current needs a fresh render of the domain's CLAUDE.md (via internal/generator.RenderClaudeMDFromTemplate, which embeds this same signal list in its LIVE-STATE block and, when the active domain also appears in its own DOMAIN-MAP, in that domain's pulse line too) to compare against the committed file — but that check itself runs FROM INSIDE invariants.AllViolations(g)'s own fan-out. If the render path called plain DiagnoseSignals (which calls invariants.AllViolations(g) again, for the SAME g), the result would be unbounded same-process recursion: AllViolations -> check_domain_claude_md_current -> render -> DiagnoseSignals -> AllViolations -> check_domain_claude_md_current -> ... (a genuinely different, harder problem than check_spec_md_current's own recursion concern, which is bounded by a subprocess boundary — see internal/gate/test_exec.go's recursionGuardEnv doc comment — because go test spawns a NEW process, whereas this is all in-process).  Passing the ALREADY-COMPUTED violations list (the very set invariants.AllViolations(g) is in the middle of assembling when this check's own Check func runs) breaks the cycle: the render this check verifies against is computed from the same violation snapshot every OTHER check in the same AllViolations pass sees, so the comparison stays meaningful (not a stale or partial view) while never calling back into AllViolations for g itself.
- `func NextAction(signals []Signal) (Signal, bool)`
  NextAction is the first of Actions, false when there is nothing to do.
- `func TopAction(g *ontology.Graph, today string) string`

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `PReflection` |  | `0` |  |
| `PStructure` |  | `1` |  |
| `PDriftFallout` |  | `2` |  |
| `PConflictStalled` |  | `3` |  |
| `POpenItem` |  | `4` |  |
| `PLatentConnector` |  | `5` |  |
| `PRuntime` |  | `6` |  |
| `PAdvisory` |  | `7` |  |
| `UncertainAgingMinDependents` |  | `rules.DoubtThreshold` |  |
| `NoCalendar` |  | `""` | NoCalendar is the `today` every committed projection passes: date-dependent signals (overdue review, aspiration decay) are left to the live commands, so an unchanged graph renders the same bytes on any day. |

## `internal/freshness/review.go`

пакет `freshness`

### `Review` (struct)

Review — что календарь говорит об одном требовании сегодня.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Enforcement` | `string` |  |  |
| `BlockedOn` | `string` |  |  |
| `LastReviewedAt` | `string` |  |  |
| `ReviewAfter` | `string` |  |  |
| `Today` | `string` |  |  |
| `SkipsGuarded` | `bool` |  | SkipsGuarded is the domain's review_skips_guarded. |

**Методы:**

- `func (r Review) DueSoonWindow() int`
  Просмотр считается скорым, когда до его даты осталось меньше стольких дней
- `func (r Review) IsDueSoon() bool`
  Просмотр считается скорым в день его даты и пока до неё остаётся меньше дней, чем в окне not: Просроченный просмотр, просмотр за пределами окна и просмотр без даты скорым не считается
- `func (r Review) IsGuarded() bool`
  Домен, который пропускает охраняемые просмотры, не спрашивает даты у требования, которое доказано или ждёт недостающей возможности not: Без этого переключателя или без того, что вновь откроет требование, оно остаётся в календаре просмотров
- `func (r Review) IsNeverReviewed() bool`
  Требование без прошлого просмотра и без следующей даты не просматривали никогда not: Требование с прошлым просмотром или со следующей датой непросмотренным не считается
- `func (r Review) IsOverdue() bool`
  Просмотр просрочен со дня после его даты not: До своей даты включительно и без даты просмотр не просрочен
- `func (r Review) Status() Status`
  Status is the first rule that holds, FRESH when none does.
- `func (r Review) isBlocked() bool`
- `func (r Review) isProven() bool`

## `internal/gaps/gaps.go`

пакет `gaps`

### `Card` (struct)

Card is one atom requirement, read at a glance.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Claim` | `string` | `json:"claim"` |  |
| `Atom` | `string` | `json:"atom"` |  |
| `Source` | `string` | `json:"source"` |  |
| `Helpers` | `[]string` | `json:"helpers,omitempty"` |  |
| `Tests` | `[]string` | `json:"tests"` |  |
| `Examples` | `[]Example` | `json:"examples"` |  |
| `Narratives` | `[]string` | `json:"narratives,omitempty"` | Narratives are the titles of the Given/When/Then scenarios recorded for this requirement next to its atom examples. |
| `Hints` | `[]Hint` | `json:"hints"` |  |
| `Problem` | `string` | `json:"problem,omitempty"` | Problem is set when a verifying test did not run cleanly; the coverage hints are then left out, since an aborted run proves nothing about reach. |

### `Example` (struct)

Example is one recorded run of the atom.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Test` | `string` | `json:"test"` |  |
| `Case` | `string` | `json:"case,omitempty"` |  |
| `Input` | `string` | `json:"input,omitempty"` |  |
| `Value` | `string` | `json:"value"` |  |
| `Pass` | `bool` | `json:"pass"` |  |

### `Hint` (struct)

Hint is one thing the examples leave out.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Code` | `string` | `json:"code"` |  |
| `Ref` | `string` | `json:"ref,omitempty"` | Ref is "file:line" when the hint points at a line of code. |
| `Text` | `string` | `json:"text"` |  |

### `Note` (struct)

Note reports a requested requirement that has no card.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id,omitempty"` |  |
| `Text` | `string` | `json:"text"` |  |

### `Options` (struct)

Options selects the atoms to read. With neither IDs nor Changed, every atom requirement of the domain is read.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `IDs` | `[]string` |  |  |
| `Changed` | `func(absPath string)` |  | Changed, when set, selects the atoms whose method, helpers or verifying test file it reports as changed (it receives absolute paths). |

### `Report` (struct)

Report is the result of one Collect call.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Cards` | `[]Card` | `json:"cards"` |  |
| `Notes` | `[]Note` | `json:"notes,omitempty"` |  |

**Функции:**

- `func Collect(g *ontology.Graph, opts Options) (Report, error)`
  Collect reads the selected atom requirements of g. It runs each verifying test once, with coverage of the atom's package, in a fresh execution session; it never writes to the domain.

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `CodeNoExamples` |  | `"no-examples"` | Hint codes. |
| `CodeUncovered` |  | `"uncovered"` | Hint codes. |
| `CodeOneAnswer` |  | `"one-answer"` | Hint codes. |
| `CodeBoundary` |  | `"boundary"` | Hint codes. |
| `CodeEnumUnseen` |  | `"enum-unseen"` | Hint codes. |
| `CodeNoInput` |  | `"no-input"` | Hint codes. |
| `CodeExampleLaw` |  | `"example-as-law"` | Hint codes. |
| `InvariantDirective` |  | `gate.InvariantDirective` | InvariantDirective marks a law: no example can answer false, and none is asked for. |

## `internal/gaps/modelmap.go`

пакет `gaps`

### `ModelField` (struct)

ModelField is one field and the requirements whose atoms read it.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Name` | `string` | `json:"name"` |  |
| `Type` | `string` | `json:"type"` |  |
| `ReadBy` | `[]string` | `json:"read_by,omitempty"` |  |
| `Unread` | `bool` | `json:"unread,omitempty"` |  |
| `IsState` | `bool` | `json:"state,omitempty"` |  |

### `ModelMap` (struct)

ModelMap is the structure of the atom packages at a glance: for each type, its fields and the atoms that read them, and the holes of that structure. It is static: no test runs.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Types` | `[]ModelType` | `json:"types"` |  |
| `Hints` | `[]Hint` | `json:"hints"` |  |

### `ModelType` (struct)

ModelType is one struct type of an atom package.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Name` | `string` | `json:"name"` |  |
| `File` | `string` | `json:"file"` |  |
| `Fields` | `[]ModelField` | `json:"fields"` |  |
| `Atoms` | `[]string` | `json:"atoms,omitempty"` | Atoms are the requirement IDs whose atom is a method of this type. |

**Функции:**

- `func BuildModelMap(g *ontology.Graph) (ModelMap, error)`
  BuildModelMap reads every atom package of g.

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `CodeFieldUnread` |  | `"field-unread"` | Model-map hint codes. |
| `CodeStateUnreached` |  | `"state-unreached"` | Model-map hint codes. |
| `CodeOperationUnguarded` |  | `"operation-unguarded"` | Model-map hint codes. |
| `CodeSharedState` |  | `"shared-state"` | Model-map hint codes. |

## `internal/gate/atom_helpers.go`

пакет `gate`

### `PackageFunc` (struct)

PackageFunc is one function or method declared in an authored package.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Ref` | `string` |  | Ref is "file:symbol" relative to the spec root, in implemented_by form ("spec/model/order.go:Order.TotalCents", "spec/model/order.go:discountOf"). |
| `Decl` | `*ast.FuncDecl` |  |  |
| `File` | `*ast.File` |  |  |
| `Atom` | `bool` |  | Atom reports a method that can stand as an atom on its own: it has a doc phrase, no parameters and one result. Every other function or method is a helper whose logic belongs to the atoms that call it. |

### `PackageFuncs` (struct)

PackageFuncs indexes the functions and methods of one authored package directory, without its tests (but see testView). It is a static, syntactic view: no type checking.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Fset` | `*token.FileSet` |  |  |
| `funcs` | `map[string]*PackageFunc` |  |  |
| `named` | `map[string][]*PackageFunc` |  |  |
| `types` | `map[string]bool` |  |  |
| `files` | `[]*ast.File` |  |  |
| `atomRefs` | `map[string]bool` |  | atomRefs, when set, are the refs that stand as atoms (see LimitAtomsTo). |
| `decls` | `map[string][]*pkgDecl` |  |  |
| `sources` | `map[string][]byte` |  |  |

**Методы:**

- `func (p *PackageFuncs) Callees(from *PackageFunc) []*PackageFunc`
  Callees returns the functions and methods of this package that fn calls directly, in call order. A bare call resolves to a package function of that name; a selector call x.m(...) resolves to every method named m declared in the package (without type information the receiver is unknown, so every candidate counts). A call that resolves to nothing here (a builtin, a conversion, another package, a method of a type declared elsewhere) is not a callee.
- `func (p *PackageFuncs) Files() []*ast.File`
  Files returns the parsed non-test files of the package, in path order.
- `func (p *PackageFuncs) Funcs() []*PackageFunc`
  Funcs returns every indexed function and method, in declaration order.
- `func (p *PackageFuncs) Helpers(start *PackageFunc) []*PackageFunc`
  Helpers returns the helpers reachable from start: the package functions and non-atom methods that start calls, and the helpers those call in turn. It never descends into an atom: an atom has its own phrase and its own pair.
- `func (p *PackageFuncs) LimitAtomsTo(refs map[string]bool)`
  LimitAtomsTo makes only the methods whose refs are in refs stand as atoms for Helpers and StrictShape. Atom-shaped means documented, no parameters and one result, which an ordinary documented method can also be; once the caller knows which methods requirements actually name (implemented_by, or the subjects recorded by tests), an atom-shaped method that none names is a helper like any other: its code joins the atom's pair and shape. Without a limit, every atom-shaped method stands as an atom.
- `func (p *PackageFuncs) Lookup(symbol string) *PackageFunc`
  Lookup returns the function or method declared as symbol ("name" or "Type.name"), or nil.
- `func (p *PackageFuncs) addFile(specRoot, path string, file *ast.File) error`
  addFile indexes the functions of one parsed file.
- `func (p *PackageFuncs) standsAsAtom(pf *PackageFunc) bool`
  standsAsAtom reports whether pf is an atom for the helper walk.
- `func (p *PackageFuncs) testView(specRoot, dir, name string) (*PackageFuncs, error)`
  testView is what the tests of package name in dir see: their own _test.go files and, unless name is the external test package, the package itself. The non-test files of p are shared, not parsed again.

**Функции:**

- `func CachedPackageFuncs(specRoot, dir string, atomRefs map[string]bool, cache map[string]*PackageFuncs) (*PackageFuncs, error)`
  CachedPackageFuncs returns the package in dir from cache, loading it on first use with its atoms limited to atomRefs. A missing directory is an error and is not cached.
- `func HelperRefs(specRoot string, implementedBy []string, atomRefs map[string]bool, packages map[string]*PackageFuncs) ([]string, error)`
  HelperRefs returns, for the atom-shaped implemented_by refs of one requirement, the "file:symbol" refs of every helper their code calls (see Helpers), in discovery order, without the refs already given. atomRefs, when not nil, limits which methods stand as atoms (see LimitAtomsTo): pass every ref the domain's requirements implement.  packages caches the loaded packages across calls (CachedPackageFuncs): a caller that walks many atoms of the same packages passes one map to every call; a single walk passes a fresh one.
- `func LoadPackageFuncs(specRoot, dir string) (*PackageFuncs, error)`
  LoadPackageFuncs parses every non-test .go file of the package directory dir (absolute) and indexes its functions; refs are made relative to specRoot.

## `internal/gate/spec_analyst.go`

пакет `gate`

**Функции:**

- `func UntranslatedScenarios(g *ontology.Graph, rows map[string]SpecRow) []string`
  UntranslatedScenarios lists, as "id (language)", the requirements whose scenario has a title or a step without the author's text in a declared language: the page of that language shows it as written.

## `internal/gate/spec_normative.go`

пакет `gate`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/generator/coverage.go`

пакет `generator`

**Функции:**

- `func BuildCoverage(g *ontology.Graph) string`
- `func CoverageMDHasContent(g *ontology.Graph) bool`
  BuildCoverage renders docs/gen/COVERAGE.md: for every SETTLED requirement, whether it carries a real carrier (authored implemented_by+verified_by, re-resolved against gate.SpecRootForGraph(g); or engine enforced_by) versus roadmap debt (SETTLED, ENFORCEABLE, no carrier yet) versus permanent discipline (SETTLED, INHERENTLY_PROSE) -- plus the domain's current authored-spec layer per the authored-spec design, read from the same go/ast scan models.go performs, EXTENDED with a fifth rung on that same ladder -- objects -> fields -> methods -> tests -> SCENARIOS -- and a ratchet counter of how many SETTLED+verified_by requirements still lack a scenario narrative. Both additions are CHEAP (AST-only, gate.ResolveSpecTest's HasScenario) and mode-independent: they never overlay a real executed verdict, so BuildCoverage renders byte-identically on every `gen-spec` run regardless of --spec.  DISCIPLINE-EXEMPT SECTION: for a discipline:full domain only (g.Discipline == loader.DisciplineFull), the doc additionally renders a "Discipline-exempt (inherently prose, no carrier)" section naming the SETTLED subset tagged Enforceability=INHERENTLY_PROSE that lacks a carrier -- the exact set check_settled_requires_scenario (internal/invariants/scenario_discipline.go) exempts from its carrier demand via its INHERENTLY_PROSE branch, surfaced here so that exemption is visible rather than silently folded into "0 violations". A non-discipline:full domain produces no such section at all (the exemption is dormant there -- the same honest-no-op shape loader.DisciplineFull's own doc comment establishes). CoverageMDHasContent reports whether COVERAGE.md carries real domain content — i.e. whether the graph is non-empty (task #364: withheld entirely from the docs/gen/ write set when the domain has zero axes/ stakeholders/requirements/conflicts/assumptions/operators/processes/goals/ entity_types/entities, mirroring the conditional-write pattern DECISIONS.md/ENTITIES.md/TENSIONS.md/PIPELINE.md/MODELS.md already use). A genuinely empty domain has nothing to render but the EmptyNotice placeholder BuildCoverage already falls back to (g.IsEmpty()) — so a fresh, unmodeled domain now produces ZERO files under docs/gen/, not a directory full of calm-but-empty placeholders.

## `internal/generator/models.go`

пакет `generator`

### `ModelLayerCounts` (struct)

ModelLayerCounts is the structural inventory COVERAGE.md (§4's layer progression: models -> fields -> methods -> tests) reads from the SAME go/ast scan BuildModels performs (now gate.ScanAuthoredModels), so the two projections never disagree about how many objects/fields/methods a domain's authored spec/ tree declares. Purely a count -- no rendering concern lives here.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Files` | `int` |  |  |
| `Objects` | `int` |  |  |
| `Fields` | `int` |  |  |
| `Methods` | `int` |  |  |
| `Errors` | `int` |  |  |

**Функции:**

- `func BuildModels(g *ontology.Graph) string`
- `func ModelsMDHasContent(g *ontology.Graph) bool`
  BuildModels renders docs/gen/MODELS.md: an object model overview -- objects (structs/types) -> their fields -> their methods -> their typed sentinel errors -- extracted via go/ast from a domain's authored spec/ tree.  Source selection differs by domain kind:    - An ORDINARY (non-self-hosting) domain is scanned by walking     SpecRootForGraph(g)/spec/ on disk (the domain's own authored model     code, e.g. domains/acme/spec/model/*.go) -- every *.go file under     spec/ EXCEPT *_test.go.   - A SELF-HOSTING domain (g.SelfHosting == true, e.g. hotam-spec-self)     has no authored spec/ tree of its own -- its "code" IS the engine.     Dumping the whole internal/ tree would bury the navigation value this     doc exists for, so only the FILES NAMED BY implemented_by/verified_by     entries on this domain's own requirements are parsed -- a focused     slice of engine types the discipline itself points at, resolved     against gate.SpecRootForGraph(g) exactly as the mechanical gate does.  Output is fully deterministic (files, objects, fields, methods, and errors are all sorted) so re-running against an unchanged spec/ tree yields byte-identical output. ModelsMDHasContent reports whether MODELS.md carries real authored content for this domain — i.e. whether the SAME go/ast scan BuildModels uses (gate.ScanAuthoredModels) finds at least one authored file. When false, genSpec withholds MODELS.md from the docs/gen/ write set entirely (the same conditional-write pattern DECISIONS.md/ENTITIES.md already use), because a domain with no authored spec/ model files has nothing to show but the "nothing found yet" template — pure noise for a young domain.
- `func ScanModelLayerCounts(g *ontology.Graph) (ModelLayerCounts, error)`
  ScanModelLayerCounts runs the same source selection BuildModels uses (gate.ScanAuthoredModels: ordinary domain -> spec/ on disk; self-hosting domain -> the focused implemented_by/verified_by-named engine file slice) and reduces it to counts only. Returns the zero value, not an error, when spec/ does not exist yet or no authored links name engine files yet -- mirroring BuildModels's own "nothing to show" branches (a calm, expected state, not a scan failure).

## `internal/generator/pipeline.go`

пакет `generator`

**Функции:**

- `func BuildPipeline(g *ontology.Graph, domainName string, gateOrder []string) string`
- `func PipelineMDHasContent(g *ontology.Graph) bool`
  BuildPipeline renders docs/gen/PIPELINE.md: a stage table (Stage \| Input \| Output \| Gate \| Approver) plus a Mermaid flowchart, built from every ontology.Process node's Steps. Step names are rendered VERBATIM in the methodology author's own language — Cyrillic is legitimate here: this is generated markdown under docs/gen/, a projection over the domain's own prose, not authored Go source (docs/AUTHORED-SPEC-CONTRACT.md governs authored spec/ code, an unrelated concern). A domain with zero Process nodes gets an honest, valid, non-empty placeholder — never a blank file or a generator error (§Process is an opt-in aspect: "no processes modeled yet" is a normal domain shape, not a defect).  gateOrder is the domain's declared gate_stage_order (loader. ResolveGateStageOrder), threaded through by the caller so this package stays a pure function of its arguments (no filesystem reads of its own) — it feeds ONLY renderPipelineLiveState (task #331, R4-process-why): a generated "Live state" section rendered from typed carriers (gate_signoffs, conflict lifecycle), so a domain's authored Process.Why prose can stay durable rationale without also carrying a point-in-time status snapshot that inevitably goes stale (nothing regenerates prose). nil is the honest no-op — a domain with no declared gate_stage_order and no Conflicts renders byte-identically to before this parameter existed. PipelineMDHasContent reports whether PIPELINE.md carries real domain content — i.e. whether the graph has at least one Process node (§Process is opt-in: a domain with zero Process nodes has no stage pipeline to render). When false, genSpec withholds PIPELINE.md from the docs/gen/ write set entirely (the same conditional-write pattern DECISIONS.md/ENTITIES.md already use), because a young domain with no Process nodes has nothing to show but the "no processes modeled yet" template.

## `internal/generator/traceability.go`

пакет `generator`

**Функции:**

- `func BuildTraceability(g *ontology.Graph) string`
- `func TraceabilityMDHasContent(g *ontology.Graph) bool`
  BuildTraceability renders docs/gen/TRACEABILITY.md: for every requirement carrying a non-empty implemented_by or verified_by, a row naming the requirement, its implemented_by (file:symbol) entries, its verified_by (file:test) entries, and each entry's resolution status (resolves / orphaned) against gate.SpecRootForGraph(g) -- the same self-hosting-aware root internal/invariants/authored_links.go resolves against, so an engine-facing requirement (g.SelfHosting) resolves its "internal/ontology/lifecycle.go:Lifecycle"-shaped entries against the engine repository root, and an ordinary domain resolves its "spec/model/risk.go:NewRisk"-shaped entries against its own domainDir.  Requirements with NEITHER field populated are listed separately, split by SETTLED+ENFORCED-via-enforced_by (engine-enforced) vs everything else (prose/roadmap-debt with no code carrier yet) -- so the doc is an honest full partition of the roster, not just a spotlight on the authored-linked minority.  Scenario column: every verified_by entry additionally reports whether it carries a hotamspec-recorder scenario -- CHEAPLY, via gate.ResolveSpecTest's AST-only HasScenario detection (a `hotamspec.NewScenario(...)` call in the test body), which BuildTraceability already gets for free from the SAME resolveTraceabilityLinks call this function always made -- so `gen-spec` gains this column at ZERO extra cost, no `go test` execution. This is the ONLY scenario signal this document ever renders: BuildTraceability is a pure function of the graph plus a read-only AST scan, byte-identical on every `gen-spec` run regardless of mode. The REAL, executed narrative and pass/fail state lives in docs/gen/SPEC.md (rendered only by `hotam gen-spec --spec`, whose freshness is separately enforced by check_spec_md_current) -- this document never overlays that real outcome, so it stays mode-independent (a routine `hotam land` regeneration always calls this function the same way SPEC.md's --spec run does, and both must produce the identical committed bytes). TraceabilityMDHasContent reports whether TRACEABILITY.md carries real domain content — i.e. whether the graph is non-empty (task #364: withheld entirely from the docs/gen/ write set when the domain has zero axes/ stakeholders/requirements/conflicts/assumptions/operators/processes/goals/ entity_types/entities, mirroring the conditional-write pattern DECISIONS.md/ENTITIES.md/TENSIONS.md/PIPELINE.md/MODELS.md already use). A genuinely empty domain has nothing to render but the EmptyNotice placeholder BuildTraceability already falls back to (g.IsEmpty()) — so a fresh, unmodeled domain now produces ZERO files under docs/gen/, not a directory full of calm-but-empty placeholders.

## `internal/graphfacts/facts.go`

пакет `graphfacts`

### `GateTally` (struct)

GateTally is a live SIGNED/DEFERRED count pair for one gate stage.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Signed` | `int` |  |  |
| `Deferred` | `int` |  |  |

### `UnknownPredicateError` (struct)

UnknownPredicateError reports an unrecognized predicate value passed to a tally function (an unknown lifecycle_class, status, or enforcement) — the fail-closed signal internal/invariants' evalOrientationAssert turns into a violation naming the offending FAQ entry, rather than a tally silently returning zero for a typo.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `string` |  |  |
| `Value` | `string` |  |  |

**Методы:**

- `func (e *UnknownPredicateError) Error() string`

**Функции:**

- `func CohortCount(g *ontology.Graph, member func(r ontology.Requirement)) int`
  CohortCount returns the count of Requirements in g for which member(r) is true — a trivial counted filter, extracted here (rather than inlined at each call site) so a "which requirements count toward a declared cohort" predicate has exactly ONE implementation, matching this package's own established "extracted so divergent reimplementations can't creep" discipline (see this file's package doc comment, and lastSignoffAtStage's doc comment for the identical rationale applied to the gate-tally dedup rule).
- `func ConflictLifecycleTally(g *ontology.Graph, class string) (count, total int, err error)`
  ConflictLifecycleTally returns the live count of g.Conflicts whose lifecycle_class predicate matches class ("DECIDED", "HELD", or "UNRESOLVED" — mirroring ontology.Conflict.IsDecided/IsHeld/IsUnresolved), plus total = len(g.Conflicts). An unrecognized class returns (0, total, err) — a fail-closed signal for the caller (internal/invariants' evalOrientationAssert) to surface as a violation rather than silently tallying zero for a typo'd class name.
- `func GateFrontier(g *ontology.Graph, order []string) (stage string, t GateTally, ok bool)`
  GateFrontier returns the FRONTIER gate stage — the furthest stage (by position in order) any Requirement in g has recorded a GateSignoff for — plus that stage's live SIGNED/DEFERRED tally. ok is false when no Requirement carries any GateSignoff whose Stage is known to order (order itself empty/nil, or no GateSignoff matches any declared stage), mirroring the honest no-op every sibling gate-aware reader in this codebase already establishes for "this domain has no staged-gate methodology, or has never recorded a single matching GateSignoff yet."
- `func GateSignoffTally(g *ontology.Graph, order []string, stage, run string) GateTally`
  GateSignoffTally returns the live SIGNED/DEFERRED tally for stage, counting each Requirement in g AT MOST ONCE (its LAST recorded GateSignoff.State at that stage — see lastSignoffAtStage's doc comment for the dedup rule and why it matters). order is the domain's declared gate_stage_order (loader.ResolveGateStageOrder) — a stage name not present in order is simply never matched by any Requirement's GateSignoff.Stage, so it tallies (0, 0), the honest empty result for an unknown/undeclared stage.  run, when non-empty, restricts the tally to GateSignoffs whose PipelineRun exactly equals run — see lastSignoffAtStage's doc comment. An empty run tallies across ALL pipeline runs, the exact pre-existing behavior every call site predating task #330's multi-run guard relies on (internal/generator/claudemd.go's DOMAIN-MAP renderer and internal/generator/pipeline.go's Live-state renderer both pass "" here, unchanged).
- `func PipelineRunsAtStage(g *ontology.Graph, order []string, stage string) []string`
  PipelineRunsAtStage returns the distinct GateSignoff.PipelineRun values among every Requirement in g whose GateSignoff.Stage equals stage (Stage need not be known to order — this reader answers "which runs touched this stage name at all", the raw signal the multi-run ambiguity guard in internal/invariants/orientation_faq_assert.go needs BEFORE it can even decide whether order/stage validation is the relevant failure). Results are sorted for deterministic, reproducible output (gen-spec/violation output must never depend on map iteration order). An empty/nil order does not affect this reader — it scans every GateSignoff on every Requirement directly by Stage string match, independent of any declared stage vocabulary.
- `func RequirementStatusTally(g *ontology.Graph, status, enforcement string) (count, total int, err error)`
  RequirementStatusTally returns the live count of g.Requirements matching BOTH status (one of ontology.StatusDRAFT/StatusSETTLED/StatusREJECTED, or the ontology.StatusOPENPrefix family checked via IsOpen — see below) and, when enforcement is non-empty, the requirement's Enforcement level (one of ontology.EnforcementPROSE/STRUCTURAL/ENFORCED) — plus total = len(g.Requirements). An empty enforcement means "match on status alone, any enforcement level." An unrecognized status or enforcement value returns (0, total, err) — fail-closed, mirroring ConflictLifecycleTally's identical contract.  status == ontology.StatusOPENPrefix ("OPEN") matches via r.IsOpen() (prefix match, since OPEN carries suffixed variants like "OPEN_BLOCKED" in this graph's vocabulary) rather than an exact string comparison, the same distinction ontology.Requirement.IsOpen() itself already draws.

## `internal/invariants/all_violations.go`

пакет `invariants`

**Функции:**

- `func AllViolations(g *ontology.Graph) []Violation`
  AllViolations runs every registered, non-delegator, in-scope invariant against g and returns the union of every violation found — the full, unfiltered signal internal/diagnose, `hotam all-violations`, and `hotam status` all report staleness debt (including ComparesOnDiskProjection checks like check_spec_md_current/check_domain_claude_md_current) through.  Two phases: ordinary checks (Invariant.Check, unchanged shape) run first, fanned out in parallel exactly as before; POST-PROCESS checks (Invariant.PostProcessCheck non-nil — see that field's doc comment) run second, strictly after phase 1 completes, each receiving phase 1's full violation list as an argument. This ordering is what lets check_domain_claude_md_current render a byte-fresh CLAUDE.md (which embeds the SAME violation set phase 1 just computed, for its LIVE-STATE/ DOMAIN-MAP pulse lines) without ever calling back into AllViolations for the same graph.
- `func AllViolationsAsOf(g *ontology.Graph, today string) []Violation`
  AllViolationsAsOf is AllViolations with an EXPLICIT as-of date threaded into the post-process phase: every PostProcessCheckAsOf-aware check renders its on-disk projection AS OF the given date instead of the real wall clock. Its one caller class is the post-write invariant check in cmd/hotam's land/sync-self/sync-domain: those commands generate their docs with their own --today flag, so the crystal comparison must use the SAME date or a pinned past --today would report the just-written (correct) file as stale whenever date-dependent lines (freshness/overdue pulse signals) differ between --today and the real date. Ordinary callers (`hotam all-violations`, status, diagnose) keep using AllViolations and the real date, unchanged.
- `func AllViolationsExcludingDiskProjection(g *ontology.Graph) []Violation`
  AllViolationsExcludingDiskProjection runs every registered invariant EXCEPT those marked ComparesOnDiskProjection: true (see that field's doc comment) — the same filtered candidate set AllViolationsForProposalGate uses, under a name that does not imply "only for the proposal gate".  SECOND CALLER (the reason this was pulled out of AllViolationsForProposalGate as its own function rather than left as a proposal-gate-only implementation detail): internal/diagnose's DiagnoseSignalsExcludingDiskProjection, in turn used by internal/generator's domainPulse for every SIBLING domain's pulse line in a DOMAIN-MAP block render. A sibling's one-line pulse summary has never depended on check_spec_md_current/check_domain_claude_md_current firing — those are byte-comparison staleness checks against generated files, never a signal a human would expect to see surfacing as a domain's top-action headline. Calling plain AllViolations there instead would (and, before this fix, DID) create real mutual recursion: rendering domain A's DOMAIN-MAP block computes sibling domain B's violations via AllViolations(B), which — because check_domain_claude_md_current is registered unconditionally for every graph — runs B's OWN check_domain_claude_md_current, which renders B's OWN DOMAIN-MAP block, which lists ITS siblings (including A, freshly reloaded from disk as a distinct graph pointer), computing AllViolations(A) again, and so on — confirmed in practice via a captured goroutine stack trace showing exactly this chain, observed as `hotam gen-spec --claude-md` hanging 20+ minutes against a real two-domain project (hotam-spec-self / hotam-dev) before this fix. Excluding both ComparesOnDiskProjection checks from the SIBLING-pulse computation breaks the cycle at its source: a sibling's AllViolations-equivalent pass can no longer re-enter RenderClaudeMDFromTemplateWithViolations for anything. The ACTIVE domain's own precise LIVE-STATE signal set is unaffected — check_domain_claude_md_current supplies it directly via ViolationsOverride (internal/generator/claudemd.go), never through this filtered fallback path.
- `func AllViolationsForProposalGate(g *ontology.Graph) []Violation`
  AllViolationsForProposalGate is the SAME two-phase run as AllViolations, additionally excluding every ComparesOnDiskProjection check from BOTH phases. It exists for exactly one caller: internal/proposal/apply.go's applyToGraph, which uses a pre/post-mutation violation DIFF to decide whether a proposal is safe to write — a comparison ComparesOnDiskProjection checks cannot meaningfully participate in (see that field's own doc comment for why: the "after" graph is in-memory only, never regenerated through `hotam gen-spec`, so a committed SPEC.md/CLAUDE.md is guaranteed to disagree with a fresh render immediately after any substantive mutation — not a real signal). Every OTHER invariant (the structural floor) still runs and still gates the proposal exactly as before; this filter narrows nothing else. AllViolations itself is UNCHANGED and continues to report ComparesOnDiskProjection staleness for every other caller (`all-violations`, `status`, internal/diagnose) — see ComparesOnDiskProjection's doc comment.  This is now a thin wrapper over AllViolationsExcludingDiskProjection, which generalizes the same filter for a second, independent caller (see that function's own doc comment) — the proposal-gate NAME is kept as the public entry point internal/proposal already imports, unchanged.
- `func PriorToPostProcessViolations(g *ontology.Graph) []Violation`
  PriorToPostProcessViolations returns EXACTLY the violation set check_domain_claude_md_current's own PostProcessCheck receives as priorViolations inside a real AllViolations(g) run — i.e. runViolations' phase 1 (every ordinary, Check-based invariant, in-scope for g), computed standalone rather than as a side effect of a full AllViolations call.  WHY THIS EXISTS (a real, found-in-practice bug, not speculative): a naive caller wanting to render a fresh CLAUDE.md "the same way check_domain_claude_md_current will compare it" might reach for plain AllViolations(g) — but that returns MORE than what the check's own priorViolations argument actually contains, because AllViolations' return value additionally includes phase 2's own output (every PostProcessCheck's violations, including check_domain_claude_md_current's OWN verdict about the file that is ABOUT TO BE OVERWRITTEN by this very render). Using that larger set to render the file being written creates a structural, permanent mismatch: cmd/hotam/gen_spec.go's genSpec used to call plain AllViolations(g) for its own activeViolations (fed via ViolationsOverride into the crystal render), while check_domain_claude_md_current itself only ever sees the SMALLER phase-1-only set — so a freshly-written, genuinely-correct CLAUDE.md would STILL fail check_domain_claude_md_current on the very next all-violations run, forever, because the two sides of the comparison were fed different violation counts by construction (observed directly: a real gen-spec run against hotam-spec-self produced a DOMAIN-MAP "open actions" count reflecting invariants.AllViolations(g)'s full 2-violation result, while check_domain_claude_md_current's own priorViolations argument in the SAME logical run only ever contains 1). genSpec now calls THIS function instead, for the exact same reason check_domain_claude_md_current itself must use phase 1 — see Invariant.PostProcessCheck's doc comment.
- `func RatchetViolations(g *ontology.Graph, today string) []Violation`
  RatchetViolations runs only the one-way-door checks (`*_ratchet`).
- `func Undecided(vs []Violation) error`
  Undecided is an error when vs says that the checks reached no verdict on the graph. Such a list holds no violation of the graph and proves the absence of none, so nothing may be written on the strength of it.

## `internal/invariants/authored_links.go`

пакет `invariants`

**Функции:**

- `func HonoredSkipWarnings(g *ontology.Graph) []Violation`
  HonoredSkipWarnings reports every verified_by entry whose RunVerifiedByTest call was honored-Skipped (the recursion guard fired: this process is already nested inside a `go test` subprocess RunVerifiedByTest itself spawned -- see gate.recursionGuardEnv's doc comment) as a NON-BLOCKING advisory Violation-shaped warning, never as a blocking violation -- checkVerifiedByTestPasses (the actual gate) deliberately does NOT report a Skipped entry as a violation, because "unproven at this nesting level" is not the same claim as "proven false", and the outer, non-nested process that set the guard is the one that actually proves it.  Exists because a Skipped result used to be COMPLETELY SILENT at the all-violations level (@fh's "honored-skip must not be silent" re-review, NEW-1 second half): a clean "0 violations -- graph clean" run looked byte-identical whether every verified_by entry was actually proven, or some were silently deferred to an outer process that may or may not exist. Callers (cmd/hotam's all-violations, in its non-blocking ADVISORY section alongside diagnose.ReflectOrphanEntityType) surface this list to the operator so a skip is always visible, never indistinguishable from a real proof. In normal top-level `hotam` operation this list is always empty (cmd/hotam's main() unconditionally clears the inherited guard env before any subcommand runs -- see gate.ClearInheritedRecursionGuard), so a non-empty result here is itself diagnostic: something set the guard env in THIS process's own environment before all-violations began, which is only expected for a genuine nested `go test` child, never a top-level CLI invocation.

## `internal/invariants/authored_prose_snapshot.go`

пакет `invariants`

**Функции:**

- `func AuthoredProseSnapshotWarnings(g *ontology.Graph) []Violation`
  checkAuthoredProseSnapshot fires (per the design's two independent conditions, either sufficient on its own) when a Process.Why, Step.Why, or manifest.json goals/charter text:  	(a) contains a snapshotMarkerPhrases entry AND an ISO date 	    (isoDatePattern) ANYWHERE in the same text (co-occurrence in the 	    same field, not necessarily the same sentence — simpler to implement 	    correctly, per the design consult), OR 	(b) contains a tallyPattern match AND any stage token from the domain's 	    OWN declared gate_stage_order (loader.ResolveGateStageOrder) 	    anywhere in the same text.  (b) is scoped to the domain's OWN declared stage vocabulary (never a hardcoded "P-G" family) — the engine does not know or care what a "gate" is for any particular domain's methodology (the same boundary checkGateSignoffMonotonic already draws), so a domain that has not declared gate_stage_order simply never fires condition (b) at all (an honest no-op, not a false negative — there is no domain-declared stage vocabulary to check a tally against).  Honest no-op when g.DomainDir == "" (an in-memory fixture graph built without loader.LoadGraph) for condition (b)'s stage-token lookup, AND for the manifest goals/charter scan entirely (there is no manifest.json to read without a DomainDir) — mirrors checkGateSignoffMonotonic's identical guard; condition (a) over Process.Why/Step.Why does not depend on DomainDir and still evaluates for such graphs.  AuthoredProseSnapshotWarnings is the exported entry point cmd/hotam's printAdvisorySection (all_violations.go) calls directly by name — mirrors HonoredSkipWarnings' identical exported-wrapper shape, since this check is never registered into the All registry (see this file's package doc comment for why).

## `internal/invariants/baseline.go`

пакет `invariants`

### `Baseline` (type)

Baseline is the violations a graph showed before a write: check+id to the messages reported under it.

**Методы:**

- `func (b Baseline) Carries(v Violation) bool`
  Carries reports whether v is debt the baseline already showed: same check and id, and a message saying nothing the old one did not. A second breakage under an old key is new; a partly repaired list is not.

**Функции:**

- `func NewBaseline(vs []Violation) (Baseline, error)`
  NewBaseline fails when the checks reached no verdict: there is then nothing to tell a new violation from an old one by.

## `internal/invariants/conformance_audit.go`

пакет `invariants`

**Функции:**

- `func ConformanceAuditRequired(g *ontology.Graph) bool`
  ConformanceAuditRequired reports whether an explicit rule/case or conformance-owned field activates check_conformance_audit.

## `internal/invariants/language_bundle.go`

пакет `invariants`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/invariants/orientation_faq_assert.go`

пакет `invariants`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/localization/atoms.go`

пакет `localization`

### `Catalog` (struct)

Catalog — служебный текст и язык, на котором он нужен.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Language` | `string` |  |  |
| `Template` | `string` |  |  |

**Методы:**

- `func (c Catalog) Supported() bool`
  Служебный текст есть на английском, в том числе когда язык не назван, и на каждом языке с каталогом not: На языке без каталога служебного текста нет
- `func (c Catalog) Translated() bool`
  Служебный текст можно написать на английском, языке его источника, и на языке, где есть его авторский перевод not: Текст без авторского перевода отвергается и никогда не заменяется английским
- `func (c Catalog) hasTranslation() bool`
- `func (c Catalog) isSource() bool`

**Функции:**

- `func MissingSubject(language string) Catalog`
  MissingSubject returns a Catalog whose language has no authored catalog, for negative-path atoms and tests.

## `internal/mirror/acceptance.go`

пакет `mirror`

**Функции:**

- `func AcceptedPair(gs ontology.GateSignoff) string`
  AcceptedPair returns the pair hash an acceptance names in its evidence, or "" when it names none: such an acceptance cannot be checked against the current pair and reads as changed since.
- `func LatestAcceptance(r ontology.Requirement) *ontology.GateSignoff`
  LatestAcceptance returns the last gate_signoffs entry of r at the acceptance stage, or nil when nobody has accepted or declined r.
- `func OldAcceptance(gs ontology.GateSignoff) bool`
  OldAcceptance reports an acceptance that names a pair of an older fingerprint.

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `PairEvidencePrefix` |  | `"mirror-pair:v2:"` | PairEvidencePrefix marks the evidence entry of an acceptance that names the pair it was given for: "mirror-pair:v2:\<sha256>" (see PairVersion). |

## `internal/mirror/mirror.go`

пакет `mirror`

### `File` (struct)

File is the on-disk shape of MarksFile.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `SchemaVersion` | `int` | `json:"schema_version"` |  |
| `Marks` | `[]Mark` | `json:"marks"` |  |

### `Mark` (struct)

Mark is one recorded reading of one requirement's pair.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `RequirementID` | `string` | `json:"requirement_id"` |  |
| `PairHash` | `string` | `json:"pair_hash"` |  |
| `Verdict` | `string` | `json:"verdict"` |  |
| `ReviewerKind` | `string` | `json:"reviewer_kind"` |  |
| `Reviewer` | `string` | `json:"reviewer"` |  |
| `Date` | `string` | `json:"date"` |  |
| `Rationale` | `string` | `json:"rationale"` |  |
| `DecisionRef` | `string` | `json:"decision_ref,omitempty"` |  |
| `PairVersion` | `int` | `json:"pair_version,omitempty"` |  |

**Методы:**

- `func (m Mark) OldFingerprint() bool`
  OldFingerprint reports a mark recorded before the current PairVersion.

### `Part` (struct)

Part is one fingerprinted piece of a pair, shown to the reader verbatim.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Label` | `string` |  |  |
| `Ref` | `string` |  |  |
| `Text` | `string` |  |  |
| `hashRef` | `string` |  |  |
| `hashText` | `string` |  |  |

### `Problem` (struct)

Problem is one structural defect in a recorded mark.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `RequirementID` | `string` |  |  |
| `Message` | `string` |  |  |

### `State` (type, value)

State says how a recorded mark relates to the current pair.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `StateNone` | `rules.ReadingAbsent` | StateNone: no mark was ever recorded for the requirement. |
| `StateCurrent` | `rules.ReadingCurrent` | StateCurrent: the latest mark was recorded against the current pair. |
| `StateStale` | `rules.ReadingStale` | StateStale: the pair changed after the latest mark; read it again. |

**Функции:**

- `func Append(domainDir string, m Mark) error`
  Append validates m and adds it after every existing mark (history is never rewritten: a newer mark supersedes an older one by position).
- `func AtomRefs(g *ontology.Graph) map[string]bool`
  AtomRefs is every implemented_by ref of a requirement that is not rejected: the methods that stand as atoms, each with its own phrase and pair.
- `func ClaimOf(r ontology.Requirement) string`
  ClaimOf is the text a reading of r covers: its claim, in every language of a domain that has several.
- `func Latest(marks []Mark, id string) *Mark`
  Latest returns the most recently recorded mark for id, or nil.
- `func Load(domainDir string) ([]Mark, error)`
  Load reads the mark store of domainDir; a missing file is no marks.
- `func Pair(specRoot, claim string, implementedBy, verifiedBy []string, atomRefs map[string]bool) (string, []Part, error)`
  Pair fingerprints a requirement's claim together with the code of every implemented_by symbol, every helper that code calls (the package functions and non-atom methods it reaches, gate.HelperRefs), every verified_by symbol, and every other declaration of the module that the implemented_by functions or the verified_by tests depend on — consts, tables, types, further functions (gate.ReachedDecls; test-only ones are labelled "test_decl"). Code is hashed as tokens, so comments and layout do not count. A type-only entry has no function body to fingerprint; it is shown as such and contributes only its reference, which is the honest limit of the fingerprint. atomRefs are the refs that stand as atoms (AtomRefs of the graph): the helper walk stops there and nowhere else.
- `func StateOf(marks []Mark, id, currentHash string) (State, *Mark)`
  StateOf reports how the latest mark for id relates to currentHash.
- `func Validate(marks []Mark) []Problem`
  Validate checks only the SHAPE of marks, never the meaning of a rationale.

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `MarksFile` |  | `"docs/reviews/mirror-marks.json"` | MarksFile is the append-only mark store, relative to a domain directory. |
| `SchemaVersion` |  | `1` | SchemaVersion is the only mark-file schema this package reads and writes. |
| `PairVersion` |  | `2` | PairVersion is the fingerprint's version. 2 added the declarations an atom reaches and hashes code as tokens. A reading of an older version never matches, so it reads STALE. |
| `OldFingerprintNote` |  | `"recorded with an older pair fingerprint, which did not cover constants, tables and types"` | OldFingerprintNote says why such a reading or acceptance no longer holds. |

## `internal/mirror/survey.go`

пакет `mirror`

### `Question` (struct)

Question is one requirement the survey cannot leave to the agent alone.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `RequirementID` | `string` | `json:"requirement_id"` |  |
| `Verdict` | `string` | `json:"verdict,omitempty"` | Verdict is the latest reading's verdict; empty for an unreadable pair. |
| `Note` | `string` | `json:"note"` | Note is the reading's rationale, or why the pair cannot be read. |

### `Survey` (struct)

Survey says where reading is owed in a domain: the atoms whose phrase and code nobody has read, the readings whose pair changed since, and the current readings that found the phrase and the code apart. It is computed live from the authored source and the mark store, outside the deterministic diagnosis and the generated documents; the engine still records no verdict.  The unit of reading is the requirement. In an atom domain a requirement is one atom with its own pair, so a reading is a reading of that atom; the pair stops at every other atom (AtomRefs), so editing one atom never makes the reading of another stale unless they share a helper or a test.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Atoms` | `int` | `json:"atoms"` | Atoms counts the requirements whose implemented_by names an atom: a documented method with no parameters and one result. |
| `Current` | `int` | `json:"current"` | Current counts the requirements whose latest reading is of the current pair and found the phrase and the code to match. |
| `Unread` | `[]string` | `json:"unread"` | Unread lists the atoms with no recorded reading. |
| `Stale` | `[]string` | `json:"stale"` | Stale lists the requirements whose pair changed after their latest reading: atoms, and any other requirement someone has read. |
| `Questions` | `[]Question` | `json:"questions"` | Questions lists the current readings whose verdict is not "matches": the reader found the phrase and the code apart (mismatch, partial) or could not judge. Each is a question for the analyst, never a quiet edit of the phrase or the code. |
| `Unreadable` | `[]Question` | `json:"unreadable"` | Unreadable lists the requirements whose pair cannot be fingerprinted. |
| `Accepting` | `bool` | `json:"accepting"` | Accepting is true once anyone has accepted a rule of this domain (a gate_signoffs entry at the acceptance stage). Until then acceptance is not asked of the domain and Unaccepted stays empty: a domain with no analyst sees no acceptance lines. |
| `Accepted` | `int` | `json:"accepted"` | Accepted counts the requirements whose latest acceptance is SIGNED for the current pair. |
| `Unaccepted` | `[]string` | `json:"unaccepted"` | Unaccepted lists, once the domain is Accepting, the atoms nobody has accepted (or whose latest acceptance entry is not SIGNED). |
| `AcceptedChanged` | `[]string` | `json:"accepted_changed"` | AcceptedChanged lists the requirements whose latest acceptance was given for another pair: the phrase, the code or the examples changed after the person accepted. Each is shown to them again. |
| `OldFingerprint` | `[]string` | `json:"old_fingerprint,omitempty"` | OldFingerprint lists the ids of Stale and AcceptedChanged that are there because the record predates the current PairVersion. |

**Методы:**

- `func (s Survey) AcceptanceOwed() bool`
  AcceptanceOwed reports whether a rule waits for acceptance or for being accepted again.
- `func (s Survey) Owed() bool`
  Owed reports whether anything is left to read or to ask.

**Функции:**

- `func Take(g *ontology.Graph, marks []Mark) Survey`
  Take surveys g against marks. Requirements are visited in id order; a REJECTED requirement owes no reading.

## `internal/ontology/conflict.go`

пакет `ontology`

### `Conflict` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Axis` | `string` | `json:"axis"` |  |
| `Context` | `string` | `json:"context"` |  |
| `Members` | `[]string` | `json:"members"` |  |
| `Resolver` | `string` | `json:"resolver"` |  |
| `Lifecycle` | `string` | `json:"lifecycle"` |  |
| `SharedAssumption` | `*string` | `json:"shared_assumption"` |  |
| `Derived` | `[]string` | `json:"derived"` |  |
| `RevisitMarker` | `string` | `json:"revisit_marker"` |  |
| `DecidedBy` | `string` | `json:"decided_by"` |  |
| `Variants` | `[]Variant` | `json:"variants"` |  |
| `Signoff` | `*Signoff` | `json:"signoff"` |  |
| `CreatedAt` | `string` | `json:"created_at"` |  |
| `DecidedAt` | `string` | `json:"decided_at"` |  |
| `DeclOrder` | `int` | `json:"decl_order"` |  |
| `SourceRefs` | `[]string` | `json:"source_refs,omitempty"` | SourceRefs lists supporting provenance references for this conflict (a doc path, a ticket id, a decision record, ...) -- the same free-form, unresolved-by-invariant shape Requirement.SourceRefs already establishes (internal/ontology/requirement.go): no check_* validates these entries resolve to anything real, mirroring Requirement's own precedent rather than inventing a stricter rule for this node type alone. Purely additive and optional (omitempty) -- a Conflict that predates this field has no source_refs and its JSON is unchanged. |
| `History` | `[]HistoryEntry` | `json:"history,omitempty"` | History keeps every decision the conflict was reopened from: its lifecycle, its sides and its signoff. Written by the transition, never by a proposal. |

**Методы:**

- `func (c Conflict) IsDecided() bool`
- `func (c Conflict) IsHeld() bool`
- `func (c Conflict) IsSigned() bool`
  IsSigned reports whether a person's decision stands on c: decided, parked or held.
- `func (c Conflict) IsUnresolved() bool`

### `Variant` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Behavior` | `string` | `json:"behavior"` |  |
| `Implies` | `string` | `json:"implies"` |  |
| `Costs` | `string` | `json:"costs"` |  |

**Функции:**

- `func ConflictIdentity(axis, context string) string`

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `ConflictDETECTED` |  | `"DETECTED"` |  |
| `ConflictACKNOWLEDGED` |  | `"ACKNOWLEDGED"` |  |
| `ConflictDECIDEDPrefix` |  | `"DECIDED"` |  |
| `ConflictREVISITPrefix` |  | `"REVISIT_WHEN"` |  |
| `ConflictHELDPrefix` |  | `"HELD"` |  |

## `internal/ontology/lifecycle.go`

пакет `ontology`

### `Lifecycle` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Slug` | `string` | `json:"slug"` |  |
| `States` | `[]State` | `json:"states"` |  |
| `Transitions` | `[]Transition` | `json:"transitions"` |  |
| `Cyclic` | `bool` | `json:"cyclic"` |  |
| `PrefixStates` | `[]string` | `json:"prefix_states"` |  |

**Методы:**

- `func (l Lifecycle) CanTransition(fromState, toState string) bool`
- `func (l Lifecycle) Initial() (State, error)`
- `func (l Lifecycle) Matches(value string) (State, bool)`
- `func (l Lifecycle) StateNames() map[string]struct{}`
- `func (l Lifecycle) TransitionFor(fromState, event string) (Transition, bool)`
  TransitionFor is the first declared transition of an event in a state. Where guards tell several apart, the caller has to read Transitions itself.
- `func (l Lifecycle) prefixSet() map[string]struct{}`

### `State` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Name` | `string` | `json:"name"` |  |
| `Kind` | `string` | `json:"kind"` |  |
| `Why` | `string` | `json:"why"` |  |

**Методы:**

- `func (s State) IsInitial() bool`
- `func (s State) IsTerminal() bool`

### `Transition` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Src` | `string` | `json:"src"` |  |
| `Dst` | `string` | `json:"dst"` |  |
| `Event` | `string` | `json:"event"` |  |
| `Guard` | `string` | `json:"guard"` |  |
| `GuardAssumption` | `*string` | `json:"guard_assumption"` |  |
| `Why` | `string` | `json:"why"` |  |

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `StateKindInitial` |  | `"initial"` |  |
| `StateKindNormal` |  | `"normal"` |  |
| `StateKindTerminal` |  | `"terminal"` |  |
| `StateKindQuiescent` |  | `"quiescent"` |  |

## `internal/ontology/requirement.go`

пакет `ontology`

### `HistoryEntry` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `At` | `string` | `json:"at"` |  |
| `Summary` | `string` | `json:"summary"` |  |
| `DecidedBy` | `string` | `json:"decided_by"` |  |
| `Signoff` | `*Signoff` | `json:"signoff,omitempty"` | Signoff, when non-nil, carries the typed provenance (decided_by + date + verbatim + instrument; chosen_variant is Conflict-variant-only and MUST stay empty here — see ProposedRequirement/ProposedAssumptionRewrite validate() in internal/proposal) for a real human decision this History entry records. Purely additive and optional (omitempty) — the same zero-migration pattern BlockedOn/ImplementedBy/VerifiedBy/GateSignoffs already use on Requirement: every History entry landed before task #335 has no signoff field at all and round-trips byte-identically. This type is SHARED across Requirement/Assumption/Axis/EntityType/Process History, so the field is available to every one of those node kinds, not just Requirement. |

### `Relation` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `string` | `json:"kind"` |  |
| `Target` | `string` | `json:"target"` |  |

### `Requirement` (struct)

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Claim` | `string` | `json:"claim"` |  |
| `ClaimTexts` | `LocalizedText` | `json:"claim_texts,omitempty"` | ClaimTexts stores explicit authored wording by language; missing entries are never substituted, and Claim must equal the declared default text. |
| `Owner` | `string` | `json:"owner"` |  |
| `Status` | `string` | `json:"status"` |  |
| `Why` | `string` | `json:"why"` |  |
| `Assumptions` | `[]string` | `json:"assumptions"` |  |
| `Relations` | `[]Relation` | `json:"relations"` |  |
| `Enforcement` | `string` | `json:"enforcement"` |  |
| `EnforcedBy` | `[]string` | `json:"enforced_by"` |  |
| `MTag` | `string` | `json:"m_tag"` |  |
| `Enforceability` | `string` | `json:"enforceability"` |  |
| `Summary` | `string` | `json:"summary"` |  |
| `CreatedAt` | `string` | `json:"created_at"` |  |
| `SettledAt` | `string` | `json:"settled_at"` |  |
| `LastReviewedAt` | `string` | `json:"last_reviewed_at"` |  |
| `ReviewAfter` | `string` | `json:"review_after"` |  |
| `Evidence` | `[]string` | `json:"evidence"` | Evidence is a RETIRED, superseded surface (task #342, R5-generate- dont-lint inventory consult, resolver decision 2026-07-24): a legacy free-text run-transcript/rationale-pointer field, almost universally empty across the real graph. The mechanical proof it once informally carried now lives entirely in typed carriers — EnforcedBy (check_*/ Test* names) and VerifiedBy (file:test refs), backed by check_verified_by_test_passes actually EXECUTING each verified_by test — so a new Evidence entry should NOT be hand-written; if a rationale pointer is genuinely needed, it belongs in Why instead. The field is kept (not removed, not omitempty) only for byte-identical JSON compatibility with already-committed graph.json files: most committed requirements already declare an explicit "evidence": [], and adding omitempty would silently drop that key and break the byte- identical round-trip tests (selfspec/merge_test.go) for ~90% of this domain's requirements. Field position is ALSO load-bearing for byte identity (encoding/json marshals in declaration order) — do not move it. |
| `SourceRefs` | `[]string` | `json:"source_refs"` |  |
| `History` | `[]HistoryEntry` | `json:"history"` |  |
| `DeclOrder` | `int` | `json:"decl_order"` |  |
| `BlockedOn` | `string` | `json:"blocked_on,omitempty"` | BlockedOn names the specific not-yet-built feature (a Planned tool from internal/methodology/tools_data.go, or an absent Go package) that prevents a real enforcement test from being written for this requirement TODAY, even though it is otherwise ENFORCEABLE. Empty means "no known blocker — this is real, actionable closeable debt, not feature-blocked roadmap" (see docs/reviews/2026-07-13-c1-roadmap-debt-triage.md, the analytical source for this field's initial backfill). |
| `ImplementedBy` | `[]string` | `json:"implemented_by,omitempty"` | ImplementedBy names WHERE this requirement is embodied in authored domain code, as path-qualified `file:symbol` entries (e.g. "spec/model/risk.go:NewRisk"). Orthogonal to EnforcedBy (which names engine-side check_*/Test* enforcers by bare identifier): ImplementedBy points into the domain's own authored spec/ layer. Purely additive and optional (omitempty) — the same zero-migration pattern BlockedOn used — resolution/verification of these entries is a separate concern (see the authored-spec design). |
| `VerifiedBy` | `[]string` | `json:"verified_by,omitempty"` | VerifiedBy names WHERE this requirement is PROVEN, as path-qualified `file:test` entries (e.g. "spec/tests/risk_test.go:TestNewRisk_RejectsMissingOwner"). The authored-era counterpart of EnforcedBy: EnforcedBy stays for engine-mechanism enforcers (registry check_* names, repo-wide Test* scan); VerifiedBy carries explicit file-qualified authored tests. Purely additive and optional (omitempty) — see the authored-spec design. |
| `GateSignoffs` | `[]GateSignoff` | `json:"gate_signoffs,omitempty"` | GateSignoffs carries this requirement's per-stage gate-passage facts (see GateSignoff in gate_signoff.go) — the single typed carrier for "which staged-gate methodology stages has this requirement passed (or had explicitly deferred), and in which pipeline run." Purely additive and optional (omitempty) — the same zero-migration pattern BlockedOn/ ImplementedBy/VerifiedBy already use — a domain that has no staged-gate methodology (no gate_stage_order in its manifest.json) never populates this field and its JSON output is unchanged. |
| `SourceLinks` | `[]SourceLink` | `json:"source_links,omitempty"` | SourceLinks locate authored clauses backing this requirement. Source identity, version, and hash live once on Graph.SpecificationSources; each link names that source and an anchor: a Markdown heading fragment, a single line (Lx), or a line range (Lx-Ly). |
| `Coverage` | `*CoverageDeclaration` | `json:"coverage,omitempty"` | Coverage records an authored qualification only when coverage is unsupported, unreachable, or unverified. Verified/discrepancy are computed outcomes and must not be authored here. |
| `AtomKind` | `string` | `json:"atom_kind,omitempty"` | AtomKind is empty for legacy value facts and "rule" for an explicitly authored rule atom. Rule semantics are never inferred from test count. |
| `AtomDiscovered` | `bool` | `json:"atom_discovered,omitempty"` | AtomDiscovered is a provenance marker: it is set ONLY by atom discovery (internal/selfspec discoverAtomsFromSnapshot) on requirements derived from executed recorder runs — never authored by hand. Invariants use it (instead of verified_by link-path heuristics) to exempt discovery-derived nodes from the hand-registry bijection. omitempty keeps manual requirements' serialized bytes unchanged. |
| `Cases` | `[]CaseDefinition` | `json:"cases,omitempty"` | Cases may be projected from executed Go test cases; Input/Expected remain independent declared values and are never replaced by SUT actual results. |
| `ClauseLinks` | `[]ClauseLink` | `json:"clause_links,omitempty"` | ClauseLinks bind this atom to declared source-owned clauses and sides. |
| `Strength` | `string` | `json:"strength,omitempty"` | Strength is the optional authored MUST/SHOULD/MAY obligation level. |
| `Applicability` | `*Applicability` | `json:"applicability,omitempty"` | Applicability is nil for universal applicability. |
| `Precedence` | `[]PrecedenceLink` | `json:"precedence,omitempty"` | Precedence declares scoped strict order, not dependency or file order. |
| `Topic` | `string` | `json:"topic,omitempty"` | Topic names the entry of the manifest's topics this requirement is read under; empty means the file of its method (see TopicOf). |

**Методы:**

- `func (r Requirement) IsCloseableDebt() bool`
- `func (r Requirement) IsCloseableDebtNow() bool`
  IsCloseableDebtNow is the actionable subset of closeable debt: a real test could be written for it TODAY if someone did the work (no missing feature blocks it). Mutually exclusive with IsFeatureBlockedDebt; their union equals IsCloseableDebt.
- `func (r Requirement) IsFeatureBlockedDebt() bool`
  IsFeatureBlockedDebt is the honestly-documented roadmap subset of closeable debt: the requirement describes a feature that does not exist yet, so no real enforcement test is possible until the blocking feature is built. See R-speculative-aspects-frozen.
- `func (r Requirement) IsOpen() bool`
- `func (r *Requirement) UnmarshalJSON(data []byte) error`

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `StatusDRAFT` |  | `"DRAFT"` |  |
| `StatusSETTLED` |  | `"SETTLED"` |  |
| `StatusREJECTED` |  | `"REJECTED"` |  |
| `StatusOPENPrefix` |  | `"OPEN"` |  |
| `EnforcementPROSE` |  | `"PROSE"` |  |
| `EnforcementSTRUCTURAL` |  | `"STRUCTURAL"` |  |
| `EnforcementENFORCED` |  | `"ENFORCED"` |  |
| `EnforceabilityENFORCEABLE` |  | `"ENFORCEABLE"` |  |
| `EnforceabilityINHERENTLY_PROSE` |  | `"INHERENTLY_PROSE"` |  |

## `internal/proposal/apply.go`

пакет `proposal`

### `Baseline` (type, value)

Baseline is the invariant violations a graph showed before a write: what the write found and may leave in place, as opposed to what it would add (which the gate refuses).

### `ConflictChecker` (type, value)

ConflictChecker is injected by cmd/hotam so internal/proposal does not import the periphery diagnosis package. It receives the full candidate Requirement, including ID and authored links, and returns a non-nil error only when an explicit unresolved Conflict carrier covers the candidate and another member.

### `ProvenanceChecker` (type, value)

ProvenanceChecker is injected by the caller (cmd/hotam) so ApplyBatch can enforce the opt-in provenance gate (require_provenance in manifest.json — see internal/loader.ResolveRequireProvenance and cmd/hotam/provenance_gate.go) on the batch path with the SAME logic the single-file path (cmd/hotam's provenanceGate) runs, closing the class of "single-file protected, batch bypassed" gap task #155 closed for ConflictChecker. It is called for each ProposedRequirement BEFORE applyToGraph mutates g, against the ROLLING in-memory graph (so it reflects proposals already applied earlier in the same batch), and returns a non-nil, ready-to-surface error naming the missing provenance field(s), or nil if the requirement's simulated post-merge result satisfies the gate (or the gate is not opted into for this domain). checkProvenance may be nil, in which case no provenance checking is performed (used by callers/tests that don't need the gate).

**Функции:**

- `func Apply(graphPath string, today string, p Proposal) error`
- `func ApplyBatch(graphPath string, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) error`
  ApplyBatch applies a sequence of proposals to a single graph atomically: it loads the graph once, applies every proposal to the same in-memory graph (each checked against a rolling invariant baseline via applyToGraph — proposal i must not introduce violations relative to the state after proposal i-1, exactly mirroring N sequential Apply calls), and writes the graph to disk exactly once, only if every proposal succeeded. If any proposal fails validation, mutation, or introduces new invariant violations, ApplyBatch returns an error naming the offending proposal and the graph on disk (graph.json + graph.lock) is left untouched.  SEMANTIC-CONFLICT GATE (batch path): for each ProposedRequirement, BEFORE applyToGraph mutates g, ApplyBatch invokes the injected checkConflict against the ROLLING in-memory graph. The caller owns classification and blocks only when an explicit unresolved Conflict carrier names both the candidate ID and another member ID. Lexical markers, token overlap, source links, and relations may produce advisory findings but are not blockers. A refusal returns before WriteGraph/WriteLock, so the entire batch remains atomic. There is no per-item decision override in batch mode; a blocked item must be applied individually with a recorded decision. checkConflict may be nil when the caller does not require this gate.  PROVENANCE GATE (batch path): mirrors the semantic-conflict gate's shape and placement. For each ProposedRequirement, BEFORE applyToGraph mutates g, ApplyBatch invokes the injected checkProvenance (a ProvenanceChecker) against the ROLLING in-memory graph and refuses the ENTIRE batch if it reports a missing-provenance error — same rolling-graph semantics as checkConflict (catches proposals against pre-existing state AND against an earlier item of the same batch). checkProvenance may be nil, in which case no provenance checking is performed.
- `func ApplyBatchWithBaseline(session *gate.ExecutionSession, graphPath string, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) (Baseline, error)`
  ApplyBatchWithBaseline is ApplyBatch that also returns the Baseline of the graph before the first proposal of the batch. The checks run in the command's session, if it has one.
- `func ApplyWithBaseline(session *gate.ExecutionSession, graphPath string, today string, p Proposal, gate, record func(*ontology.Graph)) (Baseline, error)`
  ApplyWithBaseline is Apply that also returns the violations the graph showed before the proposal (its Baseline), so a caller's post-write check can tell what the write introduced from what it found. The checks run in the command's session, if it has one. gate judges the very graph that is then changed; record adds to it what the decision leaves behind. Either may be nil.

## `internal/proposal/mutate.go`

пакет `proposal`

**Функции:**

- `func SimulateRequirementResult(g *ontology.Graph, today string, p ProposedRequirement) (ontology.Requirement, error)`
  SimulateRequirementResult predicts what a ProposedRequirement's target requirement will look like AFTER mutate() applies it, WITHOUT touching g or disk. It exists so a gate can inspect the POST-MERGE field values (what will actually land) rather than the raw incoming proposal — which matters because mutate()'s coalesce* helpers treat an empty field on an UPDATE as "leave the existing value unchanged", not "clear it": naively checking p's raw fields for emptiness would misjudge an UPDATE that omits an already-set field on purpose.  It deep-copies g (cloneGraph), applies the SAME mutate() logic this file already uses for a real apply to the copy, and returns the resulting ontology.Requirement looked up by p.ID. It deliberately skips the invariant-diff/violation-checking machinery applyToGraph wraps around mutate() — callers that need SimulateRequirementResult only need the post-merge field values, not a validity verdict, so running the heavier invariant sweep here would be wasted work.

## `internal/proposal/validate.go`

пакет `proposal`

**Функции:**

- `func Validate(p Proposal) error`
  Validate runs a proposal's own kind-specific validation (the same check internal/proposal.Apply runs internally before mutating a graph), exposed so callers can validate a proposal BEFORE writing it to disk (e.g. `hotam propose`) without duplicating any per-kind rule. It performs no disk I/O and does not mutate any graph.

## `internal/recorder/canon/hotamspec.go`

пакет `hotamspec`

### `Artifact` (struct)

Artifact is the canonical JSON shape written to \<HOTAM_RECORD_DIR>/\<reqID>__\<TestName>.json in record-mode -- one artifact per Scenario instance. Struct fields retain declaration order; the only object maps in typed values have string keys, which encoding/json sorts. Thus identical scenario inputs produce byte-identical JSON.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ReqID` | `string` | `json:"req_id"` |  |
| `Test` | `string` | `json:"test"` |  |
| `Title` | `string` | `json:"title"` |  |
| `TitleIn` | `map[string]string` | `json:"title_in,omitempty"` |  |
| `Steps` | `[]ArtifactStep` | `json:"steps"` |  |
| `Verdict` | `string` | `json:"verdict"` |  |
| `Mode` | `string` | `json:"mode,omitempty"` |  |
| `Case` | `*CaseContext` | `json:"case,omitempty"` |  |
| `CaseInput` | `*TypedValue` | `json:"case_input,omitempty"` |  |
| `CaseExpected` | `*TypedValue` | `json:"case_expected,omitempty"` |  |

### `ArtifactContext` (struct)

ArtifactContext carries explicitly supplied implementation and runtime producer/target/component provenance for an observation.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Implementation` | `string` | `json:"implementation,omitempty"` |  |
| `ImplementationVersion` | `string` | `json:"implementation_version,omitempty"` |  |
| `SpecVersion` | `string` | `json:"spec_version,omitempty"` |  |
| `Profile` | `string` | `json:"profile,omitempty"` |  |
| `Target` | `string` | `json:"target,omitempty"` |  |
| `Operation` | `string` | `json:"operation,omitempty"` |  |
| `Producer` | `string` | `json:"producer,omitempty"` |  |
| `Components` | `[]Component` | `json:"components,omitempty"` |  |

### `ArtifactFact` (struct)

ArtifactFact is one Fact's JSON projection -- Key/Value, in the exact order Step.Values already holds them (call order, per kv's own doc comment: never re-sorted, since Given/Value are ordered slices, not maps).

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Key` | `string` | `json:"k"` |  |
| `Value` | `string` | `json:"v"` |  |

### `ArtifactStep` (struct)

ArtifactStep is one Step's JSON projection. New detail fields are omitted when unused so existing Given/When/Value artifacts retain their shape.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `StepKind` | `json:"kind"` |  |
| `Desc` | `string` | `json:"desc"` |  |
| `Values` | `[]ArtifactFact` | `json:"values,omitempty"` |  |
| `Passed` | `bool` | `json:"passed,omitempty"` |  |
| `Subject` | `string` | `json:"subject,omitempty"` |  |
| `Value` | `string` | `json:"value,omitempty"` |  |
| `Input` | `*string` | `json:"input,omitempty"` |  |
| `Expected` | `*string` | `json:"expected,omitempty"` |  |
| `Observations` | `[]Observation` | `json:"observations,omitempty"` |  |
| `Context` | `*ArtifactContext` | `json:"context,omitempty"` |  |
| `In` | `map[string]string` | `json:"in,omitempty"` |  |
| `Mode` | `string` | `json:"mode,omitempty"` | Mode is "rule" for a supporting example of a rule: its method carries a body. |
| `Exact` | `string` | `json:"exact,omitempty"` | Exact tells apart the values of a fact that read alike, such as [] and [""]: the digest of the typed value, only where the text may hide something. |

### `ByteSpan` (struct)

ByteSpan is a half-open byte range.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Start` | `int` | `json:"start"` |  |
| `End` | `int` | `json:"end"` |  |

**Методы:**

- `func (span *ByteSpan) UnmarshalJSON(data []byte) error`

### `CaseContext` (struct)

CaseContext carries shared case metadata. Test and Input are recorder-derived; Expected optionally supplies an independent oracle shared by property atoms.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `AtomIDs` | `[]string` | `json:"atom_ids,omitempty"` |  |
| `ClauseIDs` | `[]string` | `json:"clause_ids,omitempty"` |  |
| `Profile` | `string` | `json:"profile,omitempty"` |  |
| `Target` | `string` | `json:"target,omitempty"` |  |
| `Fixtures` | `[]FixtureRef` | `json:"fixtures,omitempty"` |  |
| `Conditions` | `[]ConditionEvidence` | `json:"conditions,omitempty"` |  |
| `Sides` | `[]string` | `json:"sides,omitempty"` |  |
| `Selection` | `*SelectionEvidence` | `json:"selection,omitempty"` |  |
| `Expected` | `*TypedValue` | `json:"-"` |  |
| `Operation` | `string` | `json:"operation,omitempty"` |  |
| `Producer` | `string` | `json:"producer,omitempty"` |  |

**Методы:**

- `func (ctx CaseContext) MarshalJSON() ([]byte, error)`

### `Component` (struct)

Component is the local structural mirror of ontology.Component; Measured is explicit even when false, and is never inferred from a declared version.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Role` | `string` | `json:"role"` |  |
| `Version` | `string` | `json:"version,omitempty"` |  |
| `SHA256` | `string` | `json:"sha256,omitempty"` |  |
| `Measured` | `bool` | `json:"measured"` |  |

### `ConditionEvidence` (struct)

ConditionEvidence records a condition actually observed by the producer.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Name` | `string` | `json:"name"` |  |
| `Matched` | `bool` | `json:"matched"` |  |

### `DiagnosticValue` (struct)

DiagnosticValue contains only diagnostic fields supplied by its producer.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Code` | `string` | `json:"code"` |  |
| `Class` | `*string` | `json:"class,omitempty"` |  |
| `Reason` | `*string` | `json:"reason,omitempty"` |  |
| `Line` | `*int` | `json:"line,omitempty"` |  |
| `Span` | `*ByteSpan` | `json:"span,omitempty"` |  |

**Методы:**

- `func (value *DiagnosticValue) UnmarshalJSON(data []byte) error`

### `Evidence` (struct)

Evidence is an executed method result. Holds consumes it without executing the supporting method again.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Subject` | `string` |  |  |
| `Value` | `string` |  |  |
| `Passed` | `bool` |  |  |
| `Observations` | `[]Observation` |  |  |
| `Input` | `string` |  |  |
| `HasInput` | `bool` |  |  |
| `Context` | `*ArtifactContext` |  |  |
| `Case` | `*CaseContext` |  |  |
| `CaseInput` | `*TypedValue` |  |  |
| `CaseExpected` | `*TypedValue` |  |  |
| `hasExpectation` | `bool` |  |  |
| `want` | `bool` |  |  |
| `isOption` | `bool` |  |  |
| `hasContext` | `bool` |  |  |
| `hasCase` | `bool` |  |  |
| `rawInput` | `*TypedValue` |  |  |
| `hasTolerance` | `bool` |  |  |
| `tolerance` | `float64` |  |  |

**Методы:**

- `func (e Evidence) mode() string`
  mode is "rule" for an example of a rule, "" for any other.

### `EvidenceOption` (type, value)

EvidenceOption shares the Evidence carrier so Holds can consume execution evidence and options in one ordered argument list.

### `FixtureRef` (struct)

FixtureRef mirrors the portable shared conformance fixture reference.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` | `json:"id"` |  |
| `Category` | `string` | `json:"category"` |  |
| `Path` | `string` | `json:"path"` |  |
| `Role` | `string` | `json:"role"` |  |
| `SHA256` | `string` | `json:"sha256"` |  |
| `RawBytes` | `bool` | `json:"raw_bytes"` |  |

### `Observation` (struct)

Observation holds the readable projection and optional exact typed payload for one real comparison made during a method execution.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Name` | `string` | `json:"name"` |  |
| `Input` | `string` | `json:"input,omitempty"` |  |
| `Actual` | `string` | `json:"actual"` |  |
| `Expected` | `string` | `json:"expected"` |  |
| `Passed` | `bool` | `json:"passed"` |  |
| `RawInput` | `*TypedValue` | `json:"raw_input,omitempty"` |  |
| `RawActual` | `*TypedValue` | `json:"raw_actual,omitempty"` |  |
| `RawExpected` | `*TypedValue` | `json:"raw_expected,omitempty"` |  |

### `ObservedValue` (struct)

ObservedValue wraps a method's return value together with comparisons made during that same execution. TypedValue is the separate raw schema payload.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Value` | `V` |  |  |
| `Observations` | `[]Observation` |  |  |

**Методы:**

- `func (o ObservedValue[V]) hotamObservation() (any, []Observation)`

### `Option` (type, value)

Option configures NewScenario.

### `Scenario` (struct)

Scenario narrates one verified_by test's proof, in Given/When/Then/Value steps, while asserting through the underlying T exactly as a hand-written test would. Construct with Scenario(t, reqID, title); call Given/When/ Then/Value as the test proceeds.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `t` | `T` |  |  |
| `reqID` | `string` |  |  |
| `title` | `string` |  |  |
| `steps` | `[]Step` |  |  |
| `titleIn` | `map[string]string` |  |  |
| `worded` | `bool` |  |  |
| `defaultWhen` | `string` |  |  |
| `whenDone` | `bool` |  |  |
| `mode` | `string` |  |  |
| `caseContext` | `*CaseContext` |  |  |
| `caseInput` | `*TypedValue` |  |  |
| `caseExpected` | `*TypedValue` |  |  |

**Методы:**

- `func (s *Scenario) Eq(label string, got, want any) bool`
  Eq asserts got == want and records the outcome with the VALUE taken from execution, not from the author's hand: the recorded StepThen's Desc is `label + " " + renderValue(got)`, so the narrated number/string is whatever the code actually produced -- an author cannot write "born 1990" in the text while the code asserts 1987.  EQUALITY RULE (strict on type and on value): after dereferencing non-nil pointers on both sides, got and want must have the SAME dynamic type AND hold the same data (sameData), never merely print alike: []string{""} differs from []string{}. Floats compare by their bits; a struct with unexported fields that writes its own text (time.Time) compares by that text. Functions are equal only when both are nil. So Eq("x", 1, 1.0) FAILS (int vs float64). ERRORS: a want that is a non-nil error also matches any got error that wraps it (errors.Is), so a sentinel matches itself returned with added context; otherwise errors compare by type and Error() text like any value. A nil slice and an empty slice of the same type are equal: both mean "no items". CONVENIENCE FOR CONSTANTS: Go erases "untyped constant" at runtime, so a want whose type is a predeclared default constant type (bool, int, rune/ int32, float64, string) is converted to got's type when got's basic kind is in the same family (bool; any int/uint kind; float32/float64; string) and the conversion is lossless (round-trips; no overflow/truncation). Hence Eq("year", BirthYear(1987), 1987) and Eq("kind", Kind("a"), "a") pass, while int vs float never converts across families. On mismatch it reports via t.Errorf (non-fatal, like Then) including label, both renderings and types. A comparison involving a TypedValue instead uses exact structural identity, so byte payloads, scalar kinds, diagnostic-field presence, and float bits remain distinct without changing ordinary Fact behavior. Prefer Eq for value facts ("blocker_count is 0"), Then for boolean predicates ("sign-off is rejected").
- `func (s *Scenario) Given(desc string, kvPairs ...any)`
  Given records a precondition the scenario starts from. kvPairs is an optional list of alternating keys and values:  	s.Given("a package with one outstanding blocker", "rule_id", "ac-orphan")  An odd-length list fails the test at once instead of dropping the last key.
- `func (s *Scenario) In(language, text string)`
  In words the last step in another language of the domain; before the first step it words the title. A story without In is shown as written; one that uses it for a language must word its title and every step in that language, or its test fails. The default step of WithWhen has no place for In: call When.  	s.When("the customer pays") 	s.In("ru", "покупатель платит")  After Eq give the label only: the value is taken from execution, as in Eq.
- `func (s *Scenario) ReqID() string`
  ReqID returns the requirement anchor this Scenario narrates.
- `func (s *Scenario) Steps() []Step`
  Steps returns the recorded steps in call order -- a defensive copy, so a caller (e.g. a future artifact writer) cannot mutate the Scenario's own internal slice.
- `func (s *Scenario) Then(desc string, cond bool) bool`
  Then asserts cond and records the outcome. A false cond is reported with t.Errorf, not Fatalf, so later steps still report; Then returns cond for a caller that wants to stop.
- `func (s *Scenario) Title() string`
  Title returns the scenario's human-readable title.
- `func (s *Scenario) Value(key string, v any)`
  Value records a bare fact for narration -- an intermediate or final value worth showing in the generated prose -- without itself asserting anything. v is canonically rendered via renderValue at call time (not lazily), so what gets narrated is exactly the value AS OF this call, never re-evaluated later.
- `func (s *Scenario) When(desc string)`
  When names the action under test. It is narrative only: call the real method directly and judge its result in the Then steps that follow.
- `func (s *Scenario) ensureWhen()`
  ensureWhen records the default When (WithWhen) exactly once, immediately before the first Then/Eq/Value step, unless the test already called When explicitly (an explicit When always wins; a later explicit When appends normally). The result is identical to an explicit s.When(desc) call placed there.
- `func (s *Scenario) eq(label string, got, want any) (bool, string, string)`
- `func (s *Scenario) eqWithin(label string, got, want any, tolerance float64) (equal bool, gotS, wantS string, ok bool)`
  eqWithin is eq for WithTolerance: got must be a float, want any number, and they agree when \|got-want\| <= tolerance. ok is false (after Fatalf) when the types do not fit.
- `func (s *Scenario) record()`
  record has the scenario written once its test ends. Its file name is taken now: scenarios are written in the reverse of the order they were started in.
- `func (s *Scenario) requireWholeTranslation(rt recordT)`
  requireWholeTranslation fails a story worded in a language only in part: its page would mix two languages. A story that already failed or was skipped may have stopped halfway and is left alone.
- `func (s *Scenario) writeArtifact(rt recordT, dir, name string)`
  writeArtifact renders s as canonical JSON and writes it to \<dir>/\<reqID>__\<sanitized test name>.json, called from the t.Cleanup NewScenario registers in record-mode. verdict is "pass" unless rt reports the test already Failed() by the time Cleanup runs (t.Failed() reflects every t.Error/t.Errorf/t.Fatal call made during the test, including ones this Scenario's own Then steps made, and any the test's surrounding code made directly) -- so verdict is a DERIVED summary of the same signal go test's own PASS/FAIL line already carries, never a second, independently -trackable notion of success a forged artifact could disagree with go test's real exit code about.  A skipped test proves nothing, whatever it checked before: nothing is written.

### `SelectionEvidence` (struct)

SelectionEvidence records producer-observed matched branches and selection.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Matched` | `[]string` | `json:"matched"` |  |
| `Selected` | `string` | `json:"selected"` |  |

### `Step` (struct)

Step is one recorded moment in a Scenario's narrative -- a Given precondition, the When action, a Then assertion (with its outcome), or a bare Value capture. Exported so the artifact writer and the SPEC.md generator can walk s.Steps() without this package growing a second, parallel serialization path.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `StepKind` |  |  |
| `Desc` | `string` |  |  |
| `Values` | `[]ValueFact` |  | Values is Given/Value's ordered key/value payload -- always in the order the caller passed them (see kv's doc comment for why this is a slice, not a map). Empty for When/Then. |
| `Passed` | `bool` |  | Passed is only meaningful for StepThen: whether the asserted condition held. Zero value (false) for every other Kind. |
| `Subject` | `string` |  |  |
| `Value` | `string` |  |  |
| `Input` | `string` |  |  |
| `HasInput` | `bool` |  |  |
| `Expected` | `string` |  |  |
| `HasExpected` | `bool` |  |  |
| `Observations` | `[]Observation` |  |  |
| `Context` | `*ArtifactContext` |  |  |
| `In` | `map[string]string` |  |  |
| `Mode` | `string` |  |  |
| `Exact` | `string` |  |  |

### `StepKind` (type, value)

StepKind classifies one recorded Step.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `StepGiven` | `"given"` | StepGiven records a precondition: a fact about the world the scenario starts from, with zero or more supporting key/value facts. |
| `StepWhen` | `"when"` | StepWhen records the action under test: the one thing the scenario does that the Then steps judge. |
| `StepThen` | `"then"` | StepThen records an assertion: a claim that must hold, judged via the underlying *testing.T exactly like a hand-written t.Errorf/t.Fatalf would (see Then's doc comment for the pass/fail contract). |
| `StepValue` | `"value"` | StepValue records a bare fact captured for narration (e.g. an intermediate value worth showing in the generated prose) without itself asserting anything. |

### `T` (interface, port)

T is the minimal subset of *testing.T the Scenario needs. Scenario is constructed with a real *testing.T in every real test; this interface exists only so this package's OWN tests can substitute a fake recorder without depending on testing.T's full surface, and so a future non-testing driver (unlikely, but not foreclosed) is not structurally prevented.  recordT is an OPTIONAL extension T may additionally satisfy: a real *testing.T always does (Cleanup/Name/Failed are all part of its real surface), so record-mode (see NewScenario's env-gated Cleanup below) works unconditionally for genuine tests. This package's own fakeT double (hotamspec_test.go) does NOT implement recordT, which is deliberate: this package's own unit tests exercise the Given/When/Then/Value mechanism directly via Steps(), never through the env-gated artifact writer, so they have no need to fake Cleanup/Name/Failed too.

**Методы интерфейса:**

- `Errorf(format string, args ...any)`
- `Fatalf(format string, args ...any)`
- `Helper()`

### `TypedValue` (struct)

TypedValue mirrors the portable observed-value schema. Bytes contains base64 when Kind is "bytes".

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `string` | `json:"kind"` |  |
| `Bool` | `*bool` | `json:"bool,omitempty"` |  |
| `Text` | `*string` | `json:"text,omitempty"` |  |
| `Encoding` | `string` | `json:"encoding,omitempty"` |  |
| `Bytes` | `string` | `json:"bytes,omitempty"` |  |
| `ScalarKind` | `string` | `json:"scalar_kind,omitempty"` |  |
| `Integer` | `string` | `json:"integer,omitempty"` |  |
| `FloatBits` | `string` | `json:"float_bits,omitempty"` |  |
| `Fields` | `map[string]TypedValue` | `json:"fields,omitempty"` |  |
| `Items` | `[]TypedValue` | `json:"items,omitempty"` |  |
| `Diagnostic` | `*DiagnosticValue` | `json:"diagnostic,omitempty"` |  |
| `decoded` | `bool` |  |  |
| `hasBytes` | `bool` |  |  |
| `hasFields` | `bool` |  |  |
| `hasItems` | `bool` |  |  |
| `hasScalarKind` | `bool` |  |  |

**Методы:**

- `func (value TypedValue) MarshalJSON() ([]byte, error)`
  MarshalJSON preserves explicit empty byte, object, and ordered array payloads. A value that holds itself has no JSON.
- `func (value *TypedValue) UnmarshalJSON(data []byte) error`
  UnmarshalJSON accepts only the explicit typed envelope, never user-key wrappers.

### `ValueFact` (struct)

ValueFact is one exported (key, canonically-rendered value) pair from a Given or Value step.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Key` | `string` |  |  |
| `Value` | `string` |  |  |

**Функции:**

- `func Array(items []TypedValue) TypedValue`
  Array records a defensive copy of ordered items, including an explicit empty array.
- `func Bytes(value []byte) TypedValue`
  Bytes records exact bytes as base64 without decoding them as text.
- `func Diagnostic(value DiagnosticValue) TypedValue`
  Diagnostic records structured producer-supplied diagnostic data.
- `func Expect(want bool) Evidence`
  Expect overrides Holds' default expected predicate value of true.
- `func Fact(t T, method func(), want any, options ...EvidenceOption) Evidence`
  Fact executes a bound zero-argument value method once and asserts Eq semantics. Input and context are opt-in trailing values from WithInput and WithContext. WithCase selects rule mode: test/input derive from the real invocation, want remains this property's comparison expectation, and an optional CaseContext.Expected supplies the shared root oracle. A method may return Observed(value, comparisons...) to carry nested comparisons.
- `func Float64Bits(value float64) TypedValue`
  Float64Bits records the exact IEEE754 binary64 bits, including signed zero and NaN payload bits.
- `func Holds(t T, predicate func(), evidence ...Evidence) Evidence`
  Holds executes a bound predicate once and records already executed evidence. WithCase selects rule mode: Expect remains the predicate comparison value, while CaseContext.Expected optionally supplies a shared root oracle.
- `func Integer(value string) TypedValue`
  Integer records an exact decimal integer string.
- `func NewScenario(t T, reqID, title string, opts ...Option) *Scenario`
  NewScenario starts a story about requirement reqID under a human-readable title. Under the atoms profile reqID is the id of an atom or of an existing requirement; the engine refuses one that matches neither.  When RecordDirEnv is set, the scenario is written there as canonical JSON after the test function returns. That never changes whether the test passes; a record that cannot be written fails the test instead of being lost.  Options: WithWhen(desc) sets a default When step for scenarios that all repeat the same action.
- `func Object(fields map[string]TypedValue) TypedValue`
  Object records a defensive copy of typed object fields.
- `func Observe(name string, input, actual, expected any) Observation`
  Observe describes an actual comparison using Scenario.Eq's equality and lossless-constant coercion rules; the kind of input never changes the verdict. Fact reports a failed comparison to its real testing.T when it receives it through Observed.
- `func Observed(value V, nested ...Observation) ObservedValue[V]`
  Observed binds method output to comparisons without executing the method.
- `func Scalar(kind string, value any) TypedValue`
  Scalar records a primitive value with an explicit scalar kind. Known schema kinds are text/string, bool, integer, float/float64, and null; other scalar labels retain the same exact value under that label. Composite values panic instead of being silently flattened to text.
- `func Text(value string) TypedValue`
  Text records an exact string, including an explicitly empty string.
- `func WithCase(ctx CaseContext) EvidenceOption`
  WithCase explicitly selects rule mode and supplies case metadata. The real test and input are recorder-derived; Expected may supply a shared root oracle.
- `func WithContext(ctx ArtifactContext) EvidenceOption`
  WithContext attaches explicitly supplied version/profile/target and producer metadata. Component declarations are copied and deterministically ordered; no component identity or measurement is inferred from process state.
- `func WithInput(input any) EvidenceOption`
  WithInput attaches the real input to a Fact or Holds observation.
- `func WithTolerance(tolerance float64) EvidenceOption`
  WithTolerance lets Fact accept a float result within ±tolerance of want, for amounts computed through floating point. Fact only, never with WithCase (a rule case compares exact typed values); the recorded expected value reads "want ± tolerance".
- `func WithWhen(desc string) Option`
  WithWhen sets a default When narration: if the test never calls s.When before its first Then/Eq/Value, the recorder inserts StepWhen(desc) right there -- the recorded steps are exactly those of an explicit s.When(desc) at that point. An explicit s.When always takes precedence (no duplicate). Removes the `s.When("init")` boilerplate repeated across a file's scenarios.

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `RecordDirEnv` |  | `"HOTAM_RECORD_DIR"` | RecordDirEnv is the environment variable that switches Scenario into record-mode: WRITTEN ONLY BY THE ENGINE (internal/gate/test_exec.go's record-mode runner, the scenario-spec design), never by the author of a verified_by test and never by the test's own code. When set to a non-empty directory path, every Scenario constructed via NewScenario in that `go test` process registers a t.Cleanup that serializes its recorded steps to a canonical JSON artifact under that directory once the test finishes -- see NewScenario's doc comment for the exact file-naming and content contract. When unset (the default -- what every plain `go test` invocation sees, including a human running `go test ./...` locally), NewScenario writes nothing at all: a Scenario-based test is byte-for-byte the same plain-assertions run, record-mode is purely additive. |

## `internal/rules/attention.go`

пакет `rules`

### `Doubt` (struct)

Doubt — допущение и число требований, которые на нём держатся.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |
| `Dependents` | `int` |  |  |

**Методы:**

- `func (d Doubt) NeedsResolver() bool`
  Неопределённое допущение, на котором держится достаточно требований, выносится решающему not: Допущение, которое не под сомнением или на котором мало что держится, решающего не отвлекает
- `func (d Doubt) Threshold() int`
  Сколько требований должно держаться на неопределённом допущении, прежде чем о нём спросят решающего

### `Footing` (struct)

Footing — обеспеченное или необеспеченное требование и допущения, на которых оно держится.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Enforcement` | `string` |  |  |
| `Rests` | `[]Belief` |  |  |

**Методы:**

- `func (f Footing) IsStale() bool`
  Обеспеченное требование, которое держится на опровергнутом допущении, устарело: его проверка может охранять неверное правило not: Требование не устарело, пока живы его допущения или пока его ничто не обеспечивает
- `func (f Footing) isEnforced() bool`
- `func (f Footing) restsOnDead() bool`

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `DoubtThreshold` |  | `5` | DoubtThreshold keeps small doubts out of the list of next actions. |

## `internal/rules/conflict.go`

пакет `rules`

### `ActingJudge` (struct)

ActingJudge — оператор, названный решающим, и операторы, которые действуют за владельцев требований конфликта.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Resolver` | `string` |  |  |
| `MemberOperators` | `[]string` |  |  |

**Методы:**

- `func (j ActingJudge) IsOutside() bool`
  Оператор не решает конфликт, в котором требованием владеет сторона, за которую он действует not: Оператор, который действует за владельца одной из сторон, решающим быть не может

### `AxisChoice` (struct)

AxisChoice — ось конфликта и оси, объявленные в его графе.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Axis` | `string` |  |  |
| `Declared` | `[]string` |  |  |

**Методы:**

- `func (a AxisChoice) IsDeclared() bool`
  Ось конфликта — одна из осей, объявленных в графе not: Ось, которую граф не объявил, конфликту использовать нельзя

### `Choice` (struct)

Choice — удерживаемый открытым конфликт и записанные для него выходы.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |
| `Variants` | `[]string` |  |  |

**Методы:**

- `func (c Choice) IsOpen() bool`
  У конфликта, который держат открытым, есть хотя бы два выхода на выбор, и у каждого свой id not: Если у открытого конфликта меньше двух выходов или у двух один id, понятного выбора нет

### `Decider` (struct)

Decider — человек, названный у конфликта, который люди решили, отложили или держат открытым.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |
| `DecidedBy` | `string` |  |  |
| `Stakeholders` | `[]string` |  |  |

**Методы:**

- `func (d Decider) IsKnown() bool`
  Человек, который решил, отложил или держит открытым конфликт, — заинтересованная сторона графа not: Решение того, кого граф не знает, отвергается
- `func (d Decider) IsNamed() bool`
  Решённый, отложенный или удерживаемый открытым конфликт называет человека, который это сделал not: Решённый или удерживаемый конфликт, у которого этот человек не назван, отвергается
- `func (d Decider) isNeeded() bool`

### `Identity` (struct)

Identity — id конфликта рядом с напряжением, которое он обозначает.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` |  |  |
| `Axis` | `string` |  |  |
| `Context` | `string` |  |  |

**Методы:**

- `func (i Identity) Expected() string`
- `func (i Identity) IsDerived() bool`
  Id конфликта выводится из его оси и контекста, поэтому переживает смену сторон not: Id, который не выведен из оси и контекста, отвергается

### `Judge` (struct)

Judge — человек, который решает конфликт, и владельцы его требований.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Person` | `string` |  |  |
| `MemberOwners` | `[]string` |  |  |

**Методы:**

- `func (j Judge) IsOutside() bool`
  Конфликт решает человек, который не владеет ни одним из его требований not: Владелец одной из сторон конфликт не решает

### `Outcome` (struct)

Outcome — чем кончился конфликт и что из него вышло.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |
| `Derived` | `[]string` |  |  |

**Методы:**

- `func (o Outcome) IsJustified() bool`
  Решённый конфликт записывает причину в скобках или называет требование, к которому он привёл not: Решение без причины и без производного требования отвергается
- `func (o Outcome) isDecided() bool`
- `func (o Outcome) reason() string`

### `Sides` (struct)

Sides — требования, между которыми стоит конфликт.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Members` | `[]string` |  |  |

**Методы:**

- `func (s Sides) AreAtLeastTwo() bool`
  Конфликт стоит по меньшей мере между двумя разными требованиями not: Конфликту, у которого меньше двух разных требований, не между чем стоять

### `Stage` (struct)

Stage — текст жизненного цикла конфликта.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Conflict` | `string` |  |  |

**Методы:**

- `func (s Stage) IsConflictStage() bool`
  Конфликт обнаружен, признан, решён, удерживается открытым или отложен not: Конфликт в любом другом состоянии отвергается

### `Tension` (struct)

Tension — то, что знает конфликт и чего не знает ни одно из его требований.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Axis` | `string` |  |  |
| `Context` | `string` |  |  |
| `Resolver` | `string` |  |  |

**Методы:**

- `func (t Tension) HasAxis() bool`
  Конфликт называет ось, на которой сталкиваются его стороны not: Конфликт с пустой осью отвергается
- `func (t Tension) HasContext() bool`
  Конфликт описывает обстоятельства, в которых сталкиваются его стороны not: Конфликт с пустым контекстом отвергается
- `func (t Tension) HasResolver() bool`
  Конфликт называет того, кто его решает not: Конфликт, у которого решающий не указан, отвергается

## `internal/rules/crystal.go`

пакет `rules`

### `Discard` (struct)

Discard — статус требования.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |

**Методы:**

- `func (d Discard) IsHistory() bool`
  История хранит каждое отклонённое требование not: Требование, которое не отклоняли, в историю не входит

### `Placement` (struct)

Placement — статус требования и то, описывает ли оно внутренние механизмы фреймворка.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |
| `Plumbing` | `bool` |  |  |

**Методы:**

- `func (p Placement) IsFrameworkInvariant() bool`
  Утверждённое требование о внутренних механизмах фреймворка перечислено на странице его инвариантов not: Неутверждённого и делового требования на странице инвариантов фреймворка нет
- `func (p Placement) IsIndexed() bool`
  В указатель конституции входят утверждённые требования, кроме внутренних механизмов фреймворка not: Неутверждённого требования и требования о внутренних механизмах в указателе конституции нет
- `func (p Placement) isSettled() bool`

### `Rejection` (struct)

Rejection — статус требования, записанное обоснование и требования, которые его заменяют.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |
| `Why` | `string` |  |  |
| `Successors` | `[]string` |  |  |

**Методы:**

- `func (r Rejection) HasReplacesMarker() bool`
  HasReplacesMarker finds "REJECTED - REPLACES" written with any dash.
- `func (r Rejection) IsSurfaced() bool`
  Отклонённое требование с записанной заменой годится для короткого списка недавно отклонённых not: Неотклонённое требование или требование без записанной замены для него не годится

### `Ruling` (struct)

Ruling — текст жизненного цикла конфликта.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |

**Методы:**

- `func (r Ruling) IsDecided() bool`
- `func (r Ruling) IsHistory() bool`
  История перечисляет каждый конфликт, который сейчас решён или отложен not: Конфликт, который не решён и не отложен, в историю не входит
- `func (r Ruling) IsParked() bool`

## `internal/rules/domain.go`

пакет `rules`

### `Body` (struct)

Body — размер кода атома или его помощника.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Statements` | `int` |  |  |
| `Depth` | `int` |  |  |

**Методы:**

- `func (b Body) FitsDepth() bool`
  Строгая форма допускает один уровень ветвления not: Ветвление внутри ветвления нарушает строгую форму
- `func (b Body) FitsStatements() bool`
  Строгая форма ограничивает тело пятью операторами, считая вложенные not: Шестой оператор нарушает строгую форму

### `Citation` (struct)

Citation — что называет implemented_by требования: код, который можно выполнить, и голые типы.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |
| `FullDiscipline` | `bool` |  |  |
| `Runnable` | `int` |  |  |
| `Types` | `int` |  |  |

**Методы:**

- `func (c Citation) HasRunnableCode() bool`
  Утверждённое требование домена с полной дисциплиной не называет своей реализацией одни голые типы not: Утверждённое требование, которое называет типы и ни одной функции или метода, отвергается
- `func (c Citation) isPromised() bool`

### `ClaimAuthority` (struct)

ClaimAuthority — что домен объявляет о том, откуда берутся тексты требований.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Atoms` | `bool` |  |  |
| `FullDiscipline` | `bool` |  |  |
| `ScenarioClaims` | `bool` |  |  |

**Методы:**

- `func (a ClaimAuthority) IsBinding() bool`
  Текст требования обязан совпадать с тем, что даёт его доказательство, в домене самоисполняющихся атомов или в домене полной дисциплины, который берёт формулировки из сценариев not: Одна полная дисциплина или одни формулировки из сценариев без неё оставляют текст таким, как написан

### `Jurisdiction` (struct)

Jurisdiction — проверка графа и то, что объявляет домен этого графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `FrameworkOnly` | `bool` |  |  |
| `SelfHosting` | `bool` |  |  |

**Методы:**

- `func (j Jurisdiction) IsInForce() bool`
  Проверка внутренних механизмов фреймворка работает только на графе, домен которого объявил, что моделирует сам фреймворк not: В любом другом домене проверка внутренних механизмов фреймворка молчит

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `BodyMaxStatements` |  | `5` | The limits of the strict shape. |
| `BodyMaxBranchDepth` |  | `1` | The limits of the strict shape. |

## `internal/rules/door.go`

пакет `rules`

### `Door` (struct)

Door — переключатель манифеста, каким его помнит graph.lock и каким его сейчас показывает манифест.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Pinned` | `bool` |  |  |
| `Open` | `bool` |  |  |

**Методы:**

- `func (d Door) StaysOpen() bool`
  Переключатель, с которым домен однажды видели, остаётся объявленным в его манифесте not: Убрать переключатель, который помнит graph.lock, нельзя

## `internal/rules/history.go`

пакет `rules`

### `Revision` (struct)

Revision — одна запись истории требования и последняя дата перед ней.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `At` | `string` |  |  |
| `Summary` | `string` |  |  |
| `Previous` | `string` |  |  |

**Методы:**

- `func (r Revision) IsDated() bool`
  Запись истории требования несёт свою дату not: Запись без даты или с текстом, который датой не является, отвергается
- `func (r Revision) IsInOrder() bool`
  Датированная запись истории требования не старше предыдущих дат not: Запись с датой раньше предыдущей записи отвергается
- `func (r Revision) SaysWhatChanged() bool`
  Запись истории требования говорит, что изменилось not: Запись без описания отвергается

## `internal/rules/machine.go`

пакет `rules`

### `GuardPremise` (struct)

GuardPremise — допущение, на котором держится условие перехода, если оно названо, и допущения графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Assumption` | `string` |  |  |
| `Declared` | `[]string` |  |  |

**Методы:**

- `func (p GuardPremise) IsOnRecord() bool`
  Допущение, на котором, по словам перехода, держится его условие, объявлено в графе not: Условие, которое держится на необъявленном допущении, отвергается

### `Machine` (struct)

Machine — жизненный цикл: откуда он начинается, его состояния, те, в которых он может остановиться, и переходы между ними.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Start` | `string` |  |  |
| `States` | `[]string` |  |  |
| `Rests` | `[]string` |  |  |
| `Moves` | `[]Move` |  |  |
| `Cyclic` | `bool` |  |  |

**Методы:**

- `func (m Machine) Ambiguous() []Move`
  Ambiguous are the moves that share the state and event of an earlier one and may fire together with it: the guards are equal, or one of them is missing.
- `func (m Machine) CanRest() bool`
  Автомат объявлен циклическим или может дойти до состояния, в котором разрешено остановиться not: Автомат, который не объявлен циклическим и не может остановиться, отвергается
- `func (m Machine) IsDeterministic() bool`
  В одном состоянии событие ведёт в одно место: у двух переходов с одним событием условия разные и есть у обоих not: Автомат, в котором одно событие ведёт сразу двумя путями, отвергается
- `func (m Machine) IsReachable() bool`
  До каждого состояния автомата можно дойти от его начала not: Автомат с состоянием, в которое ничто не ведёт, отвергается
- `func (m Machine) Unreachable() []string`
  Unreachable are the states nothing leads to from the start.
- `func (m Machine) reached() []string`
  reached are the states a walk from the start visits, the start included.

### `Move` (struct)

Move is one transition; Guard is the condition it waits for, if any.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `From` | `string` |  |  |
| `Event` | `string` |  |  |
| `To` | `string` |  |  |
| `Guard` | `string` |  |  |

**Методы:**

- `func (v Move) String() string`
  String keeps a move on one line of an example.
- `func (v Move) competesWith(other Move) bool`

**Функции:**

- `func MachineOf(lc ontology.Lifecycle) Machine`
  MachineOf reads a lifecycle of the graph as a machine.

## `internal/rules/node.go`

пакет `rules`

### `Anchor` (struct)

Anchor — id узла рядом с видом этого узла.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `string` |  |  |
| `ID` | `string` |  |  |

**Методы:**

- `func (a Anchor) NamesItsKind() bool`
  Id узла начинается с префикса его вида not: Id без префикса своего вида отвергается

### `Belief` (struct)

Belief — статус допущения.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |

**Методы:**

- `func (b Belief) IsKnown() bool`
  Допущение подтверждено, неопределённо, опровергнуто или служит целью, к которой идут not: Допущение в любом другом статусе отвергается

### `Formula` (struct)

Formula — машинная проверка, записанная рядом с допущением, если она есть.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Written` | `bool` |  |  |
| `Text` | `string` |  |  |

**Методы:**

- `func (f Formula) IsAbsentOrReal() bool`
  Машинной проверки у допущения либо нет, либо она не пуста; движок её не запускает not: Пустая машинная проверка только похожа на проверку

## `internal/rules/operator.go`

пакет `rules`

### `Actor` (struct)

Actor — оператор рядом с людьми его графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Stakeholder` | `string` |  |  |
| `Stakeholders` | `[]string` |  |  |

**Методы:**

- `func (a Actor) ActsForStakeholder() bool`
  Оператор действует за заинтересованную сторону графа not: Оператор, который действует за того, кого граф не знает, отвергается

### `Delegate` (struct)

Delegate — оператор рядом с тем, кому он отвечает.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` |  |  |
| `HasParent` | `bool` |  |  |
| `Parent` | `string` |  |  |
| `Operators` | `[]string` |  |  |

**Методы:**

- `func (d Delegate) HasPlace() bool`
  Оператор — корневой или отвечает другому оператору графа not: Оператор, который отвечает самому себе или тому, кого граф не знает, отвергается

### `GoalStage` (struct)

GoalStage — текст жизненного цикла цели.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |

**Методы:**

- `func (s GoalStage) IsKnown() bool`
  Цель действует, достигнута или оставлена not: Цель в любом другом состоянии отвергается

### `Load` (struct)

Load — сколько оператор держит в контексте рядом с его пределом.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Limit` | `int` |  |  |
| `Size` | `int` |  |  |

**Методы:**

- `func (l Load) IsWithinLimit() bool`
  То, что оператор держит в контексте, не превышает его предела; предел 0 или меньше означает, что предела нет not: Оператор, который держит больше своего предела, перегружен

### `OperatorStage` (struct)

OperatorStage — текст жизненного цикла оператора.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |

**Методы:**

- `func (s OperatorStage) IsKnown() bool`
  Оператор действует, перегружен, передал работу или завершил её not: Оператор в любом другом состоянии отвергается

## `internal/rules/record.go`

пакет `rules`

### `Acceptance` (struct)

Acceptance — последняя запись о приёмке требования, пара, которую она называет, и та же пара сейчас.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `State` | `string` |  |  |
| `Named` | `string` |  |  |
| `Now` | `string` |  |  |

**Методы:**

- `func (a Acceptance) Standing() AcceptanceStanding`
  Последняя подписанная приёмка держится, пока называет текущую пару, а иначе читается как изменённая; если она не подписана или её нет, правило не принято

### `AcceptanceStanding` (type, value)

AcceptanceStanding is what Acceptance.Standing answers.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `AcceptanceMissing` | `"not accepted"` | не принято |
| `AcceptanceHeld` | `"accepted"` | принято |
| `AcceptanceOutdated` | `"changed since accepted"` | изменено после приёмки |

### `Introduction` (struct)

Introduction — что домен говорит о себе в манифесте.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Purpose` | `string` |  |  |
| `Goals` | `[]string` |  |  |
| `Director` | `string` |  |  |

**Методы:**

- `func (i Introduction) HasDirector() bool`
  Манифест домена называет, кто им руководит not: Манифест, у которого директор не указан, отвергается
- `func (i Introduction) HasGoal() bool`
  Манифест домена называет хотя бы одну цель not: Манифест без целей или только с пустыми целями отвергается
- `func (i Introduction) HasPurpose() bool`
  Манифест домена говорит, для чего этот домен not: Манифест с пустым назначением отвергается

### `MarkedPair` (struct)

MarkedPair — пара, по которой сделано последнее прочтение требования, если оно есть, и та же пара сейчас.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Marked` | `bool` |  |  |
| `Read` | `string` |  |  |
| `Now` | `string` |  |  |

**Методы:**

- `func (p MarkedPair) State() ReadingState`
  Прочтение текущее, пока прочитанная пара не изменилась, устарело, как только она изменилась, и отсутствует, пока ни одного не записано

### `Qualification` (struct)

Qualification — что автор говорит о требовании, которое не просто проверено.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |
| `Rationale` | `string` |  |  |
| `Profile` | `string` |  |  |
| `Sources` | `int` |  |  |

**Методы:**

- `func (q Qualification) HasRationale() bool`
  Оговорка о покрытии называет свою причину not: Оговорка с пустой причиной отвергается
- `func (q Qualification) IsAuthored() bool`
  Автор может назвать требование только неподдерживаемым, недостижимым или непроверенным not: Вердикт, который даёт только запуск, например «проверено», отвергается
- `func (q Qualification) Lacks() string`
  Lacks names the first part the qualification still needs.
- `func (q Qualification) NamesProfile() bool`
  Требование, названное недостижимым, называет профиль, в котором до него не дойти not: Оговорка о недостижимости с пустым профилем отвергается
- `func (q Qualification) NamesSource() bool`
  Требование, названное неподдерживаемым или недостижимым, называет хотя бы один источник not: Такая оговорка без ссылки на источник отвергается

### `Reading` (struct)

Reading — один записанный вердикт о том, говорит ли фраза то, что делает её код.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ReviewerKind` | `string` |  |  |
| `Reviewer` | `string` |  |  |
| `Verdict` | `string` |  |  |
| `Rationale` | `string` |  |  |

**Методы:**

- `func (r Reading) HasReader() bool`
  Прочтение называет, кто читал not: Прочтение, у которого читатель не указан, отвергается
- `func (r Reading) HasReaderKind() bool`
  Прочтение делает человек или языковая модель и никогда — движок not: Прочтение от движка или от неназванного вида читателя отвергается
- `func (r Reading) HasReason() bool`
  Прочтение говорит, почему вердикт такой not: Прочтение с пустой причиной отвергается
- `func (r Reading) HasVerdict() bool`
  Прочтение даёт один из четырёх вердиктов: совпадает, совпадает частично, не совпадает или судить нельзя not: Вердикт не из этого списка отвергается

### `ReadingState` (type, value)

ReadingState is what MarkedPair.State answers.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `ReadingAbsent` | `"NONE"` | отсутствует (NONE) |
| `ReadingCurrent` | `"CURRENT"` | текущее (CURRENT) |
| `ReadingStale` | `"STALE"` | устарело (STALE) |

## `internal/rules/requirement.go`

пакет `rules`

### `Attestation` (struct)

Attestation — свидетельства одного просмотра.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Evidence` | `[]string` |  |  |

**Методы:**

- `func (a Attestation) IsGiven() bool`
  Отметка о просмотре несёт хотя бы одно непустое свидетельство not: Отметка о просмотре без свидетельства — это лишь передвинутая дата

### `DecisionTag` (struct)

DecisionTag — номер открытого решения у требования; TakenBy — другие требования с той же меткой.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Tag` | `string` |  |  |
| `Status` | `string` |  |  |
| `TakenBy` | `[]string` |  |  |

**Методы:**

- `func (d DecisionTag) HasForm() bool`
  Метка решения — это M и за ней положительное число без нулей впереди not: Метка другого вида, например M0 или M012, отвергается
- `func (d DecisionTag) IsFree() bool`
  Метка решения принадлежит только одному требованию not: Метка, которая уже стоит у другого требования, отвергается
- `func (d DecisionTag) IsOnOpen() bool`
  Метка решения стоит только на открытом требовании not: Метка на требовании, которое не открыто, отвергается

### `Enforceability` (struct)

Enforceability — может ли проверка вообще удержать требование.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Kind` | `string` |  |  |

**Методы:**

- `func (e Enforceability) IsKnown() bool`
  Требование говорит, может ли его доказать проверка или судить о нём может только человек not: Требование с любым другим видом проверяемости отвергается

### `Enforcement` (struct)

Enforcement — насколько твёрдо, по его словам, держится требование.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Level` | `string` |  |  |

**Методы:**

- `func (e Enforcement) IsKnown() bool`
  Требование говорит, чем оно держится: проверкой, структурой или только текстом not: Требование с любым другим уровнем обеспечения отвергается

### `Proof` (struct)

Proof — на чём держится обеспеченное требование. В Checks не входят проверки, которые не могут не пройти.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Enforcement` | `string` |  |  |
| `Checks` | `[]string` |  |  |
| `Code` | `[]string` |  |  |
| `Tests` | `[]string` |  |  |

**Методы:**

- `func (p Proof) IsReal() bool`
  Обеспеченное требование называет действующую проверку либо и код, который его воплощает, и тест, который его доказывает not: Обеспеченное требование без действующей проверки и без пары «код и тест» отвергается
- `func (p Proof) isAuthored() bool`

### `Question` (struct)

Question — чего ждёт открытое требование.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |

**Методы:**

- `func (q Question) IsStated() bool`
  Открытое требование называет вопрос, ответа на который оно ждёт not: Открытое требование без вопроса никому не даёт, что решать
- `func (q Question) text() string`

### `RequirementStage` (struct)

RequirementStage — текст статуса требования.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Status` | `string` |  |  |

**Методы:**

- `func (s RequirementStage) IsKnown() bool`
  Требование — черновик, утверждено, открыто или отклонено not: Требование в любом другом статусе отвергается

## `internal/rules/selection.go`

пакет `rules`

### `Selection` (struct)

Selection — какие проверки цель называет своим обеспечением и какие из них не ведут ни к одному тесту.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Enforcers` | `[]string` |  |  |
| `Unresolved` | `[]string` |  |  |

**Методы:**

- `func (s Selection) IsConfident() bool`
  Целевому выбору тестов доверяют, только когда цель называет свои проверки и каждая из них ведёт к тесту not: При любом сомнении в целевом выборе запускается полный набор
- `func (s Selection) NamesEnforcers() bool`
- `func (s Selection) ResolvesAll() bool`

## `internal/rules/signal.go`

пакет `rules`

### `Aspiration` (struct)

Aspiration — допущение, к которому идут, и число дней с последней отметки о нём.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `AgeDays` | `int` |  |  |

**Методы:**

- `func (a Aspiration) DecayDays() int`
  Сколько дней стремление может стоять без нового подтверждения
- `func (a Aspiration) IsDecayed() bool`
  Стремление, которое слишком долго не подтверждали, выносится читателю: подтвердить или отказаться not: Недавно отмеченное стремление не трогают, к нему продолжают идти

### `CloseableDebt` (struct)

CloseableDebt — число утверждённых требований, которые тест мог бы доказать сегодня, но ни один не доказывает.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Count` | `int` |  |  |

**Методы:**

- `func (d CloseableDebt) IsPiledUp() bool`
  О долге, который можно закрыть сегодня, сообщается, когда он перерастает терпимый not: О нескольких недоказанных требованиях как о долге не сообщается
- `func (d CloseableDebt) Tolerated() int`
  Сколько недоказанных требований, которые тест мог бы закрыть сегодня, терпят, прежде чем сообщить о долге

### `DraftBacklog` (struct)

DraftBacklog — черновики графа рядом с его утверждёнными требованиями.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Drafts` | `int` |  |  |
| `Settled` | `int` |  |  |

**Методы:**

- `func (b DraftBacklog) IsOverhung() bool`
  Когда хоть что-то утверждено, черновики числом от половины утверждённых требований — навес, который надо разобрать not: Если черновиков меньше или ещё ничего не утверждено, тревоги нет

**Константы:**

| имя | тип | значение | описание |
|---|---|---|---|
| `AspirationDecayDays` |  | `14` | AspirationDecayDays is how long an aspiration stays fresh. |

## `internal/rules/signoff.go`

пакет `rules`

### `ChosenWay` (struct)

ChosenWay — вариант, выбранный в подтверждении, и варианты его конфликта.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Chosen` | `string` |  |  |
| `Variants` | `[]string` |  |  |

**Методы:**

- `func (c ChosenWay) IsOnRecord() bool`
  Вариант, выбранный в подтверждении, — ровно один из вариантов его конфликта not: Подтверждение с вариантом, которого у конфликта нет или который записан дважды, отвергается
- `func (c ChosenWay) timesOffered() int`

### `SignedDecision` (struct)

SignedDecision — человек, которого называет конфликт, рядом с человеком, которого называет его подтверждение.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |
| `DecidedBy` | `string` |  |  |
| `SignedBy` | `string` |  |  |

**Методы:**

- `func (d SignedDecision) IsConsistent() bool`
  Подтверждение решённого, отложенного или удерживаемого конфликта называет того же человека, что и сам конфликт not: Подтверждение и конфликт, которые называют разных людей, отвергаются
- `func (d SignedDecision) isByHuman() bool`

### `Standoff` (struct)

Standoff — состояние конфликта, его требования и утверждённые требования графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Lifecycle` | `string` |  |  |
| `Members` | `[]string` |  |  |
| `Settled` | `[]string` |  |  |

**Методы:**

- `func (s Standoff) IsConverged() bool`
  Ни один конфликт, который только обнаружен или признан, не стоит между двумя утверждёнными требованиями фреймворка not: Два утверждённых требования в конфликте, который не решён, не отложен и не удерживается открытым, отвергаются
- `func (s Standoff) SettledMembers() []string`
  SettledMembers are the settled requirements of the conflict, sorted, each once.
- `func (s Standoff) isUnresolved() bool`

### `Testimony` (struct)

Testimony — что говорит подтверждение в истории узла, рядом с заинтересованными сторонами графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `DecidedBy` | `string` |  |  |
| `Words` | `string` |  |  |
| `Stakeholders` | `[]string` |  |  |

**Методы:**

- `func (t Testimony) IsByStakeholder() bool`
  Человек, которого называет подтверждение в истории узла, — заинтересованная сторона графа not: Подтверждение в истории от того, кого граф не знает, отвергается
- `func (t Testimony) KeepsWords() bool`
  Подтверждение в истории узла хранит то, что сказал человек not: Подтверждение в истории без слов отвергается
- `func (t Testimony) Missing() []string`
  Missing names the parts the signoff lacks.
- `func (t Testimony) NamesDecider() bool`
  Подтверждение в истории узла называет, кто решил not: Подтверждение в истории без имени отвергается

## `internal/rules/stage.go`

пакет `rules`

### `GatePlace` (struct)

GatePlace — подписанный этап и порядок этапов, который объявляет домен.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Stage` | `string` |  |  |
| `Order` | `[]string` |  |  |

**Методы:**

- `func (p GatePlace) Treatment() StageTreatment`
  Подписанный этап из объявленного порядка проверяется в свою очередь; приёмка может стоять вне порядка, любой другой пропущенный в нём этап считается необъявленным

### `Passage` (struct)

Passage — этап, через который человек пропустил требование.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `State` | `string` |  |  |
| `DecidedBy` | `string` |  |  |
| `Words` | `string` |  |  |
| `Evidence` | `[]string` |  |  |
| `Stakeholders` | `[]string` |  |  |

**Методы:**

- `func (p Passage) CarriesEvidence() bool`
  Пройденный этап несёт хотя бы одно непустое свидетельство not: Пройденный этап без свидетельства отвергается
- `func (p Passage) IsByStakeholder() bool`
  Человек, который пропустил требование через этап, — заинтересованная сторона графа not: Этап, пройденный по слову того, кого граф не знает, отвергается
- `func (p Passage) KeepsWords() bool`
  Пройденный этап хранит слова решения not: Пройденный этап с пустыми словами отвергается
- `func (p Passage) Missing() []string`
  Missing names the parts a passed stage lacks.
- `func (p Passage) NamesSigner() bool`
  Пройденный этап называет, кто дал решение not: Пройденный этап, который никто не подписал, отвергается
- `func (p Passage) isPassed() bool`

### `Postponement` (struct)

Postponement — этап, который требование ещё не прошло, и конфликты его графа.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `State` | `string` |  |  |
| `Reason` | `string` |  |  |
| `Conflicts` | `[]string` |  |  |

**Методы:**

- `func (p Postponement) HasReason() bool`
  Отложенный этап называет свою причину not: Отложенный этап с пустой причиной отвергается
- `func (p Postponement) MissingConflicts() []string`
  MissingConflicts are the conflict ids named in the reason that do not exist.
- `func (p Postponement) NamesRealConflict() bool`
  Каждый конфликт, названный в причине отложенного этапа, существует not: Этап, отложенный из-за несуществующего конфликта, отвергается
- `func (p Postponement) isPostponed() bool`
- `func (p Postponement) namedConflicts() []string`

### `StageTreatment` (type, value)

StageTreatment is what GatePlace.Treatment answers.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `StageOrdered` | `"ordered"` | проверяется по порядку |
| `StageOutside` | `"outside"` | стоит вне порядка |
| `StageUndeclared` | `"undeclared"` | не объявлен |

### `Step` (struct)

Step — один этап, пройденный в прогоне, порядок этапов и уже пройденные.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Stage` | `string` |  |  |
| `Order` | `[]string` |  |  |
| `Passed` | `[]string` |  |  |

**Методы:**

- `func (s Step) IsInOrder() bool`
  Если этап подписан в прогоне, все более ранние этапы подписаны в том же прогоне not: Подписанный этап, до которого есть неподписанный более ранний, отвергается
- `func (s Step) Skipped() []string`
  Skipped are the earlier stages not passed yet.

## `internal/rules/text.go`

пакет `rules`

### `Abridged` (struct)

Abridged — текст и краткое изложение, которое дал автор, если оно есть.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Text` | `string` |  |  |
| `Summary` | `string` |  |  |

**Методы:**

- `func (a Abridged) Short() string`
  Краткая форма текста — его изложение; если его нет — первое предложение, когда ясно, где оно кончается; иначе весь текст

## `internal/rules/topic.go`

пакет `rules`

### `Shelf` (struct)

Shelf — тема требования и темы, которые перечислены в оглавлении его домена.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Topic` | `string` |  |  |
| `Listed` | `[]string` |  |  |

**Методы:**

- `func (s Shelf) IsInContents() bool`
  В домене с оглавлением неотклонённое требование читают под темой, которая есть в оглавлении not: Требование без темы или с темой, которой нет в оглавлении, отвергается

## `internal/selfspec/sync.go`

пакет `selfspec`

### `SyncKind` (type, value)

SyncKind classifies one SyncReport entry: whether SyncGraph created a brand-new graph node for a registry ID that had none (SyncKindAdded), or replaced structural fields on an already-existing node whose structural fields disagreed with the registry (SyncKindChanged). Typed constants, not bare strings, so a caller (the future `hotam sync-self` CLI render, task #349) can switch on Kind without risking a typo'd literal.

**Значения:**

| имя | значение | описание |
|---|---|---|
| `SyncKindAdded` | `"ADDED"` |  |
| `SyncKindChanged` | `"CHANGED"` |  |

### `SyncReorder` (struct)

SyncReorder is one requirement's move in declaration order.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` |  |  |
| `From` | `int` |  |  |
| `To` | `int` |  |  |

### `SyncReport` (struct)

SyncReport is SyncGraph's full result: every requirement it actually created or changed, in registry iteration order. A requirement whose graph node already matched the registry on every structural field is NOT included — SyncReport lists only real, actionable sync activity.

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `Entries` | `[]SyncReportEntry` |  |  |
| `Reordered` | `[]SyncReorder` | `json:",omitempty"` | Reordered lists, by ID, the existing requirements whose DeclOrder moved. A move alone is not a change: the graph takes the new order, with no entry and no History line. |

**Методы:**

- `func (r *SyncReport) Empty() bool`
  Empty reports that the graph already matches the registry.

### `SyncReportEntry` (struct)

SyncReportEntry is one requirement SyncGraph actually created or changed. FieldDiffs is always empty for SyncKindAdded (a brand-new node has no "old" value to diff against; its content is in Initial instead) and always non-empty for SyncKindChanged (SyncGraph only records a CHANGED entry when StructuralFieldDiffs found at least one differing field — see SyncGraph's own doc comment).

**Поля:**

| field | type | tag | описание |
|---|---|---|---|
| `ID` | `string` |  |  |
| `Kind` | `SyncKind` |  |  |
| `FieldDiffs` | `[]FieldDiff` |  |  |
| `Initial` | `[]FieldDiff` | `json:",omitempty"` | Initial is, for SyncKindAdded, every structural field the new node will carry (Old is the zero value). The owner confirms a sync by the hash of this report, so an ADDED node must put its content in it: with only an ID, editing the claim or status of a not-yet-landed requirement between the dry run and the confirm left the hash unchanged. |

**Функции:**

- `func Fitted(entry, existing ontology.Requirement, g *ontology.Graph) ontology.Requirement`
  Fitted returns a registry entry as g would hold it, worded for its languages; existing is its node in the graph, zero when there is none. An entry written in several languages carries no Claim of its own: it takes the one of the default language. In a graph that declares no languages it keeps the wording the graph already shows, so the texts of other languages are no difference. The wording of a REJECTED entry is left as it is. What an entry leaves out (an empty list, the defaults of an atom) is no difference from the graph either. The registry entry is never changed.
- `func FormatSyncValue(v any) string`
  FormatSyncValue renders one FieldDiff value as a pure function of its data. A History line is written into graph.json for good, so it must never embed what %v prints for a struct that holds pointers (heap addresses that differ on every run). Text stays as written; anything else is rendered as JSON, which follows pointers, sorts map keys and keeps field order stable.
- `func SyncGraph(g *ontology.Graph, reg *registry.Registry[ontology.Requirement], today string) (*SyncReport, error)`
  SyncGraph is Phase B's authority-flip primitive (task #346/RAC-B, this step's task #348/RAC-B1): unlike MergeIntoGraph (merge.go), which errors on a registered ID absent from g, SyncGraph CREATES a node for it instead.  reg is an explicit parameter (task #366/RAC2 Phase B), for the identical reason MergeIntoGraph takes one — see that function's doc comment. Every existing caller inside this package/cmd/hotam passes the package-global Requirements explicitly (cmd/hotam/sync_self.go is a thin wrapper); this refactor changes zero behavior for that caller.  For every ID in reg.All():    - Absent from g.Requirements: SyncGraph APPENDS a new node built from     the registry's structural fields, with every EVENT field empty except     a single seed HistoryEntry (At: today, Summary: "created via     sync-self") recording the creation itself — an empty History would     leave the node's own origin unrecorded, breaking the append-only     History discipline internal/proposal/mutate.go already upholds for     ordinary proposal-landed nodes (see that package's history.go). The     entry carries no DecidedBy/Signoff — CREATE via sync-self is a     mechanical mirroring action, not a human decision to attribute.    - Present in both: the SAME structural-field replacement MergeIntoGraph     performs (event fields pass through untouched), but ADDITIONALLY: if     StructuralFieldDiffs(reg, existing) is non-empty, SyncGraph APPENDS one     HistoryEntry summarizing exactly what changed ("field Claim: \<old> ->     \<new>; field Owner: \<old> -> \<new>; ..."), because MergeIntoGraph     itself deliberately never writes History (it is a read-mostly mirror     check's engine, not a landing path) — SyncGraph IS a landing path, so     it must uphold the same history-on-mutation discipline     internal/proposal/mutate.go's ProposedRequirement.mutate already does     for ordinary proposals.    - Present in graph only (no matching registry ID): left COMPLETELY     untouched. Deletion is out of scope for this phase — such a node is     drift a future boot invariant (task #351/RAC-B4) will catch, not     something this function acts on.  A requirement that already matches the registry on every structural field is touched not at all (no field replacement — a no-op replacement is still observably a no-op since it copies identical values back — and, importantly, no History entry) and does not appear in the returned SyncReport.  SyncGraph mutates g IN PLACE and returns a report of every requirement it actually created or changed. It never touches disk — writing the result through internal/loader.WriteGraph is the caller's job (`hotam sync-self`, task #349, and `hotam sync-domain`, task #366).
- `func SyncGraphFrom(g *ontology.Graph, reg *registry.Registry[ontology.Requirement], today, origin string) (*SyncReport, error)`
  SyncGraphFrom is SyncGraph with the name of the command that is projecting the registry, recorded in the seed History entry of every node it creates ("created via \<origin>"), so a consumer domain's history does not claim a framework-only command.
