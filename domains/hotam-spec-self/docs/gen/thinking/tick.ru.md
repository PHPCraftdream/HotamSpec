<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Tick

## Канон

One advisory pass of the loop: load the graph, diagnose, show the resolver what needs attention. Run by hand as `hotam what-now`.

## Описание

One pass of the closed loop: load the graph, collect the violations, the reflection findings and the attention signals, and print them by priority. It is ADVISORY: it presents the next-action surface to the resolver; it does not itself mutate the graph.

## Обоснование

WHY advisory (not auto-acting): the hard boundary forbids the AI from closing anything silently; the Tick's job is to make the operator's state and next correct action visible, not to take the resolver's decision. A structural failure in all_violations outranks every softer signal because a malformed graph makes all downstream diagnosis unreliable.
