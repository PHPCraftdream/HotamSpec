<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Более строгие правила, которые домен может принять

[Содержание](../../../SPEC.ru.md)

## Door

Door — переключатель манифеста, каким его помнит graph.lock и каким его сейчас показывает манифест.

**Поля:** Pinned (`bool`), Open (`bool`)

<a id="rule-R-door-stays-open"></a>

### Переключатель, с которым домен однажды видели, остаётся объявленным в его манифесте

**Объект и операция:** `Door.StaysOpen`

| Случай | Pinned | Open | Результат |
|---|---|---|---|
| door-kept | да | да | да |
| door-never-pinned | нет | нет | да |
| door-dropped | да | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-door-stays-open`

**Зачем:** An opt-in adds obligations. Without this a domain could escape a failing check by deleting the flag from its manifest.

**Код:** [`Door.StaysOpen`](../../../../../../../internal/rules/door.go) · **Доказано:** [`TestDoorStaysOpen`](../../../../../../../internal/rules/door_test.go), `check_discipline_ratchet`, `check_claim_authority_ratchet`, `check_public_surface_authority_ratchet`, `check_scenario_authority_ratchet`, `check_atom_shape_ratchet`

## Требования

<a id="rule-R-cited-model-is-complete"></a>

### `R-cited-model-is-complete`

В домене с discipline "full" у каждого экспортируемого метода модели, который утверждённое требование называет в implemented_by, есть тест со сценарием.

**Зачем:** A model proven in one method and silent about the rest reads as a finished specification while it is not.

**Доказано:** `check_model_complete` · **Опирается на:** [`R-scenario-spec-obligations-mechanically-enforced`](#rule-R-scenario-spec-obligations-mechanically-enforced)

<a id="rule-R-opt-in-trigger-owns-its-own-obligations"></a>

### `R-opt-in-trigger-owns-its-own-obligations`

Переключатель манифеста охватывает только те обязанности, которые он называл, когда домен его включил. Новый класс обязанностей ТРЕБУЕТ собственного переключателя и НЕ действует только потому, что включён более старый. Исправление в рамках уже принятых обязанностей нового переключателя не требует.

**Зачем:** A domain consented only to the obligations that existed when it set a flag. A new check that rides on that flag breaks domains that did nothing wrong, as happened with claim derivation under discipline "full", so a new duty gets its own separately named and ratcheted trigger.

**Судит человек** · **Опирается на:** [`R-scenario-spec-obligations-mechanically-enforced`](#rule-R-scenario-spec-obligations-mechanically-enforced)

<a id="rule-R-public-surface-authority-owns-its-own-obligations"></a>

### `R-public-surface-authority-owns-its-own-obligations`

Обязанность check_public_surface_linked_or_marked (каждый ЭКСПОРТИРУЕМЫЙ написанный вручную символ — метод, метод интерфейса, функция или конструктор верхнего уровня — ЛИБО назван в implemented_by утверждённого требования И полностью показан сценарием, ЛИБО несёт в комментарии явную пометку INFRASTRUCTURE:/IGNORED: с причиной) включается собственным переключателем public_surface_authority:"linked" (loader.PublicSurfaceAuthorityLinked), полностью НЕЗАВИСИМЫМ от discipline:"full". Она НЕ начинает действовать только потому, что домен уже включил discipline:"full" ради четырёх прежних обязанностей по спецификации из сценариев, и discipline:"full" для неё тоже НЕ нужен.

**Зачем:** The check check_model_complete sees only methods already cited, so an uncited public method, interface method or constructor went unnoticed. This inverse obligation is a new class of duty: adding it to discipline "full" would have broken domains that opted in before it existed, so it has its own one-way trigger.

**Доказано:** `check_public_surface_linked_or_marked`, `check_public_surface_authority_ratchet` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-scenario-authority-owns-its-own-obligations"></a>

### `R-scenario-authority-owns-its-own-obligations`

Обязанность check_scenario_quality включается собственным переключателем scenario_authority:"quality" (loader.ScenarioAuthorityQuality). Она такова: у утверждённого требования со сценарием хотя бы одна запись verified_by дала пройденный артефакт с непустым заголовком, с req_id, точно равным id этого требования, хотя бы с одним шагом Then и, если в сценарии есть шаг When, со строгим порядком Given, When, Then. Переключатель полностью НЕЗАВИСИМ от discipline:"full", claim_authority:"scenario" и public_surface_authority:"linked": обязанность НЕ начинает действовать только потому, что домен уже включил ЛЮБОЙ из этих трёх прежних, и ни один из них для неё НЕ нужен.

**Зачем:** A scenario with an empty title and an empty Then satisfied "has a scenario", so a claim could stand beside a proof that means nothing. Tightening an existing trigger would break domains that opted in under the old bar, so quality has its own one-way trigger.

**Доказано:** `check_scenario_quality`, `check_scenario_authority_ratchet` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-scenario-spec-obligations-mechanically-enforced"></a>

### `R-scenario-spec-obligations-mechanically-enforced`

В домене с discipline "full" каждое утверждённое требование подкреплено настоящей проверкой, настоящим тестом или рассказанным сценарием; исключения — требование INHERENTLY_PROSE и требование, которое называет в blocked_on, чего оно ждёт.

**Зачем:** Without a mechanical gate, a domain with no authored models passed every check, and the methodology was advice rather than an obligation. The exemption for blocked_on (delegation DG-5, 2026-12-15) lets an analyst record an accepted requirement that cannot be executed yet instead of leaving it DRAFT; a blank value is no excuse, and COVERAGE.md and UNENFORCED.md show the debt.

**Доказано:** `check_settled_requires_scenario`, `check_discipline_ratchet` · **Опирается на:** [`R-authored-spec-projections-are-derived`](document.md#rule-R-authored-spec-projections-are-derived)

<a id="rule-R-claim-authority-is-one-way"></a>

### `R-claim-authority-is-one-way`

Если домен однажды был с claim_authority "scenario", а его манифест больше этого не объявляет, об этом сообщается.

**Зачем:** Otherwise the claim drift check could be switched off silently by removing one manifest key.

**Доказано:** `check_claim_authority_ratchet` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](#rule-R-opt-in-trigger-owns-its-own-obligations)
