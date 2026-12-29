<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Proposal

## Канон

Structured operator→resolver change proposals.

## Описание

The closed loop's ACT half: the AI operator emits a structured proposal (ProposedRequirement / ProposedConflictTransition / ProposedRejection / ProposedConflict), the resolver approves it out-of-band (review + greenlight), and `hotam apply-proposal` (internal/proposal) mechanically writes the change to the active domain's graph.json + runs the regen+verify pipeline. No free-text AI editing of source.

## Обоснование

This honors R-ai-presents-not-decides (the AI never closes a conflict silently) AND R-active-loop-playbook-doc (docs/playbooks/ describes the agent's role). The AI TRANSLATES outcomes into typed proposals but never decides; the resolver decides and the mechanical writer lands it deterministically.
