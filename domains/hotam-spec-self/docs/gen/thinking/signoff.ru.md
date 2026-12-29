<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Signoff

## Канон

The frozen provenance payload (decided_by + date + verbatim + instrument + chosen_variant) attached to a node a human resolver decided on; not a node type, a payload like Variant.

## Описание

Every resolver-approved transition (Conflict -> DECIDED/HELD, Assumption -> HOLDS/DEAD/IMPLEMENTS) MUST be auditable from the substrate. Before this record, decided_by lived only in the gitignored proposal JSON and evaporated when the writer landed. The Signoff payload closes that gap — it is NOT a new node type, it is a payload attached to the node the human already governed (the same rationale that keeps Variant a payload on Conflict).

## Обоснование

WHY instrument is an explicit SEAM (not a hidden assumption): the resolver has not yet decided whether to bind provenance to git commit authorship or a cryptographic signature; instrument names HOW this signoff was captured today and leaves room for git/crypto without reshaping the record. WHY date is the only (coarse) timestamp: this wave fixes provenance, not temporal modeling — ISO YYYY-MM-DD is enough to say 'WHEN did the resolver sign'.
