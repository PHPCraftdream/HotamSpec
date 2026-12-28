# Playbooks — band-specific operator procedures

Each file in this directory is a playbook for one `hotam what-now` priority band. A
playbook tells the AI operator exactly what to do when the harness surfaces an
action in that band, so that every action follows the closed-loop discipline
(R-active-loop-playbook-doc): the AI proposes, the resolver approves, the applier
mechanically writes the change.

## Index

| Band | File |
|------|------|
| P4 OPEN_ITEM | [P4-OPEN-ITEM.md](P4-OPEN-ITEM.md) |

The other bands have no playbook; follow the action text `hotam what-now` prints.

## How playbooks connect to the closed loop

```
what-now → band → playbook → ProposedConflictTransition / ProposedRequirement JSON
                                           ↓ resolver approves out-of-band
                              hotam land → graph.json + documents → hotam all-violations
```

The operator NEVER edits the domain's `graph.json` by hand. Every change flows
through a resolver-approved JSON proposal written by the operator and applied
mechanically (R-ai-presents-not-decides, §Proposal).

Requirements of a domain with `requirements_authority: "code"` change in its Go code and reach the graph through
`hotam sync-domain`, not through a proposal.
