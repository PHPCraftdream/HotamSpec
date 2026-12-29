<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
### Текущее состояние (создано `hotam gen-spec` — не редактировать вручную)
<!-- hotam-publication-date: 2026-12-29 -->

- **приоритетное действие:** [P1] СТРУКТУРА для `R-write-carries-debt-it-did-not-introduce` — [check_verified_by_test_passes] verified_by entry "cmd/hotam/carried_violations_test.go:TestCmdLand_CarriesDebtItDidNotIntroduce": test TestCmdLand_CarriesDebtItDidNotIntroduce FAILS when actually run (`go test -run '^TestCmdLand_CarriesDebtItDidNotIntroduce$'`) -- a red or non-compiling proof does not satisfy verified_by. Output:
- **долг:** 243/331 SETTLED ENFORCED · 6 DRAFT · 0 OPEN · 0 устранимый долг (ENFORCEABLE, пока PROSE/STRUCTURAL) · 48 ждут отсутствующей возможности
- **граф:** 416 узлов (req+conflict+assumption); бюджет OP-director 150000 символов (CRYSTAL_CHARS) — кристалл 24439 символов (запас 125561)
- **кристалл:** OK — ниже порога предупреждения 130000 символов (лимит хоста 150000)
- контекст: UNMEASURED — измерение рабочего контекста требует взаимодействия с хостом, которого фреймворк не затрагивает (R-work-within-launch-dir); измерение проводится только если локальные данные stdin честно содержат ctx_pct — R-unmeasured-cipher-names-host-boundary