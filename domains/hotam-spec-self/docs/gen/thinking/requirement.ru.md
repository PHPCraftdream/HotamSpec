<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Requirement

## Канон

A claim the system shall satisfy, written as executable code; at its best an atom: a method of an object whose test generates the text.

## Описание

A Requirement that is a rule of one object is an atom: a method that does exactly what it says, and the test that runs it (the hotamspec recorder) is also the generator of its text, so one run proves the behavior and emits a minimal sentence that mirrors back into the same code. Any other requirement is worded by hand and proven by a check, a scenario or a test; one that only a person can judge says so. As a graph node it is a claim the system shall satisfy, written machine-checkable where possible and otherwise EARS-style ('the system shall ...'). It is NOT a truth: it changes, it contradicts its siblings, and it rests on assumptions that can die. The contradiction itself never lives here; it lives on the Conflict connector node (§Conflict).

## Обоснование

Relations are typed links by id (not a generic graph): refines and depends_on are the SUPPORTIVE non-adversarial edges. A contradiction is deliberately NOT among them — you cannot express a conflict as a Requirement field, because a conflict belongs to neither requirement. This is the structural enforcement of 'conflict is a node, not an edge'.
