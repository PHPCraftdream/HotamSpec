<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Lifecycle

## Канон

The generic state-machine value-type (framework keystone).

## Описание

Every modeled state machine (Requirement.status, Conflict.lifecycle, and future Operator/Process lifecycles) MUST validate against a framework-supplied Lifecycle constant. This module ships the SHAPE (State / Transition / Lifecycle) plus the canonical framework instances (RequirementStatusLifecycle and ConflictLifecycle). It is content-free: no business data lives here.

## Обоснование

WHY one module, two constants: Requirement.status and Conflict.lifecycle are BOTH hand-rolled prefix-test state machines with the same shape. Generalizing them into Lifecycle makes the stored strings the single source of truth, adds a structural invariant that validates stored values against canonical states, and establishes the keystone so Operator.lifecycle / Goal.status / Process.lifecycle in later phases can reuse it — no parallel machinery.
