# hotam-dev (archived 2026-12-25)

A domain that modelled how this repository was developed in July 2026: waves,
commits, spawns, verification gates. Nobody maintained it afterwards and the
process it describes is no longer the one in use, so it left `domains/`
(delegation DG-7).

`graph.json`, `graph.lock` and `manifest.json` are kept as they were: tests read
them as a real consumer-shaped domain. Do not edit them. The generated documents
are in the git history before this commit; to bring the domain back, move the
three files to `domains/hotam-dev/` and run `hotam gen-spec --domain domains/hotam-dev`.
