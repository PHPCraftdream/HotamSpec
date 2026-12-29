<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# MODELS.md — Обзор авторской модели объектов (Hotam-Spec)

Создано разбором авторского дерева `spec/` домена через `go/ast`: объекты (struct/type), поля, методы и типизированные sentinel-ошибки в порядке от общего к частному. Это обзор только для чтения: он не запускает и не проверяет типы исходного кода, а лишь перечисляет объявления.

**Просканировано файлов: 112; объектов: 125; функций верхнего уровня: 539; типизированных ошибок: 0.**

---

## `cmd/hotam/apply_proposal.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/batch_test.go`

пакет `main`

**Функции:**

- `func TestCmdApplyProposal_Batch(t *testing.T)`
  TestCmdApplyProposal_Batch proves the low-level apply-proposal command also supports --batch (applies the graph without regenerating docs).
- `func TestCmdLand_Batch_AppliesRegeneratesAndVerifies(t *testing.T)`
  TestCmdLand_Batch_AppliesRegeneratesAndVerifies is the e2e test for `hotam land --batch <dir>` (TaskList P0-1): a directory of 3 valid proposals must (1) exit 0, (2) leave graph.json containing all 3 new nodes, and (3) regenerate docs/gen exactly once so the rendered docs reflect the post-batch graph.
- `func TestCmdLand_Batch_EmptyDirFails(t *testing.T)`
  TestCmdLand_Batch_EmptyDirFails — a batch dir with no *.json files is a caller mistake; land must report it and change nothing.
- `func TestCmdLand_Batch_InvalidNth_AppliesNothing(t *testing.T)`
  TestCmdLand_Batch_InvalidNth_AppliesNothing proves batch atomicity at the CLI level: when proposal N (N>1) in the directory references a nonexistent anchor, land must exit non-zero, leave graph.json byte-identical to its pre-batch state, and NOT regenerate docs/gen (nothing landed).
- `func TestCmdLand_Batch_UnparseableNth_AppliesNothing(t *testing.T)`
  TestCmdLand_Batch_UnparseableNth_AppliesNothing covers the other atomicity failure mode: a structurally invalid JSON file. loadBatchDir parses ALL files before any graph I/O, so a bad-JSON file fails the batch before the graph is even loaded.
- `func TestCmdLand_SingleRegression(t *testing.T)`
  TestCmdLand_SingleRegression confirms single-proposal mode still works unchanged after the --batch branch was added to cmdLand. (The existing TestCmdLand_AppliesRegeneratesAndVerifies already covers this; this is a focused regression guard for the flag-parsing path specifically.)

## `cmd/hotam/carried_violations.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/carried_violations_test.go`

пакет `main`

**Функции:**

- `func TestCmdLand_CarriesDebtItDidNotIntroduce(t *testing.T)`
  TestCmdLand_CarriesDebtItDidNotIntroduce proves that a write lands over a violation the domain already had before it — here an analyst's clause not yet decomposed into an atom — and reports it as carried over, instead of rolling back progress that the clause did not depend on.
- `func TestSplitCarried(t *testing.T)`
  TestSplitCarried proves the split itself: a violation keyed in the baseline is carried, any other one is introduced, and a nil baseline carries nothing.

## `cmd/hotam/gen_docs_current_test.go`

пакет `main`

**Функции:**

- `func TestFreshnessChecksSeeTheFilesGenSpecWrites(t *testing.T)`
  Every file gen-spec writes is judged by a freshness check, and the document check reports exactly the written files no narrower check owns.
- `func TestGenDocsCurrent_HandEditAndStaleDocumentAreReported(t *testing.T)`
  TestGenDocsCurrent_HandEditAndStaleDocumentAreReported enforces R-drift-structurally-impossible.

## `cmd/hotam/gen_docs_current_wiring.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/gen_spec.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/gen_spec_test.go`

пакет `main`

**Функции:**

- `func TestCmdGenSpec_RefusesMissingDomain(t *testing.T)`
  A typo in the domain name must not create a ghost domain.
- `func TestGenSpec_MissingGraphWritesNothing(t *testing.T)`
  TestGenSpec_MissingGraphWritesNothing enforces R-empty-content-gen-notice: when the active domain has NO graph.json at all (a freshly cloned framework with no domain populated yet), gen-spec must NOT fail. Task #364 changed WHAT the calm behavior is: rather than rendering a "no content yet" notice into an otherwise-unconditional docs/gen/*.md set, gen-spec now writes ZERO files under docs/gen/ — the two situations (missing graph.json vs. an empty-but-present one) are still indistinguishable to an adopter with nothing modeled yet (a missing graph.json is substituted with an empty graph, loadGraphOrEmpty), so they still produce IDENTICAL output: nothing.  EXACT RULE (mechanically checked): genSpec against a temp dir containing NO graph.json returns no error, and docs/gen/ either does not exist at all or contains 0 files — not a directory full of calm-but-empty placeholders. The PROJECT-shared framework/ output (GLOSSARY.md, tools/*.md/INDEX.md) is UNAFFECTED by this gate — it is written unconditionally, independent of domain content — so `written` is still non-empty overall.  Profile: this test passes the CONSUMER profile explicitly — the same default a real `hotam init`/`hotam init-project` domain gets (initDomain writes gen_profile: consumer, R8-e). Under consumer, atoms-*.md and docs/gen/thinking/*.md are ALSO withheld for an empty/framework-internal- free graph (a PRE-EXISTING, unrelated gate — shouldWriteAtoms's own empty-notice check, and thinking/*.md's `if !consumer` gate), so "0 files" is exactly true end to end. Under the FULL profile (this function's own empty-string-profile default, which resolves to "full" for a manifest-less dir), atoms-*.md/thinking/*.md remain unconditional regardless of domain content — an intentionally separate, PRE-EXISTING design this task does not change (see shouldWriteAtoms's own doc comment in gen_spec.go) — so asserting "0 files" there would conflate two independent gates.  Discrimination: see TestGenSpec_MissingGraph_MalformedStillErrors — a graph.json that EXISTS but is malformed (a decode error, not IsNotExist) must still surface as a real error, proving errors.Is(err, os.ErrNotExist) is the discrimination rather than a blanket error-swallow.
- `func TestGenSpec_MissingGraph_MalformedStillErrors(t *testing.T)`
  TestGenSpec_MissingGraph_MalformedStillErrors is the non-vacuity control: the calm missing-file path must NOT swallow genuine errors. A graph.json that EXISTS but is malformed (a decode error, which is NOT os.IsNotExist) must still propagate as a real error — proving the IsNotExist check is the discrimination, not a blanket error-swallow.
- `func TestGenSpec_PlainRunAcknowledgesEverySpecShardOnDisk(t *testing.T)`
  TestGenSpec_PlainRunAcknowledgesEverySpecShardOnDisk pins the second half of R-shared-projections-mode-independent: a plain run never deletes the spec shards an earlier --spec run left under docs/gen/spec/, so REPO-MAP.md must keep listing ALL of them, not only the single-file SPEC.md. Without this the committed tree (written by --spec) and a plain regeneration (what CI runs) disagree on REPO-MAP.md for every domain whose spec is sharded per package.
- `func TestGenSpec_SecondRunChangesNothing(t *testing.T)`
  TestGenSpec_SecondRunChangesNothing enforces R-deterministic-generation.
- `func TestGenSpec_SharedProjectionsModeIndependent(t *testing.T)`
  TestGenSpec_SharedProjectionsModeIndependent enforces R-shared-projections-mode-independent: TRACEABILITY.md/COVERAGE.md/ REPO-MAP.md render byte-identically whether or not the SAME domain's most recent gen-spec state includes a --spec run, EXCEPT SPEC.md itself (the sole --spec-shaped artifact, separately enforced by check_spec_md_current). BuildTraceability/BuildCoverage are pure functions of g alone (no specRows dependency) so they are trivially mode-independent by construction; REPO-MAP.md is the interesting case — its own "Generated docs" listing must still name SPEC.md on a PLAIN run that follows an earlier --spec run (the file already exists on disk), via genSpec's own "SPEC.md acknowledgment on a plain run" logic (gen_spec.go) — otherwise a plain `hotam land` immediately after a `hotam gen-spec --spec` would make REPO-MAP.md regress to a stale, self-contradictory listing.  Task #364: a bare initDomain now scaffolds a genuinely EMPTY graph, under which TRACEABILITY.md/COVERAGE.md/REPO-MAP.md are ALL withheld regardless of --spec (this same task) — proving nothing about mode-independence. This test seeds minimal real content first (seedMinimalRequirement) so all three files actually render under both modes.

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

## `cmd/hotam/land_test.go`

пакет `main`

**Функции:**

- `func TestCmdLandBatch_FreshDisciplineFullProject_DoesNotRollBack(t *testing.T)`
  TestCmdLandBatch_FreshDisciplineFullProject_DoesNotRollBack is the batch counterpart of TestCmdLand_FreshDisciplineFullProject_DoesNotRollBack: the --batch path must re-render SPEC.md exactly like the single-file path does (specRenderNeeded gating + the snapshot rollback), so the very first batch land on a fresh init-project scaffold (discipline "full" by default, SPEC.md born with an empty-graph notice) succeeds instead of rolling back on a check_spec_md_current violation.
- `func TestCmdLand_AppliesRegeneratesAndVerifies(t *testing.T)`
  TestCmdLand_AppliesRegeneratesAndVerifies is the e2e test for `hotam land` (TaskList P1-4): a valid proposal lands against a domain fixture and the command must (1) exit 0, (2) leave graph.json containing the new node, and (3) leave docs/gen/*.md re-rendered so they actually describe the post-apply graph — this is exactly the gap internal/proposal/apply.go leaves open on its own (it writes graph.json + graph.lock but never touches docs/gen), which is the bug this command exists to close.  copySelfDomain (main_test.go) supplies the fixture: a real, invariant- clean graph.json+manifest.json pair already used throughout this package for exactly this purpose, so land has something non-trivial to apply against without hand-building a synthetic graph that would need to satisfy all ~47 invariants from scratch.
- `func TestCmdLand_AutoCrystal_IdempotentAcrossGenspec(t *testing.T)`
  TestCmdLand_AutoCrystal_IdempotentAcrossGenspec guards against self-referential drift in the rune-count fixpoint: landing (which auto-writes the crystal via genSpec) and then re-running genSpec on the same auto-detected path must produce byte-identical crystal bytes. This project has hit rune-count fixpoint drift before (see ComputeCrystalCharCountFixpoint in gen_spec.go); a regression would make two consecutive renders differ.
- `func TestCmdLand_AutoCrystal_PinnedPastTodaySucceeds(t *testing.T)`
  TestCmdLand_AutoCrystal_PinnedPastTodaySucceeds is the regression test for the post-land invariant check's as-of date defect: `hotam land` generates its crystal with its OWN --today, but check_domain_claude_md_current used to render its comparison target against the REAL wall clock — so a pinned PAST --today whose date-dependent lines (freshness/OVERDUE review signals shifting the DOMAIN-MAP "open actions" count) differ from today's real date made the post-write check report the JUST-WRITTEN (correct-for-its- date) crystal as stale and roll the whole land back. With the fix, land's post-write check runs as-of the same --today via allViolationsAsOf and the land succeeds. FAILS on the pre-fix code.
- `func TestCmdLand_AutoCrystal_RepoRootIsDomainDir(t *testing.T)`
  TestCmdLand_AutoCrystal_RepoRootIsDomainDir covers the bare/root-is-the- domain tier-3 layout explicitly: domainDir IS repoRoot (no domains/ parent at all), so there is nothing to disambiguate and auto-write must still fire when a CLAUDE.md/marker convention exists at that same directory.  Reaching repoRootForDomain's tier-3 fallback (return domainDir itself) requires BOTH env project-root overrides cleared AND a CWD ancestry with no discoverable project-root marker — otherwise tier-2 (paths.ProjectRootOrRaise) succeeds and resolves to this repo's OWN root instead (its go.mod-anchored R6 fallback finds this checkout unconditionally). Not t.Parallel(): it changes the process CWD via chdirAndRestore, exactly like TestRepoRootForDomain_NoProjectRootFallsBackToDomainDir (gen_spec_test.go), whose isolation pattern this test mirrors.  Fixture: initDomain (NOT copySelfDomainUnderRoot/selfDomainGraph) — a minimal, non-self-hosting, invariant-clean domain (task #364: genuinely empty on scaffold, plus a directly-seeded "owner" Stakeholder so the proposal below has a resolvable owner) with no implemented_by/verified_by links anywhere. This test's own subject is CLAUDE.md auto-write via repoRootForDomain's tier-3 fallback, nothing about self-hosting symbol resolution — but the production hotam-spec-self graph (self_hosting: true) carries real internal/...-relative implemented_by/verified_by links, and resolving those during gen-spec's post-land structural-floor validation depends on internal/gate.engineRoot's os.Getwd()-based fallback to find this engine's go.mod when the copied domainDir itself has none above it. This test's own chdirAndRestore below (needed for the tier-3 isolation this test DOES care about) moves CWD to a hermetic dir with no reachable go.mod either, so that fallback can't succeed — spuriously failing structural-floor resolution for links this test was never meant to exercise. This fixture's Requirement (landed below, DRAFT) has no such links, sidestepping the CWD dependency entirely while still giving cmdLand a real requirement to land and a real graph to validate.
- `func TestCmdLand_AutoCrystal_SingleDomainNoMarker(t *testing.T)`
  TestCmdLand_AutoCrystal_SingleDomainNoMarker is explicit coverage for the "single domain under domains/, no active_domain recorded anywhere" branch: unlike the pre-existing TestCmdLand_AutoCrystal_WhenProjectRootHasClaudeMD (which never writes a marker at all — same shape, but this test names the case explicitly and additionally confirms the marker file itself may be entirely ABSENT, not just silent), a lone domain under \<root>/domains/ is unambiguous and must still auto-write even with zero recorded preference.
- `func TestCmdLand_AutoCrystal_WhenLandingDomainIsActive(t *testing.T)`
  TestCmdLand_AutoCrystal_WhenLandingDomainIsActive is the positive counterpart to the test above, in a genuine multi-domain project (not the single-domain shortcut): two domains exist under one project root, the marker names hotam-spec-self as active, and landing hotam-spec-self itself must still auto-write the root crystal exactly as task #134 intended. This proves the fix's "matches the active domain" branch actually fires, not just the single-domain unambiguous shortcut.
- `func TestCmdLand_AutoCrystal_WhenProjectRootHasClaudeMD(t *testing.T)`
  TestCmdLand_AutoCrystal_WhenProjectRootHasClaudeMD is the positive case for the fix (review-6 R6-d): `hotam land` WITHOUT --claude-md, against a domain whose project root already carries a root CLAUDE.md, must auto-regenerate CLAUDE.md/AGENTS.md/GEMINI.md — closing the gap where docs/gen/*.md was fresh but the boot crystal an agent reads was stale. Without the fix, resolveClaudeMDPath does not exist and the stale sentinel bytes survive land untouched (this test FAILS on the pre-fix code).
- `func TestCmdLand_ExplicitClaudeMD_OverridesAutoDetect(t *testing.T)`
  TestCmdLand_ExplicitClaudeMD_OverridesAutoDetect proves the operator override still wins: even when a root CLAUDE.md exists (so auto-detect WOULD fire), an explicit --claude-md points land at a DIFFERENT path and leaves the auto-detected crystal untouched. Without resolveClaudeMDPath's explicit-wins branch this would write to the wrong place.
- `func TestCmdLand_FreshDisciplineFullProject_DoesNotRollBack(t *testing.T)`
  TestCmdLand_FreshDisciplineFullProject_DoesNotRollBack reproduces the init-project defect: a fresh `hotam init-project` scaffold (discipline "full" by default) is born with docs/gen/SPEC.md containing an empty-graph notice, and the very first `hotam land` — even a trivial Stakeholder proposal — used to roll back, because land's gen-spec pass rendered with includeSpec=false, so SPEC.md was left describing the pre-land graph while the graph had moved; the post-land all-violations run then reported check_spec_md_current. Land must re-render SPEC.md on such domains the same way sync-domain does, so the first land succeeds.
- `func TestCmdLand_GenSpecFailure_RollsBackGraphJSON(t *testing.T)`
  TestCmdLand_GenSpecFailure_RollsBackGraphJSON enforces R-land-is-transactional.
- `func TestCmdLand_InvalidProposalAppliesNothing(t *testing.T)`
  TestCmdLand_InvalidProposalAppliesNothing proves step (a) failing stops the pipeline before gen-spec or all-violations run — an unparsable proposal must not silently regenerate docs from an unmodified graph and report success.
- `func TestCmdLand_MissingRequiredFlags(t *testing.T)`
  TestCmdLand_MissingRequiredFlags mirrors apply-proposal's own flag validation (land shares the same --domain/--today contract for step 1).
- `func TestCmdLand_NoAutoCrystal_WhenLandingDomainIsNotActive(t *testing.T)`
  TestCmdLand_NoAutoCrystal_WhenLandingDomainIsNotActive is the R7-b regression test (review-7 finding: task #134's resolveClaudeMDPath auto- wrote the root crystal for ANY domain linked to a convention-carrying project root, never checking whether that domain was the marker's recorded active_domain — so landing a non-active domain silently hijacked the root crystal's identity). Two domains exist under one project root; the marker records "hotam-spec-self" as active; landing the OTHER domain ("second") without --claude-md must leave the root CLAUDE.md byte-identical to its pre-land content. This test FAILS on the pre-fix code (which does not consult the active domain at all).  Task A2 extends the assertion: landing a non-active consumer domain must now write its OWN LOCAL crystal at \<secondDomainDir>/CLAUDE.md (the systematic default that previously required --claude-md), NOT hijack the root crystal. The positive local-crystal assertions at the end prove the new default fires; the root-untouched assertions above prove it is not a root hijack.
- `func TestCmdLand_NoAutoCrystal_WhenNoProjectRootConvention(t *testing.T)`
  TestCmdLand_NoAutoCrystal_WhenNoProjectRootConvention is the negative case: a domain NOT linked to any project-root convention (no CLAUDE.md, no .hotam-spec-project marker at the resolved root) must NOT spontaneously create a crystal when --claude-md is omitted. Guards against over-eager writes into bare/isolated domains. Without the fix this passes trivially; it must KEEP passing with the fix.
- `func TestCmdLand_SuccessPathDoesNotRollBack(t *testing.T)`
  TestCmdLand_SuccessPathDoesNotRollBack is the regression guard for the transactional refactor: the happy path (no failures) must still land the new node into BOTH graph.json and the rendered docs, and must NOT trigger a spurious rollback (graph.lock stays in place). This would FAIL if the refactor accidentally rolled back on success.
- `func TestResolveClaudeMDPath(t *testing.T)`
  TestResolveClaudeMDPath unit-tests the helper directly across every branch: explicit override, CLAUDE.md-present, marker-present (no CLAUDE.md), and the no-convention negative. Each case uses a domains-parented domainDir so repoRootForDomain tier-1 resolves to a test-controlled root (no CWD leak).
- `func TestRollbackLand_RestoresFilesAndRegeneratesDocs(t *testing.T)`
  TestRollbackLand_RestoresFilesAndRegeneratesDocs mirrors the rollback after the all-violations step: apply succeeded, docs were already regenerated from the new graph, and the snapshot must put both back.

## `cmd/hotam/language_freshness_wiring.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/mirror.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/mirror_accept.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/mirror_accept_test.go`

пакет `main`

**Функции:**

- `func TestAcceptanceBatchBindsWordsToThePair(t *testing.T)`
  TestAcceptanceBatchBindsWordsToThePair proves what an acceptance records and what it refuses: a SIGNED entry at the acceptance stage per requirement, with the person's words verbatim, their stakeholder id, a run named after the date and the current pair hash as evidence; and a refusal for someone who is not a stakeholder, for empty words, for an unknown or REJECTED requirement, for a missing shown hash, and for one the pair has moved away from.
- `func TestAcceptanceLinesInTodoAndBand(t *testing.T)`
  TestAcceptanceLinesInTodoAndBand proves how acceptance reads: a domain with no acceptance gets one hint in mirror todo and nothing in the what-now band; once it is accepting, both name the atoms not accepted and the acceptances changed since, each with what to do next.

## `cmd/hotam/mirror_test.go`

пакет `main`

**Функции:**

- `func TestCmdMirrorTodoAndWhatNowBand(t *testing.T)`
  TestCmdMirrorTodoAndWhatNowBand proves that the agent sees where reading is owed without asking: `mirror todo` lists the self domain's atoms nobody has read, what-now repeats them in a band outside the diagnosis, and a reading that found the phrase and the code apart becomes a question for the analyst.
- `func TestCmdMirror_RecordsReadingAndGoesStaleWhenClaimChanges(t *testing.T)`
  Not parallel: captureStdout mutates process-global os.Stdout.
- `func TestReadingLinesInTodoAndBand(t *testing.T)`
  TestReadingLinesInTodoAndBand proves, in process and without a domain, what mirror todo and the what-now band say for each kind of owed reading: unread and stale atoms, questions for the analyst and pairs that cannot be fingerprinted, each named by its id; and that nothing owed shows no band.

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

## `cmd/hotam/status_test.go`

пакет `main`

**Функции:**

- `func TestBuildStatusReport_MatchesOnRealDomain(t *testing.T)`
  TestBuildStatusReport_MatchesOnRealDomain runs the same cross-check as above but against the real hotam-spec-self domain graph, so the consistency guarantee holds on production-shaped data, not just the small synthetic fixture.
- `func TestBuildStatusReport_MatchesWhatNowDueAllViolations(t *testing.T)`
  TestBuildStatusReport_MatchesWhatNowDueAllViolations is the real regression protection this command exists to guard: it independently calls the exact functions what-now (diagnose.DiagnoseSignals), due (freshness.ClassifyGraph), and all-violations (invariants.AllViolations) call on the SAME loaded graph, and asserts buildStatusReport's numbers agree field-by-field. If status's aggregation ever drifts from the sources it composes over — a copy-pasted definition of "closeable debt" that diverges, a different freshness window — this test catches it, not a human spot-checking output.
- `func TestCmdStatus_JSONFlagNoPanic(t *testing.T)`
  TestCmdStatus_JSONFlagNoPanic verifies the --json branch also runs clean.
- `func TestCmdStatus_SmokeNoPanicOnRealDomain(t *testing.T)`
  TestCmdStatus_SmokeNoPanicOnRealDomain verifies the command runs end to end (flag parsing, domain resolution, graph load, human-readable render) against the real hotam-spec-self domain without error, and that status always exits nil (never gates) exactly like due/inspect/confront.
- `func TestFormatStatusReport_ContainsLabeledLines(t *testing.T)`
  TestFormatStatusReport_ContainsLabeledLines verifies the human-readable rendering has one clearly labeled line per field an agent would otherwise have to gather from three separate command outputs.
- `func TestStatusReport_JSONRoundTrips(t *testing.T)`
  TestStatusReport_JSONRoundTrips verifies the JSON encoding uses the exact flat field names an agent is told to expect (top_action, settled_count, enforced_count, closeable_debt_count, overdue_count, never_reviewed_count, violation_count, node_count) and that a round trip preserves values.

## `cmd/hotam/sync_common.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_domain.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_domain_test.go`

пакет `main`

**Функции:**

- `func TestCmdSyncDomain_BrokenRegistrydumpSubprocessSurfacesRealError(t *testing.T)`
  TestCmdSyncDomain_BrokenRegistrydumpSubprocessSurfacesRealError proves a registrydump program that fails to compile/run surfaces a specific, diagnosable error — not a silent empty merge. The fixture's spec/requirements.go is corrupted with a syntax error AFTER the fixture was otherwise fully scaffolded (compilable), so runRegistryDump's `go run` subprocess genuinely fails.
- `func TestCmdSyncDomain_DryRunNeverWrites(t *testing.T)`
  TestCmdSyncDomain_DryRunNeverWrites proves a dry-run against a fresh consumer-domain fixture (registry entry ADDED, graph starts with none of it) prints the SyncReport + diff-hash and leaves graph.json byte-identical to what was on disk before the call.
- `func TestCmdSyncDomain_FullRoundTrip(t *testing.T)`
  TestCmdSyncDomain_FullRoundTrip is the primary e2e scenario: dry-run -> extract hash -> confirm-hash -> the graph is really written with the expected ADDED entry, docs regenerated, and all-violations clean afterward — proving the full registrydump subprocess bridge (a REAL `go run ./registrydump` inside the fixture's own spec/ module) end to end.
- `func TestCmdSyncDomain_HashMismatchRefusesAndDoesNotWrite(t *testing.T)`
  TestCmdSyncDomain_HashMismatchRefusesAndDoesNotWrite mirrors TestCmdSyncSelf_HashMismatchRefusesAndDoesNotWrite: a stale/incorrect --confirm-hash must refuse and leave the graph untouched.
- `func TestCmdSyncDomain_MissingRegistrydumpIsClearError(t *testing.T)`
  TestCmdSyncDomain_MissingRegistrydumpIsClearError proves gate 0's second failure mode: a spec/ module that exists but has no registrydump/ program yet (vendor-ontology ran, scaffold-registrydump did not) gets a specific error naming the missing scaffold step.
- `func TestCmdSyncDomain_MissingSpecDirIsClearError(t *testing.T)`
  TestCmdSyncDomain_MissingSpecDirIsClearError proves gate 0's first failure mode: a domain with no spec/ tree at all gets a specific, actionable error naming what's missing — never a silent empty-registry "nothing to sync".
- `func TestCmdSyncDomain_SubprocessSmoke(t *testing.T)`
  TestCmdSyncDomain_SubprocessSmoke is a light real-binary smoke test, mirroring TestCmdSyncSelf_SubprocessSmoke: builds the shared hotam binary and runs a dry-run against the fixture as a real child process, proving the "sync-domain" wiring in main.go is correct end-to-end.
- `func TestCmdSyncDomain_WhyRoundTripSurvivesChangedSync(t *testing.T)`
  TestCmdSyncDomain_WhyRoundTripSurvivesChangedSync is task #390's (W0.3) dedicated regression test: it reproduces exactly the data-loss scenario the resolver flagged. Before this task's fix, internal/ontology/canon/requirement.go (the vendored Requirement mirror a consumer domain's spec/ module actually compiles against) had NO Why field at all, so a domain that had a hand-written Why on a requirement BEFORE adopting requirements_authority:"code" could never express that Why in spec/requirements.go — the type simply had no such field — and the very first `hotam sync-domain` would silently overwrite the graph's Why with the zero value "" (Why is a STRUCTURAL field per internal/selfspec/merge.go's MergeIntoGraph/SyncGraph, wholesale-replaced from the registry on every sync, so there was no way for the old hand-written value to survive).  This test proves the fixed round trip end to end, through the REAL module-boundary bridge (registrydump subprocess, not an in-process shortcut): sync-domain CREATES R-fixture-one with an explicit, non-empty Why (simulating a domain author who, now that the field compiles, writes a real rationale from day one); a second sync-domain pass — after the fixture's spec/requirements.go is rewritten with a DIFFERENT Why, the same way a domain author would edit their own authored rationale — must carry that NEW Why into the already-existing graph node (the CHANGED path, StructuralFieldDiffs/SyncGraph), never falling back to "" and never silently keeping the stale first value.
- `func TestDomainRegistryFromSubprocess_DuplicateIDIsClearError(t *testing.T)`
  TestDomainRegistryFromSubprocess_DuplicateIDIsClearError proves a registrydump program that (incorrectly) emits two entries with the same ID surfaces MustRegister's panic as a normal error path, not a crash — this exercises domainRegistryFromSubprocess's own reg.MustRegister loop directly via a hand-crafted duplicate-ID JSON array (a real registrydump built from a real hotamontology.Registry can never itself emit a duplicate, since MustRegister panics at REGISTRATION time inside the subprocess — so this simulates a hypothetically malformed dump instead of depending on an unreachable subprocess state).
- `func TestDomainRegistryFromSubprocess_EmptyRegistryStillSucceeds(t *testing.T)`
  TestDomainRegistryFromSubprocess_EmptyRegistryStillSucceeds proves an EMPTY (but well-formed, valid JSON "[]") registrydump output is not confused with a subprocess FAILURE — json.Marshal(nil slice) legitimately prints "null", and both "null" and "[]" must decode to a zero-entry registry without error, distinctly from the actual-failure paths (missing spec/, missing registrydump/, non-zero exit, invalid JSON) covered above.
- `func TestDomainRegistryFromSubprocess_InvalidJSONIsClearError(t *testing.T)`
  TestDomainRegistryFromSubprocess_InvalidJSONIsClearError proves a registrydump program that runs successfully (exit 0) but prints non-JSON garbage is a clear, specific error, not a silent empty merge.
- `func TestDomainRegistryFromSubprocess_RealFixture(t *testing.T)`
  TestDomainRegistryFromSubprocess_RealFixture proves gate 0's happy path directly: given a fully scaffolded fixture, domainRegistryFromSubprocess returns a registry containing exactly the fixture's one entry, with the exact structural field values the fixture's spec/requirements.go declared.
- `func TestDomainRegistryFromSubprocess_SubprocessExitFailureIsClearError(t *testing.T)`
  TestDomainRegistryFromSubprocess_SubprocessExitFailureIsClearError proves a registrydump program that exits non-zero surfaces a specific, diagnosable error naming the failure — not an empty registry.
- `func TestSyncDomainResult_JSONShape(t *testing.T)`
  TestSyncDomainResult_JSONShape is a light structural check that newSyncResult's JSON envelope round-trips through encoding/json — primarily a compile-time/shape guard for the --json flag.
- `func TestSyncDomain_WritesOnlyWhatWasShown(t *testing.T)`

## `cmd/hotam/sync_lost.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/sync_lost_test.go`

пакет `main`

**Функции:**

- `func TestExternal_RenamedTypeKeepsItsRequirements(t *testing.T)`
  The printed entries work as they are: rename a type, paste them, sync once.
- `func TestRenamedTypeIsReportedWhole(t *testing.T)`
- `func TestSuccessorIsNotGuessed(t *testing.T)`
- `func TestSync_LostRequirementIsRefusedThenKeptRejected(t *testing.T)`
  TestSync_LostRequirementIsRefusedThenKeptRejected enforces R-rejected-preserved-not-deleted.

## `cmd/hotam/upgrade.go`

пакет `main`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `cmd/hotam/upgrade_test.go`

пакет `main`

**Функции:**

- `func TestCmdUpgrade_EndToEnd(t *testing.T)`
  TestCmdUpgrade_EndToEnd drives the full command (flag parsing + final all-violations print) against the stale fixture: it must return nil (the violation count is printed output, never an error) and print the summary plus the violation ledger.
- `func TestUpgrade_DisciplineFull_ConvergesInOnePass(t *testing.T)`
  TestUpgrade_DisciplineFull_ConvergesInOnePass reproduces the live upgrade defect on a discipline:"full" consumer domain that has adopted the crystal convention: check_spec_md_current fires for such a domain even when docs/gen/SPEC.md is simply absent (spec_md_current.go's F3 branch), and the resident crystal's LIVE-STATE embeds the violation snapshot of the render that produced it. upgrade used to call genSpec with includeSpec=false, so ONE pass left SPEC.md missing (and a crystal disagreeing with a fresh render); only a SECOND run converged. The fix passes specRenderNeeded — the same gate `hotam land` uses — so the first upgrade must leave the domain at ZERO violations, and a second run must be a byte-level no-op.
- `func TestUpgrade_Idempotent(t *testing.T)`
  TestUpgrade_Idempotent proves a second upgrade run changes nothing: the upgrade-owned files keep their mtimes (write-if-changed) and the whole domain tree stays byte-identical. (docs/gen mtimes DO move — genSpec, the shared generator `hotam gen-spec` uses, rewrites unconditionally — which is why idempotency is asserted on bytes for the full tree and on mtime only for upgrade's own writes.)
- `func TestUpgrade_KeepsHandModifiedRegistrydump(t *testing.T)`
  TestUpgrade_KeepsHandModifiedRegistrydump proves a registrydump whose engine banner was stripped (hand-modified) is left byte-identical and reported as kept — the upgrade must not silently discard hand edits.
- `func TestUpgrade_NoSpecTree(t *testing.T)`
  TestUpgrade_NoSpecTree proves a domain with no spec/ tree at all upgrades cleanly: vendoring is skipped (not an error) and docs are still regenerated.
- `func TestUpgrade_RefreshesEngineCopiesAndKeepsAuthoredCode(t *testing.T)`
- `func TestUpgrade_RefreshesStaleVendoredCopies(t *testing.T)`
  TestUpgrade_RefreshesStaleVendoredCopies proves the happy path: a domain with stale vendored recorder/ontology copies and a stale engine-generated registrydump comes out byte-identical to canon again after one upgrade.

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

## `internal/freshness/atoms_test.go`

пакет `freshness`

**Функции:**

- `func TestAtomReviewDueSoon(t *testing.T)`
- `func TestAtomReviewDueSoonWindow(t *testing.T)`
- `func TestAtomReviewGuarded(t *testing.T)`
- `func TestAtomReviewNeverReviewed(t *testing.T)`
- `func TestAtomReviewOverdue(t *testing.T)`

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

## `internal/gaps/gaps_test.go`

пакет `gaps`

**Функции:**

- `func TestBuildModelMap(t *testing.T)`
- `func TestCollect_FullExamplesLeaveNoHint(t *testing.T)`
- `func TestCollect_HintsWhatTheExamplesLeaveOut(t *testing.T)`
- `func TestCollect_NonAtomDomainIsANote(t *testing.T)`
- `func TestCollect_SelectsByIDAndByChange(t *testing.T)`
- `func TestInvariantMarker(t *testing.T)`
- `func TestModelMap_AsksForTheStateNoExampleShows(t *testing.T)`
  The static map runs no test, so this story holds in a nested run as well.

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

## `internal/gate/spec_analyst_test.go`

пакет `gate`

**Функции:**

- `func TestAnalystCellReadsValuesInTheReadersTerms(t *testing.T)`
- `func TestAnalystPageGroupsRulesByObjectWithExamples(t *testing.T)`
- `func TestAnalystPageKeepsSectionedSpecificationFlat(t *testing.T)`

## `internal/gate/spec_localized_atom_test.go`

пакет `gate`

**Функции:**

- `func TestLocalizedGivenSingleLanguagePrimaryText(t *testing.T)`
- `func TestRenderSpecStepsLegacySubjectBytes(t *testing.T)`
- `func TestRenderSpecStepsMissingLocalizedAtomLanguage(t *testing.T)`
- `func TestRenderSpecStepsScenarioEqReadsAsThen(t *testing.T)`
- `func TestSpecLocalizedAtomSteps(t *testing.T)`

## `internal/gate/spec_normative.go`

пакет `gate`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/generator/constitution_entities_framework_repomap_test.go`

пакет `generator`

**Функции:**

- `func TestBuildConstitution_ByteIdenticalToFixture(t *testing.T)`
- `func TestBuildEntities_ByteIdenticalToFixture(t *testing.T)`
- `func TestBuildModels_ByteIdenticalToFixture(t *testing.T)`
- `func TestBuildPipeline_ByteIdenticalToFixture(t *testing.T)`
- `func TestBuildTraceability_ByteIdenticalToFixture(t *testing.T)`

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

## `internal/generator/pipeline_livestate_test.go`

пакет `generator`

**Функции:**

- `func TestBuildPipeline_LiveStateOmittedWhenNoOrderAndNoConflicts(t *testing.T)`
  TestBuildPipeline_LiveStateOmittedWhenNoOrderAndNoConflicts is the honest no-op guarantee: a domain with no declared gate_stage_order (order == nil) AND zero Conflicts gets NOTHING rendered by renderPipelineLiveState (nil, not an empty-but-present header) -- so BuildPipeline's overall output for such a domain stays byte-identical to before this section existed.
- `func TestBuildPipeline_LiveStateOmittedWhenOrderEmptyButHasConflicts(t *testing.T)`
  TestBuildPipeline_LiveStateOmittedWhenOrderEmptyButHasConflicts ensures the "OR" in "order empty AND no conflicts" is exercised the other way: a domain with declared Conflicts but no gate_stage_order still renders the Conflicts line (no gate lines), never omits the whole section.
- `func TestBuildPipeline_LiveStateRendersDedupedGateTallyAndConflictLifecycle(t *testing.T)`
  TestBuildPipeline_LiveStateRendersDedupedGateTallyAndConflictLifecycle is the task #331 (R4-process-why) core-fix test: a synthetic graph carrying (a) a Requirement with a SUPERSEDED DEFERRED gate_signoffs entry followed by a later SIGNED entry for the SAME requirement+stage — proving renderPipelineLiveState flows through graphfacts' last-entry-per- requirement-per-stage dedup rule rather than double-counting both entries (the exact double-count bug class this session already fixed once, see internal/graphfacts/facts.go's lastSignoffAtStage doc comment) — and (b) three Conflicts, one of each lifecycle class (DECIDED/HELD/UNRESOLVED), so the Conflicts line's tally is provably not a hardcoded/accidental total.
- `func TestBuildPipeline_NoOpGraphByteIdenticalWithoutLiveState(t *testing.T)`
  TestBuildPipeline_NoOpGraphByteIdenticalWithoutLiveState proves BuildPipeline's own no-op case end to end (not just renderPipelineLiveState in isolation): a graph with no gate_stage_order and no Conflicts renders a PIPELINE.md with NO "## Live state" section at all, and is byte-identical to a hand-verified expectation of what BuildPipeline produced before this task's change (the intro banner/header block through the first "## Process" heading, unchanged).

## `internal/generator/scenario_traceability_test.go`

пакет `generator`

**Функции:**

- `func TestBuildCoverage_DisciplineExemptSection_AbsentForNonDisciplineFull(t *testing.T)`
  TestBuildCoverage_DisciplineExemptSection_AbsentForNonDisciplineFull proves the matching honest-no-op: for a domain that has NOT opted into discipline:full, the section MUST NOT appear at all (the exemption is dormant there). This is the same graph as the discipline:full test above, only the Discipline field differs -- so the contrast is exactly the opt-in boundary.
- `func TestBuildCoverage_DisciplineExemptSection_ListsExemptedInDisciplineFull(t *testing.T)`
  TestBuildCoverage_DisciplineExemptSection_ListsExemptedInDisciplineFull proves that for a discipline:full domain the new section is rendered, AND its table lists EXACTLY the SETTLED+INHERENTLY_PROSE+no-carrier subset (R-prose-no-carrier) -- NOT the INHERENTLY_PROSE requirement that has a carrier (R-prose-with-engine), and NOT the ordinary ENFORCEABLE no-carrier requirement (R-ordinary-no-carrier). This is the visibility contract for check_settled_requires_scenario's INHERENTLY_PROSE exemption.
- `func TestBuildCoverage_LayerTable_ReportsScenarioCount(t *testing.T)`
  TestBuildCoverage_LayerTable_ReportsScenarioCount proves the Layer table's new "scenarios" column (the fifth rung, the scenario-spec design) reports the same count the ratchet section's "withScenario" number does, for a domain whose authored spec/ tree is non-empty (this fixture's model/impl.go), so both surfaces of the same underlying count agree.
- `func TestBuildCoverage_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput(t *testing.T)`
  TestBuildCoverage_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput mirrors TestBuildTraceability_ModeIndependent_...: running the same real go-test recording pass a `gen-spec --spec` invocation would perform (CollectSpecRows/ScenarioVerdictsFromRows -- still real, live APIs used to render SPEC.md itself) has ZERO effect on BuildCoverage's own output, because BuildCoverage no longer accepts or consumes that data at all -- the ratchet counter is always the AST-only signal.
- `func TestBuildCoverage_NoVerifiedByAtAll_RatchetIsEmpty(t *testing.T)`
  TestBuildCoverage_NoVerifiedByAtAll_RatchetIsEmpty proves a domain with no SETTLED+verified_by requirement at all reports a calm, honest "nothing to count" ratchet rather than a misleading 0/0-looks-like-100%.
- `func TestBuildCoverage_ScenarioRatchet_ASTOnlyByDefault(t *testing.T)`
  TestBuildCoverage_ScenarioRatchet_ASTOnlyByDefault proves COVERAGE.md's ratchet counter computes from the same cheap AST signal by default: R-spec-narrated counts as "with scenario" (narrated), R-scenario-plain counts as still in the ratchet tail (verified_by exists, but its test does not call hotamspec.NewScenario), and R-scenario-no-carrier (no verified_by at all) is NOT counted in the ratchet at all -- it is roadmap debt, a distinct bucket.
- `func TestBuildTraceability_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput(t *testing.T)`
  TestBuildTraceability_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput proves the actual property this task's fix depends on: running the SAME real go-test recording pass a `gen-spec --spec` invocation would perform (CollectSpecRows/ScenarioVerdictsFromRows -- still real, live APIs used to render SPEC.md itself) has ZERO effect on BuildTraceability's own output, because BuildTraceability no longer accepts or consumes that data at all. This replaces the former "verdict overlay" test this fix removed: instead of asserting an overlay renders correctly, it now asserts no such overlay exists to render.
- `func TestBuildTraceability_ScenarioColumnIsASTOnly(t *testing.T)`
  TestBuildTraceability_ScenarioColumnIsASTOnly proves BuildTraceability's scenario column is ALWAYS the cheap AST scan (gate.ResolveSpecTest's HasScenario) alone, WITHOUT ever invoking `go test` -- there is no verdict-overlay mode any more (continuing task #317: `hotam land`'s own routine regeneration always calls plain BuildTraceability, so any --spec-shaped rendering would be inherently unstable, silently reverted by the very next `hotam land`; see TestGenSpec_SharedProjectionsModeIndependent for the end-to-end regression this property backs). A plain (non-scenario) verified_by test must NOT be tagged.
- `func TestBuildTraceability_ScenarioColumn_ByteIdenticalAcrossRuns(t *testing.T)`
  TestBuildTraceability_ScenarioColumn_ByteIdenticalAcrossRuns proves the AST-only scenario column is exactly as byte-identical-across-runs as every other cheap projection this package generates -- no incidental nondeterminism (map iteration order, etc.) leaked in by the new column.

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

## `internal/invariants/authored_links.go`

пакет `invariants`

**Функции:**

- `func HonoredSkipWarnings(g *ontology.Graph) []Violation`
  HonoredSkipWarnings reports every verified_by entry whose RunVerifiedByTest call was honored-Skipped (the recursion guard fired: this process is already nested inside a `go test` subprocess RunVerifiedByTest itself spawned -- see gate.recursionGuardEnv's doc comment) as a NON-BLOCKING advisory Violation-shaped warning, never as a blocking violation -- checkVerifiedByTestPasses (the actual gate) deliberately does NOT report a Skipped entry as a violation, because "unproven at this nesting level" is not the same claim as "proven false", and the outer, non-nested process that set the guard is the one that actually proves it.  Exists because a Skipped result used to be COMPLETELY SILENT at the all-violations level (@fh's "honored-skip must not be silent" re-review, NEW-1 second half): a clean "0 violations -- graph clean" run looked byte-identical whether every verified_by entry was actually proven, or some were silently deferred to an outer process that may or may not exist. Callers (cmd/hotam's all-violations, in its non-blocking ADVISORY section alongside diagnose.ReflectOrphanEntityType) surface this list to the operator so a skip is always visible, never indistinguishable from a real proof. In normal top-level `hotam` operation this list is always empty (cmd/hotam's main() unconditionally clears the inherited guard env before any subcommand runs -- see gate.ClearInheritedRecursionGuard), so a non-empty result here is itself diagnostic: something set the guard env in THIS process's own environment before all-violations began, which is only expected for a genuine nested `go test` child, never a top-level CLI invocation.

## `internal/invariants/authored_links_test.go`

пакет `invariants`

**Функции:**

- `func TestAuthoredLinkChecks_RealHotamDevGraph_ZeroViolations(t *testing.T)`
- `func TestAuthoredLinkChecks_RealHotamSpecSelfGraph_ZeroViolations(t *testing.T)`
- `func TestAuthoredOnlyEnforcedRequirement_PassesFullAllViolations(t *testing.T)`
  TestAuthoredOnlyEnforcedRequirement_PassesFullAllViolations is the coordinator's acceptance test: build a domain fixture with a REAL authored-only ENFORCED requirement (implemented_by + verified_by pointing at real spec/model/*.go + *_test.go files written under g.DomainDir, enforced_by deliberately empty) and run the FULL invariants.AllViolations sweep against it -- not just the new gate, not just check_enforced_names_invariant in isolation, but every registered invariant. This proves an authored-only ENFORCED requirement is not merely tolerated by the disjunctive gate in isolation, but survives the entire mechanical checking pipeline (every registered invariant) with zero violations, which is exactly the guarantee the authored-spec pilot (#224) needs before it can land its first authored-only ENFORCED requirement. The fixture carries a real go.mod at domainDir (mirroring the authored-spec design's "acme-spec" module convention for an ordinary domain's spec/ tree) so check_verified_by_test_passes (internal/gate's RunVerifiedByTest, @fh finding F1) can actually compile and run TestNewRisk_RejectsMissingOwner via `go test`, not just resolve it by AST shape -- without a real module this check would report an infrastructure violation ("no go.mod found"), which would defeat the point of this being the FULL-sweep zero-violations acceptance test.
- `func TestCheckEnforcedNamesInvariant_FiresWhenAuthoredPathAlsoEmpty(t *testing.T)`
  TestCheckEnforcedNamesInvariant_FiresWhenAuthoredPathAlsoEmpty is the negative-half regression: with NEITHER mechanism present (enforced_by empty AND authored path incomplete/empty), the OLD check must still fire -- proving the fix narrowed the exemption to the authored path specifically, it did not just silence the check.
- `func TestCheckEnforcedNamesInvariant_OKAuthoredOnlyMechanism(t *testing.T)`
  TestCheckEnforcedNamesInvariant_OKAuthoredOnlyMechanism is the direct regression test: enforced_by empty, implemented_by+verified_by both set -> NO violation from the OLD check (it must recognize the authored path, not just the engine path).
- `func TestCheckEnforcedRequiresEnforcerOrAuthoredLink_MUTATION_NeitherMechanismFires(t *testing.T)`
  TestCheckEnforcedRequiresEnforcerOrAuthoredLink_MUTATION_NeitherMechanismFires is the break->fix proof for the disjunctive gate itself: an ENFORCED requirement with NEITHER mechanism fires; adding only implemented_by is still not enough (must have BOTH implemented_by and verified_by for the authored path); adding verified_by too clears it.
- `func TestCheckEnforcedRequiresEnforcerOrAuthoredLink_OKAuthoredMechanism(t *testing.T)`
- `func TestCheckEnforcedRequiresEnforcerOrAuthoredLink_OKEngineMechanism(t *testing.T)`
- `func TestCheckEnforcedRequiresEnforcerOrAuthoredLink_SkipsNonSettledOrNonEnforced(t *testing.T)`
- `func TestCheckImplementedBySymbolResolvable_FiresOnMalformedEntry(t *testing.T)`
- `func TestCheckImplementedBySymbolResolvable_LegitimateSpecReference_StillOK(t *testing.T)`
  TestCheckImplementedBySymbolResolvable_LegitimateSpecReference_StillOK is the companion proof that the F2 scope gate does NOT break the legitimate pilot shape: a normal "spec/model/risk.go:NewRisk" entry keeps resolving to zero violations.
- `func TestCheckImplementedBySymbolResolvable_MUTATION_StalenessRoundTrip(t *testing.T)`
  TestCheckImplementedBySymbolResolvable_MUTATION_StalenessRoundTrip is the break->fix mutation proof for R-authored-spec-links-mechanically-checked's structural floor: an implemented_by entry pointing at a symbol that exists passes; deleting the symbol (simulating a rename that orphans the reference) makes the check fire; restoring the symbol makes it pass again. The soft->stale(red)->fresh(green) round-trip MUST stay intact -- it is the one signal an AST-only resolvable check can never fake, and the coverage-proof gate (check_scenario_executes_impl) relies on this test actually executing checkImplementedBySymbolResolvable's lines three times across the mutation.  Rewritten onto the hotamspec scenario recorder (task W3.1 self-example -- the recorder describing itself: this test PROVES the mechanical link check while narrating that proof as a Given/When/Then scenario). A plain `go test` run is PURE ASSERTS, byte-identical in enforcement to the hand-rolled version it replaces: every s.Then still asserts through t.Errorf exactly as the old bare `if len(vs) != 0 { t.Fatalf }` did; the only added surface is the narrative steps that become the source of generated SPEC.md prose.
- `func TestCheckImplementedBySymbolResolvable_MethodResolves(t *testing.T)`
  TestCheckImplementedBySymbolResolvable_MethodResolves proves methods (fn.Recv != nil) resolve for implemented_by -- unlike the engine-side Test*-scan machinery, which deliberately skips methods.
- `func TestCheckImplementedBySymbolResolvable_NoOpWhenEmpty(t *testing.T)`
- `func TestCheckImplementedBySymbolResolvable_OK(t *testing.T)`
- `func TestCheckImplementedBySymbolResolvable_ParentTraversal_Fires(t *testing.T)`
  TestCheckImplementedBySymbolResolvable_ParentTraversal_Fires is the direct check-level reproduction of @fh Probe D: a non-self-hosting domain (acme- shaped: DomainDir with a spec/ tree, SelfHosting=false) declaring implemented_by "../HotamSpec/internal/ontology/lifecycle.go:Lifecycle" used to resolve cleanly (0 violations) because the resolver just joined the path onto domainDir with no scope check. It must now fire.
- `func TestCheckImplementedBySymbolResolvable_SelfHosting_ParentTraversal_Fires(t *testing.T)`
  TestCheckImplementedBySymbolResolvable_SelfHosting_ParentTraversal_Fires proves the self-hosting path is equally hardened: an implemented_by entry that climbs out of the engine repository root via ".." must fire even though self-hosting has no required "spec/" prefix.
- `func TestCheckVerifiedByNoUnrelatedReuse_MUTATION_UnrelatedReuseRoundTrip(t *testing.T)`
  TestCheckVerifiedByNoUnrelatedReuse_MUTATION_UnrelatedReuseRoundTrip is the break->fix mutation proof for the reuse-detector: the same verified_by entry cited by two UNRELATED requirements fires on both; linking them via a Relation clears the violation; removing the second citation entirely also clears it.
- `func TestCheckVerifiedByNoUnrelatedReuse_OKSingleCitation(t *testing.T)`
- `func TestCheckVerifiedByNoUnrelatedReuse_RelationTargetDirectionInsensitive(t *testing.T)`
- `func TestCheckVerifiedByTestHasTeeth_EmptyLoop_Fires(t *testing.T)`
  TestCheckVerifiedByTestHasTeeth_EmptyLoop_Fires is the check-level reproduction of @fh Probe A: a verified_by test whose body is only an empty loop (no real assertion) used to pass check_verified_by_test_has_teeth because any bare for/if/switch counted as "teeth" by shape. It must now fire.
- `func TestCheckVerifiedByTestHasTeeth_MUTATION_VacuousRoundTrip(t *testing.T)`
  TestCheckVerifiedByTestHasTeeth_MUTATION_VacuousRoundTrip is the break->fix proof for the ENFORCED-gate anti-vacuousness PROHIBITION (the real successor to the honest no-op checkEnforcedByTestHasTeeth): a t.Log-only body fires; replacing it with a real assertion clears it.
- `func TestCheckVerifiedByTestHasTeeth_OK(t *testing.T)`
- `func TestCheckVerifiedByTestHasTeeth_RealAssertion_StillOK(t *testing.T)`
  TestCheckVerifiedByTestHasTeeth_RealAssertion_StillOK is the companion proof that the F3 hardening does not break a real, honestly-asserting verified_by test.
- `func TestCheckVerifiedByTestHasTeeth_SkipsUnresolvedEntries(t *testing.T)`
- `func TestCheckVerifiedByTestNoSkip_ConditionalSkipDoesNotFire(t *testing.T)`
- `func TestCheckVerifiedByTestNoSkip_ConditionalTestingShortSkip_StillOK(t *testing.T)`
  TestCheckVerifiedByTestNoSkip_ConditionalTestingShortSkip_StillOK is the companion non-regression proof: the genuine testing.Short() idiom must still pass check_verified_by_test_no_skip after the F3 hardening.
- `func TestCheckVerifiedByTestNoSkip_IfTrueSkip_Fires(t *testing.T)`
  TestCheckVerifiedByTestNoSkip_IfTrueSkip_Fires is the check-level reproduction of @fh Probe A's second half: `if true { t.Skip(...) }` used to slip past check_verified_by_test_no_skip because the skip was not a direct top-level statement. It must now fire.
- `func TestCheckVerifiedByTestNoSkip_MUTATION_SkipRoundTrip(t *testing.T)`
  TestCheckVerifiedByTestNoSkip_MUTATION_SkipRoundTrip is the break->fix proof: adding an unconditional top-level t.Skip fires; removing it clears the violation.
- `func TestCheckVerifiedByTestNoSkip_OK(t *testing.T)`
- `func TestCheckVerifiedByTestResolvable_FiresOnNonTestPrefixedName(t *testing.T)`
- `func TestCheckVerifiedByTestResolvable_MUTATION_StalenessRoundTrip(t *testing.T)`
  TestCheckVerifiedByTestResolvable_MUTATION_StalenessRoundTrip is the break->fix proof: renaming the test out from under the reference fires the check; restoring it clears the violation.
- `func TestCheckVerifiedByTestResolvable_NoOpWhenEmpty(t *testing.T)`
- `func TestCheckVerifiedByTestResolvable_OK(t *testing.T)`
- `func TestCheckVerifiedByTestResolvable_ParentTraversal_Fires(t *testing.T)`
  TestCheckVerifiedByTestResolvable_ParentTraversal_Fires is the verified_by counterpart of the Probe D reproduction.
- `func TestHonoredSkipWarnings_MUTATION_SkipIsVisibleNotSilent(t *testing.T)`
  TestHonoredSkipWarnings_MUTATION_SkipIsVisibleNotSilent is the mutation proof for @fh's "honored-skip must not be silent" re-review: with gate.RunVerifiedByTest's own recursion guard env var (HOTAM_VERIFIED_BY_EXEC_GUARD) set on THIS test process -- simulating exactly the state a genuine nested `go test` child RunVerifiedByTest itself spawned would observe -- a real, otherwise-passing verified_by entry is Skipped rather than actually executed. Before this fix, that Skipped result was dropped on the floor entirely: checkVerifiedByTestPasses reported zero violations (correct -- Skipped is "unproven here", never a false pass or false fail) and NOTHING else in AllViolations' output ever mentioned the skip happened, so a run with every entry silently deferred looked byte-identical to a run where every entry was genuinely proven. This test proves BOTH halves of the fix: the blocking check still reports zero violations for the Skipped entry (Skip is not itself a proof failure), AND HonoredSkipWarnings now reports a non-empty, visible warning naming the requirement -- the skip is no longer invisible.
- `func TestNonSelfHostingLinks_StillResolveAgainstDomainDir(t *testing.T)`
  TestNonSelfHostingLinks_StillResolveAgainstDomainDir is the regression proof at the check level: an ordinary (non-self-hosting, SelfHosting false/zero-value) domain's implemented_by/verified_by entries keep resolving against g.DomainDir exactly as before -- the pilot domain (acme, spec/model/risk.go) is not affected by the self-hosting engine-root walk.
- `func TestSelfHostingLinks_ImplementedByAndVerifiedBy_Resolve(t *testing.T)`
  TestSelfHostingLinks_ImplementedByAndVerifiedBy_Resolve proves the self-hosting recursion at the CHECK level (not just gate.SpecRoot in isolation): a requirement on a graph with SelfHosting=true whose implemented_by/verified_by name engine-relative paths ("internal/foo.go: Bar", "internal/foo_test.go:TestBar") resolves cleanly through both check_implemented_by_symbol_resolvable and check_verified_by_test_resolvable -- zero violations -- because the checks now call gate.SpecRootForGraph(g), which walks up from g.DomainDir to the engine's go.mod for a self-hosting graph instead of joining onto domainDir.
- `func TestSelfHostingLinks_MUTATION_RemoveSymbolAndTestFlipsToViolations(t *testing.T)`
  TestSelfHostingLinks_MUTATION_RemoveSymbolAndTestFlipsToViolations is the break->fix mutation proof at the check level: remove Bar from internal/foo.go and TestBar from internal/foo_test.go (simulating engine code being renamed/deleted out from under a self-hosting implemented_by/ verified_by reference) and confirm BOTH checks flip from zero violations to firing; restoring the engine files makes them pass again.
- `func TestStructuralFloorDoesNotCatchSemanticMismatch(t *testing.T)`
  TestStructuralFloorDoesNotCatchSemanticMismatch is the carrier test for R-structural-floor-vs-mirror-audit's own claim text: the engine holds the STRUCTURAL floor (symbol/test resolves, has teeth, not vacuous, not skipped, not orphaned, not suspiciously reused) while a SEPARATE mirror audit -- a human or LLM reading (requirement claim, code+test) together -- is the only thing that can certify the cited test SEMANTICALLY proves the requirement's claim; "the engine's structural checks shall NEVER be represented, documented, or relied upon as a substitute for the mirror audit's semantic certification."  This test proves that boundary operationally, not just in prose: it wires a requirement whose CLAIM is about Risk ownership validation to a verified_by test (authoredUnrelatedArithmeticTestSrc) that is genuinely unrelated IN ITS ASSERTIONS -- it calls NewRisk (so it DOES execute the implemented_by symbol's own lines, satisfying task W2.2's coverage-proof, check_scenario_executes_impl) but then asserts a bare arithmetic fact that has nothing to do with Risk ownership -- yet passes EVERY mechanical check the engine has, INCLUDING coverage-proof (resolves, has teeth, not vacuous, not skipped, not reused, actually passes, actually executes the symbol's lines), and consequently the FULL AllViolations sweep reports ZERO violations for this obviously-wrong pairing. That residual gap -- 0 mechanical violations for a SpecLink no mirror audit would ever accept, even once the engine can also mechanically prove the test executed the right lines -- is exactly what the requirement's claim asserts exists and must never be papered over by encoding lexical/keyword heuristics into the graph invariant layer. (An EARLIER revision of this fixture used a test that never called NewRisk at all -- pure `if 2+2 != 4` with no call into the implementation -- and task W2.2's coverage-proof correctly started rejecting THAT shape, exactly as its own forge-probe requires: a cited test that never touches the implemented_by symbol's lines is no longer a gap only a mirror audit can catch, it is now a mechanical violation. The fixture was revised, deliberately and visibly in this comment, to call the real symbol while still asserting something semantically irrelevant, so the still-standing part of the thesis remains provable.) If a future change made the engine start rejecting THIS narrower fixture too (e.g. by adding a claim-vs-test keyword-similarity check, or an assertion-target dataflow check), THIS test would need to be revisited -- deliberately, as a recorded decision to fold more semantic judgment into the mechanical layer -- not silently, which is exactly the property this test is here to guard.

## `internal/invariants/authored_prose_snapshot.go`

пакет `invariants`

**Функции:**

- `func AuthoredProseSnapshotWarnings(g *ontology.Graph) []Violation`
  checkAuthoredProseSnapshot fires (per the design's two independent conditions, either sufficient on its own) when a Process.Why, Step.Why, or manifest.json goals/charter text:  	(a) contains a snapshotMarkerPhrases entry AND an ISO date 	    (isoDatePattern) ANYWHERE in the same text (co-occurrence in the 	    same field, not necessarily the same sentence — simpler to implement 	    correctly, per the design consult), OR 	(b) contains a tallyPattern match AND any stage token from the domain's 	    OWN declared gate_stage_order (loader.ResolveGateStageOrder) 	    anywhere in the same text.  (b) is scoped to the domain's OWN declared stage vocabulary (never a hardcoded "P-G" family) — the engine does not know or care what a "gate" is for any particular domain's methodology (the same boundary checkGateSignoffMonotonic already draws), so a domain that has not declared gate_stage_order simply never fires condition (b) at all (an honest no-op, not a false negative — there is no domain-declared stage vocabulary to check a tally against).  Honest no-op when g.DomainDir == "" (an in-memory fixture graph built without loader.LoadGraph) for condition (b)'s stage-token lookup, AND for the manifest goals/charter scan entirely (there is no manifest.json to read without a DomainDir) — mirrors checkGateSignoffMonotonic's identical guard; condition (a) over Process.Why/Step.Why does not depend on DomainDir and still evaluates for such graphs.  AuthoredProseSnapshotWarnings is the exported entry point cmd/hotam's printAdvisorySection (all_violations.go) calls directly by name — mirrors HonoredSkipWarnings' identical exported-wrapper shape, since this check is never registered into the All registry (see this file's package doc comment for why).

## `internal/invariants/authored_prose_snapshot_test.go`

пакет `invariants`

**Функции:**

- `func TestAuthoredProseSnapshotWarnings_ExportedWrapperMatchesInternalCheck(t *testing.T)`
  TestAuthoredProseSnapshotWarnings_ExportedWrapperMatchesInternalCheck proves the exported entry point cmd/hotam calls (AuthoredProseSnapshotWarnings) produces the identical result the internal check does — it is a pure pass-through, never registered into the All registry (so it is never double-counted in invariants.AllViolations).
- `func TestCheckAuthoredProseSnapshot_FiresOnGlobexShapedSentence(t *testing.T)`
  TestCheckAuthoredProseSnapshot_FiresOnGlobexShapedSentence reproduces the REAL positive this check exists for: globex's actual stale Process.Why sentence shape (a "ТЕКУЩЕЕ ПОЛОЖЕНИЕ" marker phrase co-occurring with an ISO date) — task #331's design consult's confirmed contradiction case.
- `func TestCheckAuthoredProseSnapshot_FiresOnManifestCharter(t *testing.T)`
  TestCheckAuthoredProseSnapshot_FiresOnManifestCharter proves the charter field is scanned with the identical predicates as goals — a single string field, not a list.
- `func TestCheckAuthoredProseSnapshot_FiresOnManifestGoalsPreTask329Shape(t *testing.T)`
  TestCheckAuthoredProseSnapshot_FiresOnManifestGoalsPreTask329Shape reproduces globex's REAL pre-#329 goals text shape (reconstructed from this session's own history: task #329's fix reworded a hardcoded "32/32 SIGNED" snapshot out of globex's manifest goals) — a marker phrase co-occurring with an ISO date, this time in manifest.json's "goals" rather than Process.Why. Proves the SAME two predicates now also scan goals entries.
- `func TestCheckAuthoredProseSnapshot_FiresOnStepWhy(t *testing.T)`
  TestCheckAuthoredProseSnapshot_FiresOnStepWhy proves the scope also covers Step.Why (not only Process.Why), naming the process id plus the step in the violation's ID for traceability.
- `func TestCheckAuthoredProseSnapshot_FiresOnTallyCoOccurringWithOwnStageToken(t *testing.T)`
  TestCheckAuthoredProseSnapshot_FiresOnTallyCoOccurringWithOwnStageToken covers fire condition (b): a "N из M" / "N of M" tally co-occurring with a stage token from the domain's OWN declared gate_stage_order — even without any marker phrase or ISO date.
- `func TestCheckAuthoredProseSnapshot_ManifestScanNoOpWhenDomainDirEmpty(t *testing.T)`
  TestCheckAuthoredProseSnapshot_ManifestScanNoOpWhenDomainDirEmpty proves the manifest goals/charter scan is an honest no-op (never a panic, never a false negative masquerading as coverage) for an in-memory fixture graph with no DomainDir — there is no manifest.json to read at all. Mirrors condition (b)'s identical DomainDir=="" guard.
- `func TestCheckAuthoredProseSnapshot_NeverRegisteredInAllRegistry(t *testing.T)`
  TestCheckAuthoredProseSnapshot_NeverRegisteredInAllRegistry is the advisory-band contract itself: check_authored_prose_snapshot must never appear in the All registry, so it can never surface in invariants.AllViolations / block `hotam all-violations`'s exit code / block internal/proposal/apply.go's proposal gate — mirrors HonoredSkipWarnings' identical never-registered contract.
- `func TestCheckAuthoredProseSnapshot_NoOpWhenNoProcesses(t *testing.T)`
  TestCheckAuthoredProseSnapshot_NoOpWhenNoProcesses is the honest no-op: a graph with zero Process nodes and no manifest.json goals/charter never fires, regardless of anything else.
- `func TestCheckAuthoredProseSnapshot_TallyWithoutDeclaredStageOrderIsNoOp(t *testing.T)`
  TestCheckAuthoredProseSnapshot_TallyWithoutDeclaredStageOrderIsNoOp proves condition (b) never fires for a domain that has not declared gate_stage_order at all (g.DomainDir == "", the in-memory-fixture shape) — there is no domain-declared stage vocabulary to check a tally against, so a bare tally alone (no marker phrase, no ISO date) must not fire.
- `func TestCheckAuthoredProseSnapshot_TrueNegativeOnRealGlobexAndAcmeCharters(t *testing.T)`
  TestCheckAuthoredProseSnapshot_TrueNegativeOnRealGlobexAndAcmeCharters is the true-negative counterpart for charter: both real consumer manifests' charter text this task validated against (the external consumer repo's domains/globex/manifest.json and domains\acme\manifest.json, read-only) — durable "what kind of thing this domain is" descriptions, no dates, no tallies — must NOT fire.
- `func TestCheckAuthoredProseSnapshot_TrueNegativeOnRealPostTask329GlobexGoals(t *testing.T)`
  TestCheckAuthoredProseSnapshot_TrueNegativeOnRealPostTask329GlobexGoals is the true-negative counterpart: globex's REAL, CURRENT (post-#329-reworded) goals text — copied verbatim from the external consumer repo's domains/globex/manifest.json (read-only inspection performed during this task, per its constraints) — must NOT fire. The rewording replaced the hardcoded tally+date with a pointer to the live DOMAIN-MAP/FAQ projection, exactly the fix this check exists to push domains toward.
- `func TestCheckAuthoredProseSnapshot_TrueNegatives(t *testing.T)`
  TestCheckAuthoredProseSnapshot_TrueNegatives asserts the three explicit false-positive-avoidance shapes the design consult named — this check must NOT fire on ordinary prose that merely contains a date or a count with no snapshot claim attached. These are as important as the positive tests: the whole point of a NARROW, ADVISORY-ONLY lint is staying low-noise across 300+ existing graph nodes, never becoming noise itself.

## `internal/invariants/conformance_audit.go`

пакет `invariants`

**Функции:**

- `func ConformanceAuditRequired(g *ontology.Graph) bool`
  ConformanceAuditRequired reports whether an explicit rule/case or conformance-owned field activates check_conformance_audit.

## `internal/invariants/history_signoff_checks_test.go`

пакет `invariants`

**Функции:**

- `func TestCheckHistorySignoffDecidedByIsKnownStakeholder_FiresWithUnknownStakeholder(t *testing.T)`
- `func TestCheckHistorySignoffDecidedByIsKnownStakeholder_NoOpWhenSignoffNil(t *testing.T)`
- `func TestCheckHistorySignoffDecidedByIsKnownStakeholder_PassesWithKnownStakeholder(t *testing.T)`
- `func TestCheckHistorySignoffDecidedByIsKnownStakeholder_SkipsOnEmptyDecidedBy(t *testing.T)`
  TestCheckHistorySignoffDecidedByIsKnownStakeholder_SkipsOnEmptyDecidedBy proves the "skip (no violation) when DecidedBy is empty" rule from the check's own doc comment: check_history_signoff_has_provenance owns that case, so this check must not double-report it.
- `func TestCheckHistorySignoffDecidedByIsKnownStakeholder_SweepsAssumption(t *testing.T)`
  TestCheckHistorySignoffDecidedByIsKnownStakeholder_SweepsAssumption mirrors TestCheckHistorySignoffHasProvenance_SweepsAssumption for the second check.
- `func TestCheckHistorySignoffHasProvenance_FiresWithEmptyDecidedBy(t *testing.T)`
- `func TestCheckHistorySignoffHasProvenance_FiresWithEmptyVerbatim(t *testing.T)`
- `func TestCheckHistorySignoffHasProvenance_NoOpWhenSignoffNil(t *testing.T)`
- `func TestCheckHistorySignoffHasProvenance_PassesWithFullProvenance(t *testing.T)`
- `func TestCheckHistorySignoffHasProvenance_SweepsAssumption(t *testing.T)`
  TestCheckHistorySignoffHasProvenance_SweepsAssumption proves the check is not Requirement-only -- it sweeps every HistoryEntry-carrying node type (see allHistoryEntries in history_signoff_checks.go).
- `func TestHistorySignoffChecks_CleanOnRealGraph(t *testing.T)`
  TestHistorySignoffChecks_CleanOnRealGraph confirms both new checks start clean against the real hotam-spec-self graph -- no landed HistoryEntry anywhere in it currently carries a signoff (task #328's landed R-shared-projections-mode-independent / R-orientation-faq-answerable entries record real human approval only as free-text History.Summary with DecidedBy == "", which check_history_signoff_has_provenance does NOT flag since it only fires when Signoff is non-nil).

## `internal/invariants/language_bundle.go`

пакет `invariants`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/invariants/language_bundle_test.go`

пакет `invariants`

**Функции:**

- `func TestCheckLanguageBundleComplete_SecondLanguage(t *testing.T)`
  TestCheckLanguageBundleComplete_SecondLanguage enforces R-language-bundle-complete.

## `internal/invariants/orientation_faq_assert.go`

пакет `invariants`

_В этом файле нет экспортируемых объектов, функций, констант или типизированных ошибок._

## `internal/invariants/orientation_faq_assert_test.go`

пакет `invariants`

**Функции:**

- `func TestCheckOrientationFAQAnswered_AssertAdditiveWithKeywords(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertAdditiveWithKeywords proves assert and keywords are ADDITIVE, not alternatives: an entry with BOTH must have BOTH pass. Keywords alone would pass; assert alone would pass; but if assert fails, the whole entry must fail even though keywords are present and correct.
- `func TestCheckOrientationFAQAnswered_AssertConflictLifecycle_LivePass(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertConflictLifecycle_LivePass exercises the conflict_count_by_lifecycle dispatch end-to-end.
- `func TestCheckOrientationFAQAnswered_AssertExpectAll_LivePass(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertExpectAll_LivePass: a requirement_count_by_status assert with expect="all" passes when every Requirement in the live graph actually has that status.
- `func TestCheckOrientationFAQAnswered_AssertExpectEq_FailsWhenGraphMovedPast(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertExpectEq_FailsWhenGraphMovedPast is the pinned-count regression: expect={"op":"eq","value":N} must fail once the live graph's count has moved past N (the graph grew/shrank since the assert was authored).
- `func TestCheckOrientationFAQAnswered_AssertGateSignoffCount_LivePass(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertGateSignoffCount_LivePass proves the gate_signoff_count dispatch actually reaches query.GateSignoffTally and respects the last-entry-per-Requirement dedup rule end-to-end through the invariant layer.
- `func TestCheckOrientationFAQAnswered_AssertGateSignoffCount_StageNotDeclaredFailsClosed(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertGateSignoffCount_StageNotDeclaredFailsClosed covers a gate_signoff_count assert naming a stage that is NOT present in the domain's declared gate_stage_order.
- `func TestCheckOrientationFAQAnswered_AssertNilIsBackwardCompatible(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertNilIsBackwardCompatible proves an entry with Assert == nil behaves byte-for-byte like the pre-assert keyword-only path: this is the SAME fixture/assertion shape TestCheckOrientationFAQAnswered_PassesWhenKeywordsInline (orientation_faq_test.go) already uses, re-asserted here explicitly as the backward-compat proof for this task's change.
- `func TestCheckOrientationFAQAnswered_AssertNoExpectOrPhraseFailsClosed(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertNoExpectOrPhraseFailsClosed covers an assert with neither "expect" nor "phrase" declared — no checkable predicate at all.
- `func TestCheckOrientationFAQAnswered_AssertPhrase_StalePhraseFails(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertPhrase_StalePhraseFails is THE regression case task #321 exists to prevent: crystal/answer text says "27/32" (a stale phrase), but the graph's live state is 32/32 — a phrase assert with {count}/{total} placeholders MUST fail, proving this closes the exact bug class where a keyword-only check would have kept passing forever (the phrase "27/32" and "32" both stay lexically present -- the keyword-only signal cannot detect this at all).
- `func TestCheckOrientationFAQAnswered_AssertState_DeferredCountsDeferredNotSigned(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertState_DeferredCountsDeferredNotSigned proves Assert.State: "DEFERRED" makes the assert's "count" read tally.Deferred instead of tally.Signed.
- `func TestCheckOrientationFAQAnswered_AssertState_UnrecognizedFailsClosed(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertState_UnrecognizedFailsClosed proves an unrecognized Assert.State value fails closed.
- `func TestCheckOrientationFAQAnswered_AssertUnknownKindFailsClosed(t *testing.T)`
  TestCheckOrientationFAQAnswered_AssertUnknownKindFailsClosed covers an unrecognized assert.kind — must fail closed with a named violation, never silently pass.
- `func TestCheckOrientationFAQAnswered_GateCohort_AbsentFallsBackToSignedPlusDeferred(t *testing.T)`
  TestCheckOrientationFAQAnswered_GateCohort_AbsentFallsBackToSignedPlusDeferred proves that with NO gate_cohort declared, behavior is byte-identical to the pre-task-#330 total=Signed+Deferred semantics — this is the exact fixture/graph shape TestCheckOrientationFAQAnswered_AssertGateSignoffCount_LivePass already exercises, re-run here to pin the backward-compat contract explicitly for this task.
- `func TestCheckOrientationFAQAnswered_GateCohort_ExcludeTypoFailsClosed(t *testing.T)`
  TestCheckOrientationFAQAnswered_GateCohort_ExcludeTypoFailsClosed proves an "exclude" list entry naming a Requirement id that does not exist in the live graph fails closed with a named violation, rather than silently matching nothing.
- `func TestCheckOrientationFAQAnswered_GateCohort_NeverEvaluatedMemberFailsAll(t *testing.T)`
  TestCheckOrientationFAQAnswered_GateCohort_NeverEvaluatedMemberFailsAll is THE core regression test this task exists to prove: with a gate_cohort declared (statuses:["SETTLED"]), a cohort member that carries NO gate-signoff record AT ALL at the target stage (never evaluated, neither SIGNED nor DEFERRED) must make expect:"all" FAIL. Before task #330's fix, total was Signed+Deferred — a never-evaluated Requirement was invisible to that sum, so expect:"all" could silently pass with this exact graph shape (2 of 3 cohort members SIGNED, the third never assessed) — this test proves that bug is closed.
- `func TestCheckOrientationFAQAnswered_GateCohort_RejectedNotCounted(t *testing.T)`
  TestCheckOrientationFAQAnswered_GateCohort_RejectedNotCounted proves a REJECTED requirement is correctly excluded from a statuses:["SETTLED"] cohort — the exact globex shape (R-domain-exists REJECTED, legitimately out of cohort).
- `func TestCheckOrientationFAQAnswered_MultiRun_AmbiguousStageFailsClosedWithoutDeclaredRun(t *testing.T)`
  TestCheckOrientationFAQAnswered_MultiRun_AmbiguousStageFailsClosedWithoutDeclaredRun proves the multi-pipeline-run guard: a stage carrying signoffs from two distinct pipeline_run values, with no PipelineRun declared on the assert, must fail closed rather than silently conflating the runs.
- `func TestCheckOrientationFAQAnswered_MultiRun_DeclaredRunTalliesOnlyThatRun(t *testing.T)`
  TestCheckOrientationFAQAnswered_MultiRun_DeclaredRunTalliesOnlyThatRun is the positive counterpart: the SAME ambiguous-stage graph as the previous test, but with PipelineRun declared — the assert must tally ONLY that run's signoffs and pass.

## `internal/loader/lock_real_domains_test.go`

пакет `loader_test`

**Функции:**

- `func TestNoHandEditGraph_RealDomainLocksPinCurrentGraph(t *testing.T)`
  TestNoHandEditGraph_RealDomainLocksPinCurrentGraph enforces R-no-hand-edit-graph ("Changes to graph.json shall be made only through hotam apply-proposal/land, hand-edits prohibited") along BOTH halves of the claim:   1. the GUARD half -- for every real domain, the sha256 in graph.lock MUST equal     the sha256 of the current graph.json. A hand-edit that bypassed hotam land /     apply-proposal (which always writes graph.json + graph.lock together via     WriteGraph/WriteLock) leaves the lock stale, which VerifyLock detects.  2. the SANCTIONED-PATH half -- proposal.Apply, the very function the requirement     cites as its implemented_by (internal/proposal/apply.go:Apply), MUST write     graph.json and graph.lock together so that VerifyLock passes on the result.     Exercising Apply directly (against a temp copy of a minimal valid graph, not a     real domain) proves the sanctioned write path is what KEEPS the lock current;     without this the test would assert only that staleness is DETECTABLE, never     that the legitimate writer is what prevents it -- which is exactly the gap     task W2.2's check_scenario_executes_impl flagged (the cited verified_by never     executed Apply's own lines).  Rewritten onto the hotamspec scenario recorder (task W3.1 self-example): a plain `go test` run is PURE ASSERTS, byte-identical in enforcement to the hand-rolled version it replaces -- every s.Then still asserts through t.Errorf exactly as the old bare `if !ok { t.Errorf }` did; the Given/When/Then narration becomes the source of generated SPEC.md prose.  This file is the EXTERNAL test package loader_test (not the internal package loader) deliberately: internal/proposal imports internal/loader, so a test compiled INTO package loader could not import internal/proposal without an import cycle. Go's external test package (package loader_test) is compiled as a separate package and is the standard idiom for exactly this situation -- it can import both loader and proposal while adding nothing to loader's own import graph.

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

**Функции:**

- `func MissingSubject(language string) Catalog`
  MissingSubject returns a Catalog whose language has no authored catalog, for negative-path atoms and tests.

## `internal/localization/atoms_test.go`

пакет `localization`

**Функции:**

- `func TestAtomCatalogSupported(t *testing.T)`
- `func TestAtomCatalogTranslated(t *testing.T)`
- `func TestAtomMissingTranslationMessage(t *testing.T)`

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

## `internal/mirror/helpers_test.go`

пакет `mirror`

**Функции:**

- `func TestPairFollowsADocumentedMethodNoRequirementNames(t *testing.T)`
  A documented zero-argument method has the shape of an atom, but it stands as one only when a requirement names it. Otherwise it is a helper, and its code belongs to the pair of the atom that calls it (the clinic's EndMin).
- `func TestPairGoesStaleWhenAHelperChanges(t *testing.T)`
- `func TestPairShowsHelpersButNotOtherAtoms(t *testing.T)`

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

## `internal/mirror/mirror_test.go`

пакет `mirror`

**Функции:**

- `func TestAppendKeepsHistoryAndRejectsInvalid(t *testing.T)`
- `func TestAppendReplacesTheStoreAtomically(t *testing.T)`
  A rename leaves the previous file whole; writing in place would not.
- `func TestLatestMarkSupersedesEarlierByPosition(t *testing.T)`
- `func TestMarkGoesStaleWhenCodeChanges(t *testing.T)`
- `func TestPairChangesWhenImplementationOrClaimChanges(t *testing.T)`
- `func TestPairIgnoresUnrelatedCodeAndLineEndings(t *testing.T)`
- `func TestPairLoneCarriageReturnKeepsTheSymbol(t *testing.T)`
  A lone \r is not a line break to the Go parser: folding it shifted the excerpt off the symbol.
- `func TestValidateAcceptsGoodMarkAndRejectsEngineAsReviewer(t *testing.T)`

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

## `internal/mirror/survey_test.go`

пакет `mirror`

**Функции:**

- `func TestTakeListsWhereReadingIsOwed(t *testing.T)`
  TestTakeListsWhereReadingIsOwed proves the survey of a domain: an atom with no reading is unread, a reading whose pair changed is stale, a current reading that found the phrase and the code apart is a question, a current matching reading only counts, a plain function nobody read owes nothing, a rejected atom owes nothing, and a read requirement whose pair cannot be fingerprinted is listed with the reason.
- `func TestTakeShowsAcceptance(t *testing.T)`
  TestTakeShowsAcceptance proves the acceptance half of the survey: a domain where nobody has accepted anything is asked for no acceptance; once one rule is accepted, the other atoms read as not accepted; an acceptance given for another pair, or with no pair fingerprint, reads as changed since; a declined (DEFERRED) latest entry is not an acceptance; and editing the code an accepted atom reaches turns its acceptance into changed since.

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

**Методы:**

- `func (c Conflict) IsDecided() bool`
- `func (c Conflict) IsHeld() bool`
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

## `internal/ontology/graph_smoke_test.go`

пакет `ontology`

**Функции:**

- `func TestAssumptionReferenceCounts(t *testing.T)`
- `func TestCanonicalLifecyclesSanity(t *testing.T)`
- `func TestConflictClusteringAndPairs(t *testing.T)`
- `func TestConflictIdentity(t *testing.T)`
- `func TestConflictLifecycle(t *testing.T)`
- `func TestConflictPredicates(t *testing.T)`
- `func TestDependencyChains(t *testing.T)`
- `func TestDriftTraversal(t *testing.T)`
- `func TestEntityInstanceFieldValue(t *testing.T)`
- `func TestEntityStateConflictSuspects(t *testing.T)`
- `func TestGraphIsEmpty(t *testing.T)`
- `func TestIndependentSubgraphs(t *testing.T)`
- `func TestLatentConnectorSuspectsAndClusters(t *testing.T)`
- `func TestLookupHelpers(t *testing.T)`
- `func TestReplacesMap(t *testing.T)`
- `func TestRequirementLifecycle(t *testing.T)`
- `func TestRequirementPredicates(t *testing.T)`
- `func TestSortedKeys(t *testing.T)`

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
- `func ApplyBatchWithBaseline(graphPath string, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) (Baseline, error)`
  ApplyBatchWithBaseline is ApplyBatch that also returns the Baseline of the graph before the first proposal of the batch.
- `func ApplyWithBaseline(graphPath string, today string, p Proposal) (Baseline, error)`
  ApplyWithBaseline is Apply that also returns the violations the graph showed before the proposal (its Baseline), so a caller's post-write check can tell what the write introduced from what it found.

## `internal/proposal/closure_test.go`

пакет `proposal`

**Функции:**

- `func TestApply_ThenDiagnose_ClosesTriggeringAction(t *testing.T)`
  TestApply_ThenDiagnose_ClosesTriggeringAction enforces R-verify-closure-per-action COMPOSITIONALLY: a diagnosable condition flagged by diagnose.DiagnoseSignals (an ACKNOWLEDGED conflict stalled for a decision) is resolved by an applied ConflictTransition, and re-running the diagnosis confirms the triggering action is GONE. This proves the apply->re-diagnose loop actually closes the loop — not merely that apply does not crash.  If apply ever landed a transition yet the same (Check, Target) action re-surfaced in the post-apply diagnosis, this test fails: the feedback edge that makes the active loop safe to automate (per the requirement's WHY) would be broken. The pre-apply Fatal guards against the fixture silently losing the triggering condition (which would make the post-apply assertion vacuous).
- `func TestWhatNow_AnswersWithOrWithoutWork(t *testing.T)`

## `internal/proposal/history_signoff_test.go`

пакет `proposal`

**Функции:**

- `func TestApply_AssumptionRewrite_ReasonStillRequiredWithSignoff(t *testing.T)`
  TestApply_AssumptionRewrite_ReasonStillRequiredWithSignoff proves Reason stays required even when Signoff is also present -- signoff supplements Reason, never replaces it.
- `func TestApply_AssumptionRewrite_SignoffChosenVariantFails(t *testing.T)`
  TestApply_AssumptionRewrite_SignoffChosenVariantFails mirrors the Requirement-side chosen_variant rejection for AssumptionRewrite.
- `func TestApply_AssumptionRewrite_UnresolvableSignoffDecidedByFails(t *testing.T)`
  TestApply_AssumptionRewrite_UnresolvableSignoffDecidedByFails mirrors the Requirement-side Stakeholder-resolution rejection for AssumptionRewrite.
- `func TestApply_AssumptionRewrite_WithSignoff_EnrichesUnconditionalHistoryEntry(t *testing.T)`
  TestApply_AssumptionRewrite_WithSignoff_EnrichesUnconditionalHistoryEntry proves a rewrite's ALREADY-unconditional HistoryEntry (task #306) gets enriched with DecidedBy/Signoff when Signoff is present, with no change to the unconditional-append behavior itself.
- `func TestApply_Requirement_CreateWithSignoffFails(t *testing.T)`
  TestApply_Requirement_CreateWithSignoffFails proves CREATE-time signoff is rejected: a typed signoff records a decision about an EXISTING requirement's UPDATE, and CREATE-time signoff is explicitly out of scope for task #335.
- `func TestApply_Requirement_UpdateWithSignoffChosenVariantFails(t *testing.T)`
  TestApply_Requirement_UpdateWithSignoffChosenVariantFails proves validate() rejects a non-empty chosen_variant on a Requirement Signoff -- chosen_variant is a Conflict-variant-only concept, unauditable junk here.
- `func TestApply_Requirement_UpdateWithSignoffMissingDecidedByFails(t *testing.T)`
- `func TestApply_Requirement_UpdateWithSignoffMissingVerbatimFails(t *testing.T)`
- `func TestApply_Requirement_UpdateWithSignoff_LandsIntoHistory(t *testing.T)`
  TestApply_Requirement_UpdateWithSignoff_LandsIntoHistory proves a Requirement UPDATE carrying a Signoff lands a HistoryEntry with both DecidedBy AND Signoff populated (task #335, R4F-req-signoff) -- closing the gap where task #328's landed UPDATEs recorded real human approval only as free text with DecidedBy left "".
- `func TestApply_Requirement_UpdateWithSignoff_UnconditionalAppendEvenWithNoFieldChanges(t *testing.T)`
  TestApply_Requirement_UpdateWithSignoff_UnconditionalAppendEvenWithNoFieldChanges proves the unconditional-append discipline: a Signoff-bearing UPDATE with an otherwise no-op field diff (resending R-1's exact existing values) STILL appends a HistoryEntry -- a signoff-bearing update can never silently skip its own audit trail.
- `func TestApply_Requirement_UpdateWithSignoff_UngatedOnZeroStakeholders(t *testing.T)`
  TestApply_Requirement_UpdateWithSignoff_UngatedOnZeroStakeholders proves the Stakeholder-resolution check for a History signoff is UNGATED: unlike ProposedConflict.mutate's `if len(g.Stakeholders) > 0` escape hatch, a signoff decided_by must resolve even when the domain has declared ZERO Stakeholders -- a typed History signoff is per-proposal opt-in, so a domain choosing to use it must have named its humans.
- `func TestApply_Requirement_UpdateWithUnresolvableSignoffDecidedByFails(t *testing.T)`
  TestApply_Requirement_UpdateWithUnresolvableSignoffDecidedByFails proves an unknown decided_by is rejected at mutate time, UNGATED (unlike ProposedConflict.mutate's zero-Stakeholder escape hatch) -- this rejection must fire even though baseGraph() DOES declare Stakeholders (proving the lookup itself works); the "ungated" property is that it would ALSO fire on a graph with zero declared Stakeholders, which is covered by the sibling test below.
- `func TestApply_Requirement_UpdateWithoutSignoff_UnchangedBehavior(t *testing.T)`
  TestApply_Requirement_UpdateWithoutSignoff_UnchangedBehavior is the regression-proof for "when Signoff is nil, behavior is byte-identical to pre-#335": an UPDATE proposal with no field changes and no Signoff must still append NO History entry at all (summarizeFieldDiff empty -> no append), exactly as before this task.

## `internal/proposal/mutate.go`

пакет `proposal`

**Функции:**

- `func SimulateRequirementResult(g *ontology.Graph, today string, p ProposedRequirement) (ontology.Requirement, error)`
  SimulateRequirementResult predicts what a ProposedRequirement's target requirement will look like AFTER mutate() applies it, WITHOUT touching g or disk. It exists so a gate can inspect the POST-MERGE field values (what will actually land) rather than the raw incoming proposal — which matters because mutate()'s coalesce* helpers treat an empty field on an UPDATE as "leave the existing value unchanged", not "clear it": naively checking p's raw fields for emptiness would misjudge an UPDATE that omits an already-set field on purpose.  It deep-copies g (cloneGraph), applies the SAME mutate() logic this file already uses for a real apply to the copy, and returns the resulting ontology.Requirement looked up by p.ID. It deliberately skips the invariant-diff/violation-checking machinery applyToGraph wraps around mutate() — callers that need SimulateRequirementResult only need the post-merge field values, not a validity verdict, so running the heavier invariant sweep here would be wasted work.

## `internal/proposal/proposal_test.go`

пакет `proposal`

**Функции:**

- `func TestApply_AssumptionRewrite_EmptyNewStatementFails(t *testing.T)`
- `func TestApply_AssumptionRewrite_EmptyReasonFails(t *testing.T)`
- `func TestApply_AssumptionRewrite_ReplacesStatementAndAppendsHistory(t *testing.T)`
  TestApply_AssumptionRewrite_ReplacesStatementAndAppendsHistory is the carrier test for AssumptionRewrite's central claim (see its doc comment in types.go/mutate.go): a rewrite REPLACES Statement outright (unlike AssumptionTransition, which appends a suffix) and ALWAYS leaves a History trace -- the audit requirement the task's constraint singles out explicitly (a rewrite is a silent drift risk without it).
- `func TestApply_AssumptionRewrite_UnknownIDFails(t *testing.T)`
- `func TestApply_AssumptionTransition_Dead(t *testing.T)`
- `func TestApply_AssumptionTransition_DeadWithoutDecidedByFails(t *testing.T)`
- `func TestApply_Assumption_Create(t *testing.T)`
- `func TestApply_Assumption_DuplicateIDFails(t *testing.T)`
- `func TestApply_Assumption_SourceRefs(t *testing.T)`
  TestApply_Assumption_SourceRefs proves ProposedAssumption's new source_refs field lands on CREATE, and TestApply_Assumption_Create above already proves the rest of the CREATE shape unaffected.
- `func TestApply_Axis(t *testing.T)`
- `func TestApply_Axis_CreateWithoutDescriptionFails(t *testing.T)`
  TestApply_Axis_CreateWithoutDescriptionFails proves validate()/mutate()'s deferred create-vs-update split still rejects a genuine CREATE (a brand-new slug) with no description -- the UPDATE path's relaxed validate() must not accidentally let a malformed CREATE through.
- `func TestApply_Axis_ExistingSlugUpdatesRatherThanFails(t *testing.T)`
  TestApply_Axis_ExistingSlugUpdatesRatherThanFails documents a deliberate semantic shift: before Axis gained an UPDATE path, a proposal naming an already-existing slug was rejected as errDuplicate (this test used to be named TestApply_Axis_DuplicateSlugFails and asserted exactly that). Now that Axis is CREATE-or-UPDATE (mirroring EntityType/Process, which made the identical shift when they gained UPDATE modes -- see TestApply_EntityType_UpdateAppendsNewField / TestApply_Process_Create's sibling UPDATE tests, neither of which has a surviving "duplicate slug fails" test either), an existing slug is a valid UPDATE target, not an error. See TestApply_Axis_UpdateDescriptionAppendsHistory for the full UPDATE-path assertion; this test's role is narrower: prove Apply no longer errors for this shape.
- `func TestApply_Axis_UpdateDescriptionAppendsHistory(t *testing.T)`
  TestApply_Axis_UpdateDescriptionAppendsHistory proves the Axis UPDATE path (mirroring TestApply_Requirement_UpdateAppendsHistory's shape for Requirement): a proposal whose slug already names an existing Axis REPLACES its description and appends exactly one HistoryEntry, rather than being rejected as a duplicate.
- `func TestApply_Axis_UpdateOmittedDescriptionPreservesExisting(t *testing.T)`
  TestApply_Axis_UpdateOmittedDescriptionPreservesExisting proves patch semantics on the Axis UPDATE path: omitting description on an UPDATE leaves the existing value untouched and appends no History (a no-op UPDATE, mirroring how ProposedRequirement's coalesceStr fields behave when omitted).
- `func TestApply_ConflictMemberUpdate_Add(t *testing.T)`
- `func TestApply_ConflictMemberUpdate_DropsBelowTwoFails(t *testing.T)`
- `func TestApply_ConflictTransition_Decided(t *testing.T)`
- `func TestApply_ConflictTransition_DecidedWithoutDecidedByFails(t *testing.T)`
- `func TestApply_ConflictTransition_DirectIDResolves_UnknownIDErrors(t *testing.T)`
  TestApply_ConflictTransition_DirectIDResolves_UnknownIDErrors enforces R-conflict-addressing-resolves-variables: findConflictIndex (mutate.go) locates a Conflict by its direct string ID — the "direct form" addressing mode — and an unknown/nonexistent ID must surface as an ERROR, never a silent no-op (which would silently drop a resolver decision) nor a panic.  Two halves in one test: (A) a transition addressed by the literal conflict ID is located and mutates the conflict; (B) a nonexistent ID errors and leaves the graph on disk untouched. If findConflictIndex ever returned a silent -1-without-error path or the mutate stopped checking idx<0, half B fails.
- `func TestApply_ConflictTransition_HeldRequiresVariants(t *testing.T)`
- `func TestApply_ConflictTransition_OmittedSourceRefsPreservesExisting(t *testing.T)`
  TestApply_ConflictTransition_OmittedSourceRefsPreservesExisting proves the "empty preserves" half of the same idiom.
- `func TestApply_ConflictTransition_SourceRefsReplacesExisting(t *testing.T)`
  TestApply_ConflictTransition_SourceRefsReplacesExisting proves ProposedConflictTransition's new source_refs field replaces the existing Conflict's SourceRefs when non-empty (the same "empty preserves, non-empty replaces" idiom Derived/Variants already use on this proposal kind).
- `func TestApply_Conflict_Create(t *testing.T)`
- `func TestApply_Conflict_ResolverOwnsMemberFails(t *testing.T)`
- `func TestApply_Conflict_SourceRefs(t *testing.T)`
  TestApply_Conflict_SourceRefs proves ProposedConflict's new source_refs field lands on CREATE.
- `func TestApply_EntityInstance(t *testing.T)`
  TestApply_EntityInstance creates a new EntityInstance against a declared EntityType and checks it lands with expected fields.
- `func TestApply_EntityInstance_DuplicateIdFails(t *testing.T)`
  TestApply_EntityInstance_DuplicateIdFails proves there is no UPDATE mode: a second EntityInstance proposal with the same id as an already-landed one is rejected as a duplicate, and the graph on disk is unchanged.
- `func TestApply_EntityInstance_MissingRequiredFieldsFails(t *testing.T)`
  TestApply_EntityInstance_MissingRequiredFieldsFails covers validate()'s shape checks: a missing id/entity_type/state, or an id with the wrong prefix, is rejected before mutate() ever runs.
- `func TestApply_EntityInstance_StateNotInLifecycleFails(t *testing.T)`
  TestApply_EntityInstance_StateNotInLifecycleFails covers the mutate()-level state-in-lifecycle check: state must resolve to a real state of the target EntityType's lifecycle.
- `func TestApply_EntityInstance_ThenInvariantsSatisfied(t *testing.T)`
  TestApply_EntityInstance_ThenInvariantsSatisfied is the e2e proof that a landed EntityInstance gives the check_entity_instance_* invariant family something real to check, and that a VALID instance passes them all -- closing the exact gap task #392/W0.5 exists to close (4 validating invariants over a node type that previously had no sanctioned creation path). Runs the real invariant sweep (internal/invariants.AllViolations) against the reloaded graph, the same machinery `hotam all-violations` drives, rather than re-implementing the checks' logic here.
- `func TestApply_EntityInstance_UnknownEntityTypeFails(t *testing.T)`
  TestApply_EntityInstance_UnknownEntityTypeFails covers the mutate()-level referential check: entity_type must resolve to a declared EntityType slug.
- `func TestApply_EntityType(t *testing.T)`
- `func TestApply_EntityType_ModelSymbolRoundTrip(t *testing.T)`
  TestApply_EntityType_ModelSymbolRoundTrip proves ProposedEntityType.ModelSymbol (task #395, W1.3, Deliverable A) round-trips through Apply onto the landed ontology.EntityType.ModelSymbol unchanged, on the CREATE path. The domain directory carries a real spec/model/release.go fixture declaring Release so check_entity_type_model_symbol_resolves (run as part of Apply's post-mutate invariant sweep) actually resolves the reference, proving this is a genuine end-to-end round-trip, not merely a string copy.
- `func TestApply_EntityType_NoInitialStateFails(t *testing.T)`
- `func TestApply_EntityType_UpdateAppendsNewField(t *testing.T)`
  TestApply_EntityType_UpdateAppendsNewField covers acceptance case (a): an UPDATE proposal (existing slug, fields-only shape) successfully appends a new field to an existing EntityType -- the graph after mutate contains the EntityType with BOTH the old field ("owner") and the new one ("linked_release").
- `func TestApply_EntityType_UpdateDuplicateFieldNameFails(t *testing.T)`
  TestApply_EntityType_UpdateDuplicateFieldNameFails covers acceptance case (b): an UPDATE proposal naming a field that already exists on the target EntityType is rejected, and the graph on disk is unchanged.
- `func TestApply_EntityType_UpdateWithNonEmptyDescriptionFails(t *testing.T)`
- `func TestApply_EntityType_UpdateWithNonEmptyModelSymbolFails(t *testing.T)`
  TestApply_EntityType_UpdateWithNonEmptyModelSymbolFails proves the UPDATE path's shape guard (errEntityTypeUpdateShape) rejects a non-empty model_symbol on an UPDATE proposal, mirroring the existing states/transitions/description/why guards this same gate already enforces.
- `func TestApply_EntityType_UpdateWithNonEmptyStatesFails(t *testing.T)`
  TestApply_EntityType_UpdateWithNonEmptyStatesFails covers acceptance case (c): an UPDATE proposal (existing slug) that also carries non-empty states/transitions/description/why is rejected as an out-of-scope shape, and the graph on disk is unchanged. This subtest only exercises 'states' non-empty; the sibling subtests exercise transitions/description/why.
- `func TestApply_EntityType_UpdateWithNonEmptyTransitionsFails(t *testing.T)`
- `func TestApply_EntityType_UpdateWithNonEmptyWhyFails(t *testing.T)`
- `func TestApply_Goal(t *testing.T)`
  TestApply_Goal creates a new Goal and checks it lands with expected fields, an ACTIVE lifecycle stamp (never author-supplied), and decl_order/ID intact.
- `func TestApply_Goal_MissingRequiredFieldsFails(t *testing.T)`
  TestApply_Goal_MissingRequiredFieldsFails covers validate()'s shape checks: a missing id/owner/target_state.kind is rejected before mutate() ever runs.
- `func TestApply_Goal_UnknownOwnerFails(t *testing.T)`
  TestApply_Goal_UnknownOwnerFails covers the mutate()-level referential check: owner must resolve to a declared Operator id.
- `func TestApply_Goal_UpdateReplacesTheTarget(t *testing.T)`
  A second proposal with the same id replaces what the goal asks for and keeps its lifecycle and, when none is given, its why.
- `func TestApply_OperatorBudget(t *testing.T)`
- `func TestApply_OperatorBudget_NegativeLimitFails(t *testing.T)`
- `func TestApply_Process_Create(t *testing.T)`
  TestApply_Process_Create covers acceptance case (a): a valid Process lands in graph.json and is loadable back with all fields intact, including the stamped shared ontology.ProcessLifecycle.
- `func TestApply_Process_DuplicateStepNameOnUpdateFails(t *testing.T)`
  TestApply_Process_DuplicateStepNameOnUpdateFails covers acceptance case (b), restated for task #212's UPDATE mode: landing a Process proposal whose id already exists in the graph is now a valid UPDATE (see TestApply_Process_UpdateAppendsStep below) rather than an inherent duplicate error -- but resubmitting a step Name that already exists on the target Process (attempting to redefine, not append) is still a clear error, not a silent overwrite, mirroring TestApply_EntityType_UpdateDuplicateFieldNameFails's precedent.
- `func TestApply_Process_EmptyStepsFails(t *testing.T)`
  TestApply_Process_EmptyStepsFails covers acceptance case (d): a brand-new (CREATE-shaped, id not yet in the graph) Process with an empty steps list is rejected. RolesRequired is also cleared here -- with p.Steps empty, a non-empty RolesRequired hits a different, more specific validate() error ("roles_required must be empty when steps is empty", exercised by TestApply_Process_UpdateRolesRequiredWithoutStepsFails) since it is deliberately ambiguous with an UPDATE-appends-only-drives_entities shape; clearing it here isolates the "CREATE needs >=1 step" failure mode this test targets.
- `func TestApply_Process_IDWithoutPRPrefixFails(t *testing.T)`
- `func TestApply_Process_NoDrivesEntitiesOK(t *testing.T)`
- `func TestApply_Process_StepMissingNameFails(t *testing.T)`
- `func TestApply_Process_StepMissingRequiresRoleFails(t *testing.T)`
  TestApply_Process_StepMissingRequiresRoleFails covers acceptance case (e): a step with an empty requires_role is rejected.
- `func TestApply_Process_StepMissingWhyFails(t *testing.T)`
  TestApply_Process_StepMissingWhyFails covers acceptance case (e): a step with an empty why is rejected.
- `func TestApply_Process_StepRoleNotInRolesRequiredFails(t *testing.T)`
- `func TestApply_Process_UndemandedRoleInRolesRequiredFails(t *testing.T)`
- `func TestApply_Process_UnknownDrivesEntitiesFails(t *testing.T)`
  TestApply_Process_UnknownDrivesEntitiesFails covers acceptance case (c): a drives_entities slug that does not resolve to a declared EntityType is rejected with a clear, name-carrying error.
- `func TestApply_Process_UpdateAppendsDrivesEntities(t *testing.T)`
  TestApply_Process_UpdateAppendsDrivesEntities covers acceptance case (b): an UPDATE proposal (existing id, no new steps, new drives_entities) successfully appends a NEW EntityType slug ("release") to the existing Process's DrivesEntities, resolving it against the domain's declared EntityTypes exactly like the create-path does.
- `func TestApply_Process_UpdateAppendsStep(t *testing.T)`
  TestApply_Process_UpdateAppendsStep covers acceptance case (a): an UPDATE proposal (existing id, new step) successfully appends a step to the end of an existing Process's Steps -- the graph after mutate contains BOTH the old step ("diagnose") and the new one ("approve"), in order, and the new step's role is unioned into RolesRequired.
- `func TestApply_Process_UpdateDuplicateDrivesEntityFails(t *testing.T)`
  TestApply_Process_UpdateDuplicateDrivesEntityFails is the drives_entities analog of TestApply_Process_DuplicateStepNameOnUpdateFails: an UPDATE proposal that resubmits a drives_entities slug already present on the target Process is rejected (attempting to re-append an existing entry is treated the same as attempting to reorder/redefine it), not silently deduplicated.
- `func TestApply_Process_UpdateEmptyWhyPreservesExisting(t *testing.T)`
  TestApply_Process_UpdateEmptyWhyPreservesExisting asserts the OTHER half of the coalesceStr contract: an omitted (empty) p.Why on an UPDATE that only appends a step leaves the existing Why untouched -- "empty means preserve", not "empty means clear" (a proposal author who wants to clear Why to empty has no sentinel for that yet, mirroring ProposedEntityType's UPDATE mode, which does not support editing Why at all; this is a milder version -- REPLACE is supported, CLEAR is not).
- `func TestApply_Process_UpdateInvalidAppendStepFails(t *testing.T)`
  TestApply_Process_UpdateInvalidAppendStepFails covers acceptance case (c): an UPDATE proposal appending a step with an empty name/requires_role/why is rejected by the SAME validate() rules a CREATE's steps are checked against (isProcessStepsShapePresent routes both CREATE and UPDATE through the same per-step shape checks in validate.go).
- `func TestApply_Process_UpdateNoStepsNoDrivesEntitiesFails(t *testing.T)`
  TestApply_Process_UpdateNoStepsNoDrivesEntitiesFails covers the remaining validate()-level shape guard: an UPDATE-shaped proposal (existing id, no steps) that ALSO carries no drives_entities has nothing to do and is rejected rather than silently accepted as a no-op.
- `func TestApply_Process_UpdateReplacesWhy(t *testing.T)`
  TestApply_Process_UpdateReplacesWhy covers the chosen behavior for Why on UPDATE: a non-empty p.Why REPLACES (not appends to) the existing Why -- the reverse of steps/drives_entities, which only ever append. This mirrors ProposedRequirement.mutate's coalesceStr(p.Why, "", existing.Why) idiom.
- `func TestApply_Process_UpdateRolesRequiredWithoutStepsFails(t *testing.T)`
  TestApply_Process_UpdateRolesRequiredWithoutStepsFails covers the validate()-level shape guard: an UPDATE-shaped proposal (no steps) that still carries a non-empty roles_required is rejected -- roles_required declares roles used by THIS proposal's steps, and with zero steps in the proposal there is nothing for it to declare (a stray roles_required here is very likely a copy-paste mistake from a steps-bearing proposal).
- `func TestApply_Process_UpdateUnknownDrivesEntitiesFails(t *testing.T)`
  TestApply_Process_UpdateUnknownDrivesEntitiesFails covers acceptance case (d): an UPDATE proposal appending a drives_entities slug that does not resolve to a declared EntityType is rejected with a clear, name-carrying error, same as the create-path (TestApply_Process_UnknownDrivesEntitiesFails).
- `func TestApply_Rejection(t *testing.T)`
- `func TestApply_RejectionEmptyReasonFails(t *testing.T)`
- `func TestApply_Requirement_Add(t *testing.T)`
- `func TestApply_Requirement_AddEmptyClaimFails(t *testing.T)`
- `func TestApply_Requirement_AddInvariantGuardFails(t *testing.T)`
- `func TestApply_Requirement_ClearBlockedOn(t *testing.T)`
  TestApply_Requirement_ClearBlockedOn covers the wave-6 blocked_on close-the-loop fix (review-5 finding N1): an UPDATE proposal whose blocked_on is exactly "\<clear>" empties a previously-set blocked_on. Without the sentinel this is impossible — coalesceStr treats an empty incoming value as "preserve old" (patch semantics), so once a requirement is marked feature-blocked debt it could never return to closeable-now even after the blocking feature ships. See resolveBlockedOn / clearSentinel in mutate.go.
- `func TestApply_Requirement_ClearBlockedOn_ClosesBurnDownLoop(t *testing.T)`
  TestApply_Requirement_ClearBlockedOn_ClosesBurnDownLoop is the end-to-end acceptance test for review-5 finding N1: seed a requirement as feature-blocked debt (IsFeatureBlockedDebt), land an UPDATE proposal that clears blocked_on via the sentinel, regenerate UNENFORCED.md via generator.BuildUnenforced, and confirm the requirement moved from the "feature-blocked" table to the "closeable now" table. This is the actual burn-down-metric closure the review named — clearing the field alone isn't enough if the generator split doesn't react to it.
- `func TestApply_Requirement_ClearEnforcedBy(t *testing.T)`
  TestApply_Requirement_ClearEnforcedBy covers the wave-2 rebind enabler: a ProposedRequirement UPDATE whose enforced_by is exactly ["\<clear>"] empties a previously-populated enforced_by. Without the sentinel this is impossible — coalesceSlice treats an empty incoming slice as "preserve old" (patch semantics), so downgrading ENFORCED → PROSE/STRUCTURAL could not drop the stale enforcer list. See clearSentinel in mutate.go.
- `func TestApply_Requirement_ClearSentinelMixedWithRealFails(t *testing.T)`
- `func TestApply_Requirement_ContentOnlyUpdateStillWorksWithoutEvidence(t *testing.T)`
  TestApply_Requirement_ContentOnlyUpdateStillWorksWithoutEvidence is the preserved-legitimate-path regression guard: the vast majority of UPDATE proposals never touch last_reviewed_at/review_after at all (coalesceStr's empty-preserves-existing default). Such a plain content-only edit must keep working with zero evidence -- the new gate must not fire when neither freshness field is being set. This mirrors TestApply_Requirement_UpdateAppendsHistory but asserts explicitly on the no-evidence-required path so a future change to the gate's condition is caught here too.
- `func TestApply_Requirement_CreateWithClearSentinelBlockedOnFails(t *testing.T)`
  TestApply_Requirement_CreateWithClearSentinelBlockedOnFails covers the CREATE-path decision for blocked_on's sentinel: a brand-new requirement has no existing blocked_on to clear, so "\<clear>" on a CREATE proposal is rejected outright rather than silently writing the literal string "\<clear>" into a new requirement's blocked_on.
- `func TestApply_Requirement_CreateWithLastReviewedAtWithoutEvidenceFails(t *testing.T)`
  TestApply_Requirement_CreateWithLastReviewedAtWithoutEvidenceFails covers the CREATE path: a brand-new requirement declared already-reviewed must also justify last_reviewed_at with evidence -- the gate in validate() fires before mutate() branches into CREATE vs UPDATE, so it is entry-point-agnostic by construction.
- `func TestApply_Requirement_ExplicitSettledAtAlwaysWins(t *testing.T)`
  TestApply_Requirement_ExplicitSettledAtAlwaysWins covers the third case: an explicit settled_at in the proposal always takes effect, whether or not this is a real status transition -- e.g. backdating a requirement whose true settle date predates when it was recorded in the graph.
- `func TestApply_Requirement_FlipEnforceabilityToDefaultValueTakesEffect(t *testing.T)`
  TestApply_Requirement_FlipEnforceabilityToDefaultValueTakesEffect covers a real bug found by task W4.2 (acme batch 1): an UPDATE proposal explicitly setting Enforceability to ENFORCEABLE (the ontology default value) was a silent no-op. The old mutate.go line wrapped p.Enforceability in defaultStr(..., ENFORCEABLE) before coalescing against the ENFORCEABLE sentinel, so an explicit "ENFORCEABLE" was indistinguishable from "omitted" and always collapsed to preserving the OLD value — an INHERENTLY_PROSE requirement could never be flipped to ENFORCEABLE via apply-proposal, only away from it. Fixed by passing p.Enforceability raw with "" as the omitted-sentinel (the same fix already applied to the sibling Enforcement field above, for the identical asymmetry).
- `func TestApply_Requirement_ImplementedByAndVerifiedByAreOrthogonal(t *testing.T)`
  TestApply_Requirement_ImplementedByAndVerifiedByAreOrthogonal is the carrier test for R-spec-link-embodied-vs-proven's own claim text: "the two fields answer two DIFFERENT questions and shall never be merged into a single field or treated as aliases of one another." resolveImplementedBy and resolveVerifiedBy (internal/proposal/mutate.go) are structurally identical wrappers around coalesceSlice (same patch-semantics, same clearSentinel handling) -- which makes it easy to accidentally cross-wire them (e.g. a copy-paste slip that reads p.ImplementedBy into applied.VerifiedBy or vice versa) without any existing test catching it, since no prior test named either resolver or exercised the pair together. This test proves three things no single-field test can: (1) an UPDATE proposal setting ONLY implemented_by leaves the existing verified_by completely untouched, (2) an UPDATE proposal setting ONLY verified_by leaves the existing implemented_by completely untouched, and (3) the two fields clear INDEPENDENTLY via their own clearSentinel -- clearing one never clears or otherwise disturbs the other. Together these are exactly what "orthogonal, never aliased" means operationally: mutating one dimension of a SpecLink cannot leak into or erase the other.
- `func TestApply_Requirement_SettledTransitionStampsSettledAt(t *testing.T)`
  TestApply_Requirement_SettledTransitionStampsSettledAt covers the OTHER half of the settled_at contract: a genuine DRAFT -> SETTLED transition (not a same-status content edit) DOES stamp settled_at to today, when the proposal doesn't supply an explicit settled_at itself.
- `func TestApply_Requirement_UpdateAppendsHistory(t *testing.T)`
- `func TestApply_Requirement_UpdateLastReviewedAtWithEvidenceSucceeds(t *testing.T)`
  TestApply_Requirement_UpdateLastReviewedAtWithEvidenceSucceeds proves the gate is satisfiable, not just a blanket ban: supplying evidence alongside last_reviewed_at on a ProposedRequirement UPDATE still works.
- `func TestApply_Requirement_UpdateLastReviewedAtWithoutEvidenceFails(t *testing.T)`
  TestApply_Requirement_UpdateLastReviewedAtWithoutEvidenceFails is the regression guard for the closed loophole: a plain ProposedRequirement UPDATE that sets last_reviewed_at (or review_after) with no evidence must be rejected, exactly like a ProposedReviewMark with no evidence is (TestApply_ReviewMark_WithoutEvidenceFails). Before this fix, ProposedRequirement.mutate coalesced last_reviewed_at/review_after with no gate at all, so a routine content-editing UPDATE could silently ride a freshness stamp through unattested -- R-requirement-freshness-fields' own last_reviewed_at was stamped this way. validate() now requires non-empty evidence whenever either field is being set, regardless of whether the proposal resolves to CREATE or UPDATE in mutate().
- `func TestApply_Requirement_UpdateOmittedBlockedOnPreservesExisting(t *testing.T)`
  TestApply_Requirement_UpdateOmittedBlockedOnPreservesExisting pins the unchanged patch semantics: an UPDATE proposal that OMITS blocked_on (an empty string, not the sentinel) must preserve whatever blocked_on was already set — this is the existing coalesceStr behavior, and resolveBlockedOn must not break it while adding the clear path.
- `func TestApply_Requirement_UpdateOmittedEnforceabilityPreservesExisting(t *testing.T)`
  TestApply_Requirement_UpdateOmittedEnforceabilityPreservesExisting pins the unchanged patch semantics alongside the fix above: an UPDATE proposal that OMITS enforceability (empty string) must still preserve whatever enforceability was already set, exactly as blocked_on/why/etc. already do.
- `func TestApply_Requirement_UpdateRealBlockedOnReplacesExisting(t *testing.T)`
  TestApply_Requirement_UpdateRealBlockedOnReplacesExisting pins the normal replace case: an UPDATE proposal with a real non-empty blocked_on value replaces whatever was there before (including replacing one real value with another, not just setting from empty).
- `func TestApply_Requirement_UpdateReviewAfterWithoutEvidenceFails(t *testing.T)`
  TestApply_Requirement_UpdateReviewAfterWithoutEvidenceFails covers the review_after half of the same gate -- either freshness field alone must trigger the evidence requirement, not just last_reviewed_at.
- `func TestApply_Stakeholder(t *testing.T)`
- `func TestApply_Stakeholder_DuplicateIDFails(t *testing.T)`

## `internal/proposal/validate.go`

пакет `proposal`

**Функции:**

- `func Validate(p Proposal) error`
  Validate runs a proposal's own kind-specific validation (the same check internal/proposal.Apply runs internally before mutating a graph), exposed so callers can validate a proposal BEFORE writing it to disk (e.g. `hotam propose`) without duplicating any per-kind rule. It performs no disk I/O and does not mutate any graph.

## `internal/recorder/canon/display_test.go`

пакет `hotamspec`

**Функции:**

- `func TestFact_ErrorMatchesWrappedSentinel(t *testing.T)`
- `func TestFact_WithTolerance(t *testing.T)`
- `func TestRenderValue_StructByField(t *testing.T)`
- `func TestStructEqualityStaysFieldStrict(t *testing.T)`
- `func TestTypedValue_ErrorIsItsMessage(t *testing.T)`
- `func TestTypedValue_StructIsAnObject(t *testing.T)`
- `func TestWithInput_StructShowsWhatWentIn(t *testing.T)`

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
| `fileSuffix` | `string` |  |  |
| `caseContext` | `*CaseContext` |  |  |
| `caseInput` | `*TypedValue` |  |  |
| `caseExpected` | `*TypedValue` |  |  |

**Методы:**

- `func (s *Scenario) Eq(label string, got, want any) bool`
  Eq asserts got == want and records the outcome with the VALUE taken from execution, not from the author's hand: the recorded StepThen's Desc is `label + " " + renderValue(got)`, so the narrated number/string is whatever the code actually produced -- an author cannot write "born 1990" in the text while the code asserts 1987.  EQUALITY RULE (strict on type and on value): after dereferencing non-nil pointers on both sides, got and want must have the SAME dynamic type AND hold the same data (sameData), never merely print alike: []string{""} differs from []string{}. Floats compare by their bits; a struct with unexported fields that writes its own text (time.Time) compares by that text. So Eq("x", 1, 1.0) FAILS (int vs float64). ERRORS: a want that is a non-nil error also matches any got error that wraps it (errors.Is), so a sentinel matches itself returned with added context; otherwise errors compare by type and Error() text like any value. A nil slice and an empty slice of the same type are equal: both mean "no items". CONVENIENCE FOR CONSTANTS: Go erases "untyped constant" at runtime, so a want whose type is a predeclared default constant type (bool, int, rune/ int32, float64, string) is converted to got's type when got's basic kind is in the same family (bool; any int/uint kind; float32/float64; string) and the conversion is lossless (round-trips; no overflow/truncation). Hence Eq("year", BirthYear(1987), 1987) and Eq("kind", Kind("a"), "a") pass, while int vs float never converts across families. On mismatch it reports via t.Errorf (non-fatal, like Then) including label, both renderings and types. A comparison involving a TypedValue instead uses exact structural identity, so byte payloads, scalar kinds, diagnostic-field presence, and float bits remain distinct without changing ordinary Fact behavior. Prefer Eq for value facts ("blocker_count is 0"), Then for boolean predicates ("sign-off is rejected").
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
- `func (s *Scenario) requireWholeTranslation(rt recordT)`
  requireWholeTranslation fails a story worded in a language only in part: its page would mix two languages. A story that already failed or was skipped may have stopped halfway and is left alone.
- `func (s *Scenario) writeArtifact(rt recordT, dir string)`
  writeArtifact renders s as canonical JSON and writes it to \<dir>/\<reqID>__\<sanitized test name>.json, called from the t.Cleanup NewScenario registers in record-mode. verdict is "pass" unless rt reports the test already Failed() by the time Cleanup runs (t.Failed() reflects every t.Error/t.Errorf/t.Fatal call made during the test, including ones this Scenario's own Then steps made, and any the test's surrounding code made directly) -- so verdict is a DERIVED summary of the same signal go test's own PASS/FAIL line already carries, never a second, independently -trackable notion of success a forged artifact could disagree with go test's real exit code about.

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
  MarshalJSON preserves explicit empty byte, object, and ordered array payloads.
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
  Observe describes an actual comparison using Scenario.Eq's equality and lossless-constant coercion rules. Fact reports a failed comparison to its real testing.T when it receives it through Observed.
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

## `internal/recorder/canon/hotamspec_test.go`

пакет `hotamspec`

**Функции:**

- `func TestArtifactFileName_SanitizesSubtestSlashes(t *testing.T)`
  TestArtifactFileName_SanitizesSubtestSlashes proves artifactFileName turns a subtest's "/"-separated Name() into a filesystem-safe file name (Windows rejects "/" in a path component outright).
- `func TestAtomMethodIdentityAndRejection(t *testing.T)`
- `func TestAtomsExecuteOnceAndKeepDistinctArtifacts(t *testing.T)`
- `func TestEqPreservesNilAndEmptyExpectedEvidence(t *testing.T)`
- `func TestFactRecordsNestedFailureAndKeepsEmptyExpectedValue(t *testing.T)`
- `func TestFailedFactCannotProducePassingRelation(t *testing.T)`
- `func TestHoldsDuplicateExpectationDoesNotExecute(t *testing.T)`
- `func TestHoldsRuleKeepsNestedFailureAndOptions(t *testing.T)`
- `func TestNewScenario_NoRecordDirEnv_WritesNoArtifact(t *testing.T)`
  TestNewScenario_NoRecordDirEnv_WritesNoArtifact proves record-mode is strictly opt-in: with RecordDirEnv unset (the default, what a plain `go test` run always sees), NewScenario must not write anything to disk even though the scenario runs to completion normally.
- `func TestNewScenario_RecordMode_DeterministicAcrossRuns(t *testing.T)`
  TestNewScenario_RecordMode_DeterministicAcrossRuns proves the byte-identical contract the scenario-spec design demands: running the identical scenario twice (two separate record dirs, two separate fakeRecordT instances sharing the same test Name()) must produce byte-identical artifact content.
- `func TestNewScenario_RecordMode_VerdictFailWhenThenFails(t *testing.T)`
  TestNewScenario_RecordMode_VerdictFailWhenThenFails proves verdict tracks the test's real Failed() state, not an independently-tracked notion of success: a Scenario whose Then step fails must record verdict "fail".
- `func TestNewScenario_RecordMode_WritesCanonicalArtifact(t *testing.T)`
  TestNewScenario_RecordMode_WritesCanonicalArtifact proves the core record-mode contract: with RecordDirEnv set, a Scenario's Cleanup writes \<dir>/\<reqID>__\<TestName>.json holding the expected Artifact shape, verdict "pass" for an all-true scenario.
- `func TestObjectTypedComparisonKeepsIntegerAndTextFieldsDistinct(t *testing.T)`
- `func TestPairsToFacts_PreservesOrderNotSorted(t *testing.T)`
- `func TestRenderValue_Determinism(t *testing.T)`
- `func TestRenderValue_MapIsSortedByKey(t *testing.T)`
- `func TestRenderValue_PointerDereferencesNotAddress(t *testing.T)`
- `func TestScenario_Eq_CanonicalRendering(t *testing.T)`
  TestScenario_Eq_CanonicalRendering proves got/want go through renderValue: float uses the shortest round-trippable form, maps are key-sorted, pointers are dereferenced (never a 0x address) -- and rendering BOTH sides through the same canonical form makes map-literal inequality (same content, Go's randomized iteration) not a false mismatch.
- `func TestScenario_Eq_DescIsGotNotWant(t *testing.T)`
  TestScenario_Eq_DescIsGotNotWant is the anti-self-deception check: if Eq rendered want (instead of got) into the desc, the failing-case assertion "born 1987" would fail -- i.e. the desc contract above is load-bearing, not vacuous.
- `func TestScenario_Eq_FailingReportsErrorfWithGotAndWant(t *testing.T)`
  TestScenario_Eq_FailingReportsErrorfWithGotAndWant proves the failing branch: Eq returns false, calls t.Errorf exactly once (non-fatal, no Fatalf), and the message names the label plus BOTH renderings. The recorded desc still shows got (the executed value), with Passed=false.
- `func TestScenario_Eq_PassingRecordsGotValue(t *testing.T)`
  TestScenario_Eq_PassingRecordsGotValue proves Eq's core contract: on a passing comparison no error is reported, the recorded step is a StepThen with Passed=true, and its Desc embeds renderValue(got) -- the value from EXECUTION, not the author's hand. The desc assertion is deliberately written against got: asserting the rendered want instead would pass even if Eq rendered want by mistake, which is exactly the author-lies-in-text hazard Eq exists to close.
- `func TestScenario_Eq_TypeStrictness(t *testing.T)`
  TestScenario_Eq_TypeStrictness: Eq requires identical dynamic type (after pointer deref) plus identical rendering; untyped-constant convenience converts want to got's same-family named type only when lossless.
- `func TestScenario_GivenWhenThen_HappyPath(t *testing.T)`
- `func TestScenario_Given_OddKVPairsFailsFatally(t *testing.T)`
- `func TestScenario_In_PartialTranslationIsRecordedAsFailed(t *testing.T)`
- `func TestScenario_In_RefusesWhatHasNoPlace(t *testing.T)`
- `func TestScenario_In_StoppedStoryIsNotJudged(t *testing.T)`
- `func TestScenario_In_WordsTheWholeStoryOrFails(t *testing.T)`
- `func TestScenario_In_WordsTitleAndLastStep(t *testing.T)`
- `func TestScenario_Steps_ReturnsDefensiveCopy(t *testing.T)`
- `func TestScenario_Then_RecordsFailureViaErrorf(t *testing.T)`
- `func TestTypedComparisonsPreserveScalarAndDiagnosticBoundaries(t *testing.T)`
- `func TestWithCaseRecordsRealIdentityAndIndependentTypedEvidence(t *testing.T)`
- `func TestWithCaseRejectsMissingDuplicateAndUnavailableIdentityBeforeExecution(t *testing.T)`
- `func TestWithCaseSharesOracleAcrossDifferentPropertyAtoms(t *testing.T)`
- `func TestWithWhen_ExplicitWhenWins(t *testing.T)`
  TestWithWhen_ExplicitWhenWins: explicit When suppresses the default (no duplicate), and WithWhen inserts only once.
- `func TestWithWhen_NotAppliedWithoutOption(t *testing.T)`
  TestWithWhen_NotAppliedWithoutOption: plain scenarios record no When.
- `func TestWithWhen_RendersLikeExplicitWhen(t *testing.T)`
  TestWithWhen_RendersLikeExplicitWhen: a default When yields exactly the steps an explicit When placed before the first Then would.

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

## `internal/rules/attention_test.go`

пакет `rules`

**Функции:**

- `func TestDoubtNeedsResolver(t *testing.T)`
- `func TestDoubtThreshold(t *testing.T)`
- `func TestFootingIsStale(t *testing.T)`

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
  У конфликта, который держат открытым, есть хотя бы два выхода с разными id, из которых можно выбрать not: Если у открытого конфликта меньше двух выходов, выбирать не из чего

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

## `internal/rules/conflict_test.go`

пакет `rules`

**Функции:**

- `func TestActingJudgeIsOutside(t *testing.T)`
- `func TestAxisChoiceIsDeclared(t *testing.T)`
- `func TestChoiceIsOpen(t *testing.T)`
- `func TestDeciderIsKnown(t *testing.T)`
- `func TestDeciderIsNamed(t *testing.T)`
- `func TestIdentityIsDerived(t *testing.T)`
- `func TestJudgeIsOutside(t *testing.T)`
- `func TestOutcomeIsJustified(t *testing.T)`
- `func TestSidesAreAtLeastTwo(t *testing.T)`
- `func TestStageIsConflictStage(t *testing.T)`
- `func TestTensionHasAxis(t *testing.T)`
- `func TestTensionHasContext(t *testing.T)`
- `func TestTensionHasResolver(t *testing.T)`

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

## `internal/rules/crystal_test.go`

пакет `rules`

**Функции:**

- `func TestDiscardIsHistory(t *testing.T)`
- `func TestPlacementIsFrameworkInvariant(t *testing.T)`
- `func TestPlacementIsIndexed(t *testing.T)`
- `func TestRejectionIsSurfaced(t *testing.T)`
- `func TestRulingIsHistory(t *testing.T)`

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

## `internal/rules/domain_test.go`

пакет `rules`

**Функции:**

- `func TestBodyFitsDepth(t *testing.T)`
- `func TestBodyFitsStatements(t *testing.T)`
- `func TestCitationHasRunnableCode(t *testing.T)`
- `func TestClaimAuthorityIsBinding(t *testing.T)`
- `func TestJurisdictionIsInForce(t *testing.T)`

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

## `internal/rules/door_test.go`

пакет `rules`

**Функции:**

- `func TestDoorStaysOpen(t *testing.T)`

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

## `internal/rules/history_test.go`

пакет `rules`

**Функции:**

- `func TestRevisionIsDated(t *testing.T)`
- `func TestRevisionIsInOrder(t *testing.T)`
- `func TestRevisionSaysWhatChanged(t *testing.T)`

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

## `internal/rules/machine_test.go`

пакет `rules`

**Функции:**

- `func TestGuardPremiseIsOnRecord(t *testing.T)`
- `func TestMachineCanRest(t *testing.T)`
- `func TestMachineIsDeterministic(t *testing.T)`
- `func TestMachineIsReachable(t *testing.T)`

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

## `internal/rules/node_test.go`

пакет `rules`

**Функции:**

- `func TestAnchorNamesItsKind(t *testing.T)`
- `func TestBeliefIsKnown(t *testing.T)`
- `func TestFormulaIsAbsentOrReal(t *testing.T)`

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

## `internal/rules/operator_test.go`

пакет `rules`

**Функции:**

- `func TestActorActsForStakeholder(t *testing.T)`
- `func TestDelegateHasPlace(t *testing.T)`
- `func TestGoalStageIsKnown(t *testing.T)`
- `func TestLoadIsWithinLimit(t *testing.T)`
- `func TestOperatorStageIsKnown(t *testing.T)`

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

## `internal/rules/record_test.go`

пакет `rules`

**Функции:**

- `func TestAcceptanceStanding(t *testing.T)`
- `func TestIntroductionHasDirector(t *testing.T)`
- `func TestIntroductionHasGoal(t *testing.T)`
- `func TestIntroductionHasPurpose(t *testing.T)`
- `func TestMarkedPairState(t *testing.T)`
- `func TestQualificationHasRationale(t *testing.T)`
- `func TestQualificationIsAuthored(t *testing.T)`
- `func TestQualificationNamesProfile(t *testing.T)`
- `func TestQualificationNamesSource(t *testing.T)`
- `func TestReadingHasReader(t *testing.T)`
- `func TestReadingHasReaderKind(t *testing.T)`
- `func TestReadingHasReason(t *testing.T)`
- `func TestReadingHasVerdict(t *testing.T)`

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

## `internal/rules/requirement_test.go`

пакет `rules`

**Функции:**

- `func TestAttestationIsGiven(t *testing.T)`
- `func TestDecisionTagHasForm(t *testing.T)`
- `func TestDecisionTagIsFree(t *testing.T)`
- `func TestDecisionTagIsOnOpen(t *testing.T)`
- `func TestEnforceabilityIsKnown(t *testing.T)`
- `func TestEnforcementIsKnown(t *testing.T)`
- `func TestProofIsReal(t *testing.T)`
- `func TestQuestionIsStated(t *testing.T)`
- `func TestRequirementStageIsKnown(t *testing.T)`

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

## `internal/rules/selection_test.go`

пакет `rules`

**Функции:**

- `func TestSelectionIsConfident(t *testing.T)`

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

## `internal/rules/signal_test.go`

пакет `rules`

**Функции:**

- `func TestAspirationDecayDays(t *testing.T)`
- `func TestAspirationIsDecayed(t *testing.T)`
- `func TestCloseableDebtIsPiledUp(t *testing.T)`
- `func TestCloseableDebtTolerated(t *testing.T)`
- `func TestDraftBacklogIsOverhung(t *testing.T)`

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
  Вариант, выбранный в подтверждении, — один из вариантов его конфликта not: Подтверждение с вариантом, которого у конфликта нет, отвергается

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

## `internal/rules/signoff_test.go`

пакет `rules`

**Функции:**

- `func TestChosenWayIsOnRecord(t *testing.T)`
- `func TestSignedDecisionIsConsistent(t *testing.T)`
- `func TestStandoffIsConverged(t *testing.T)`
- `func TestTestimonyIsByStakeholder(t *testing.T)`
- `func TestTestimonyKeepsWords(t *testing.T)`
- `func TestTestimonyNamesDecider(t *testing.T)`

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

## `internal/rules/stage_test.go`

пакет `rules`

**Функции:**

- `func TestGatePlaceTreatment(t *testing.T)`
- `func TestPassageCarriesEvidence(t *testing.T)`
- `func TestPassageIsByStakeholder(t *testing.T)`
- `func TestPassageKeepsWords(t *testing.T)`
- `func TestPassageNamesSigner(t *testing.T)`
- `func TestPostponementHasReason(t *testing.T)`
- `func TestPostponementNamesRealConflict(t *testing.T)`
- `func TestStepIsInOrder(t *testing.T)`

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

## `internal/rules/text_test.go`

пакет `rules`

**Функции:**

- `func TestAbridgedShort(t *testing.T)`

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

## `internal/rules/topic_test.go`

пакет `rules`

**Функции:**

- `func TestShelfIsInContents(t *testing.T)`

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
