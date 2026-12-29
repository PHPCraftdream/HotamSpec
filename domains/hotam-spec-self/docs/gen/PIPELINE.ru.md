<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# PIPELINE.md — Обзор домена: устройство по этапам (Hotam-Spec)

> Создано `hotam gen-spec` from `domains/hotam-spec-self/graph.json`. Не редактировать вручную.

Создано по узлам `Process` домена (§Process — включаемый аспект поведения: Lifecycle, упорядоченные Steps, роли и drives_entities) и EntityTypes, которыми эти процессы управляют. Это связное описание всего домена, показывающее, как он работает от начала до конца, без чтения исходной прозы.

---

## Текущее состояние (создано по типизированным данным — актуальный ответ на вопрос «где мы сейчас»)

- **Конфликты** — всего 9: решено 9 · удержано 0 · не разрешено 0

_Раздел пересоздаётся при каждом `hotam gen-spec` по `gate_signoffs` и жизненным циклам конфликтов. При расхождении с авторской прозой ниже актуален ИМЕННО этот раздел._

## Процесс `PR-closed-loop`

The methodology's own process modeled as a Process node — eating its own dog food at the behavioral altitude (R-process-aspect-first).

### Этапы

| Стадия | Вход | Выход | Gate | Кто утверждает |
|---|---|---|---|---|
| diagnose | — | — | — | `operator` |
| propose | — | — | — | `operator` |
| approve | — | — | — | `resolver` |
| apply | — | — | — | `operator` |
| regenerate | — | — | — | `operator` |
| verify | — | — | — | `operator` |

### Поток

```mermaid
flowchart LR
    SPR_closed_loop_diagnose["diagnose"]
    SPR_closed_loop_propose["propose"]
    SPR_closed_loop_approve["approve"]
    SPR_closed_loop_apply["apply"]
    SPR_closed_loop_regenerate["regenerate"]
    SPR_closed_loop_verify["verify"]
    SPR_closed_loop_diagnose --> SPR_closed_loop_propose
    SPR_closed_loop_propose --> SPR_closed_loop_approve
    SPR_closed_loop_approve --> SPR_closed_loop_apply
    SPR_closed_loop_apply --> SPR_closed_loop_regenerate
    SPR_closed_loop_regenerate --> SPR_closed_loop_verify
```
