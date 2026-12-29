<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Context

## Канон

The operator's working-context fullness — MEASURED from a runtime stamp when the host gives one, else reported UNMEASURED, never guessed.

## Описание

§Context is the measurement of how full the operator's working context is, read from a runtime stamp (historically spec/.runtime/context.json written by the Python context_producer hook, removed in f61a574 and now Planned-only). It is the third cipher of the three-cipher pulse (top action / debt / context), rendered into LIVE-STATE. It is MEASURED, never guessed: the framework measures only if the local stdin payload honestly carries ctx_pct.

## Обоснование

WHY measured, not guessed (R-measure-context-size): a guessed context figure is theater — it lets the operator claim 'I have room' without evidence. Measuring from a runtime stamp keeps the cipher an honest vital sign and names the host boundary: the framework will not touch host cooperation to measure, so an unmeasured cipher explicitly says so rather than fabricating a number.
