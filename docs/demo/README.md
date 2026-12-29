# Worked examples

Each example is a small complete domain in [`cmd/hotam/testdata/corpus/`](../../cmd/hotam/testdata/corpus/README.md).
CI takes every one of them from an empty directory to `0 violations` (`TestExternal_UniversalityCorpus`), so they work
with the current engine. Read the model and its test side by side.

| To describe | Look at |
|---|---|
| objects with fields, yes/no rules with a "no" case, a capped fee | [library](../../cmd/hotam/testdata/corpus/library/spec/model/library.go) · [test](../../cmd/hotam/testdata/corpus/library/spec/model/library_test.go) |
| **start here for behaviour**: facts, rules, a decision with a named reason, the action, its result | [worklog](../../cmd/hotam/testdata/corpus/worklog/spec/model/work.go) · [test](../../cmd/hotam/testdata/corpus/worklog/spec/model/work_test.go) · [the pattern](../DESCRIBING-ANY-SPEC.md#behaviour-fact-rule-decision-action-result) |
| an order life cycle, refused transitions, a story of several steps | [shop](../../cmd/hotam/testdata/corpus/shop/spec/model/order.go) · [test](../../cmd/hotam/testdata/corpus/shop/spec/model/order_test.go) · [scenarios](../../cmd/hotam/testdata/corpus/shop/spec/model/scenario_test.go) |
| money, rounding, rate tables, parsing and validation errors | [pricing](../../cmd/hotam/testdata/corpus/pricing/spec/model/tax.go) · [test](../../cmd/hotam/testdata/corpus/pricing/spec/model/model_test.go) |
| who may do what | [access](../../cmd/hotam/testdata/corpus/access/spec/model/access.go) · [test](../../cmd/hotam/testdata/corpus/access/spec/model/access_test.go) |
| dates and "now" | [clock](../../cmd/hotam/testdata/corpus/clock/spec/model/subscription.go) · [test](../../cmd/hotam/testdata/corpus/clock/spec/model/subscription_test.go) |
| a large table of cases | [calendar](../../cmd/hotam/testdata/corpus/calendar/spec/model/calendar.go) · [test](../../cmd/hotam/testdata/corpus/calendar/spec/model/calendar_test.go) |
| randomness, laws that hold for every input | [lottery](../../cmd/hotam/testdata/corpus/lottery/spec/model/draw.go) · [test](../../cmd/hotam/testdata/corpus/lottery/spec/model/draw_test.go) |
| an external service | [payments](../../cmd/hotam/testdata/corpus/payments/spec/model/checkout.go) · [test](../../cmd/hotam/testdata/corpus/payments/spec/model/checkout_test.go) |
| two languages | [counter](../../cmd/hotam/testdata/corpus/counter/spec/model/counter.go) · [test](../../cmd/hotam/testdata/corpus/counter/spec/model/counter_test.go) |
| rules that cannot be run, rejected ideas, assumptions, a conflict and its decision | [clinic](../../cmd/hotam/testdata/corpus/clinic/spec/requirements.go) and the proposals beside it |
| an analyst's message turned into requirements point by point | [parcels](../../cmd/hotam/testdata/corpus/parcels/spec/requirements.go) · [the message](../../cmd/hotam/testdata/corpus/parcels/spec/sources/2026-12-15-delivery.md) |

To try one: `hotam init-project try --domain library`, copy the example's `spec/` over `try/domains/library/spec/`, merge
the `manifest` keys of its `corpus.json` into `try/domains/library/manifest.json`, and continue from step 4 of the
[quickstart](../QUICKSTART-CONSUMER.md) inside `try/`, with `domains/library` for `domains/main`. `clinic` also has proposals to apply before and after `sync-domain`; the
[corpus page](../../cmd/hotam/testdata/corpus/README.md) gives the order.

The framework uses the same means on itself: the rules of a well-formed graph are methods in
[`internal/rules`](../../internal/rules/conflict.go) with [their examples](../../internal/rules/conflict_test.go), and
[this page](../../domains/hotam-spec-self/docs/gen/spec/internal/rules.md) is generated from them. The rest of its
generated documents are in [`domains/hotam-spec-self/docs/gen/`](../../domains/hotam-spec-self/docs/gen/).
