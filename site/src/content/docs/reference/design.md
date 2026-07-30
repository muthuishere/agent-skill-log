---
title: Design records (ADRs)
description: The nine decisions behind the architecture, plus specs and spike results.
---

Full text lives in the repo under
[`docs/adr/`](https://github.com/muthuishere/agent-skill-log/tree/main/docs/adr).

| # | Decision | Why |
|---|---|---|
| [0001](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0001-git-as-analytics-store.md) | A GitHub repo is the analytics store | free, permanent, auditable, queryable; no vendor, no server |
| [0002](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0002-two-personas-builder-consumer.md) | Two personas: builders and consumers | builders init once and bundle a config; consumers set up nothing |
| [0003](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0003-gh-cli-transport-no-git-clone.md) | Ship via `gh`, never git clones | no ssh keys, no disk state, no merge conflicts, Windows works |
| [0004](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0004-debounced-flusher-no-cron.md) | Debounced self-spawning flusher | batching without cron or a daemon; self-heals after downtime |
| [0005](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0005-two-tier-client-consent-first.md) | Two-tier client, consent first | a tiny bundled Python logger; the binary downloads only after consent |
| [0006](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0006-per-writer-shards-multi-spool.md) | Per-writer shards, per-target spools | conflict-free concurrent writers; one machine can serve many builders |
| [0007](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0007-access-model-and-privacy.md) | Access = GitHub grants; UI privacy rules | revoke by removing access; public dashboards show aggregates only |
| [0008](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0008-server-side-aggregation-ui-template.md) | Server-side aggregation, UI from a template | one writer for summaries; dashboards refresh on dispatch |
| [0009](https://github.com/muthuishere/agent-skill-log/blob/main/docs/adr/0009-pluggable-transport.md) | Pluggable transport: `github` or `http` | same client for a repo or any ingest endpoint |

## Specs

[`docs/specs/`](https://github.com/muthuishere/agent-skill-log/tree/main/docs/specs) —
[event schema & storage layout](https://github.com/muthuishere/agent-skill-log/blob/main/docs/specs/event-schema.md),
[CLI](https://github.com/muthuishere/agent-skill-log/blob/main/docs/specs/cli.md),
[python logger](https://github.com/muthuishere/agent-skill-log/blob/main/docs/specs/python-logger.md),
[UI template & workflows](https://github.com/muthuishere/agent-skill-log/blob/main/docs/specs/ui-template.md).

## Spikes

[`docs/spikes/spike-results.md`](https://github.com/muthuishere/agent-skill-log/blob/main/docs/spikes/spike-results.md)
records the mechanics proven against real repos before any of this was built:
Contents API create-then-append with sha round-trip, seeding a workflow through
that same API, the `repository_dispatch` chain, and cross-platform builds with
detached process spawning.
