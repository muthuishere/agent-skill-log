# ADR 0008 — Server-side aggregation; UI as a template repo; event-driven refresh

**Status:** accepted · 2026-07-30

## Context
N machines pushing summaries would race; dashboards should improve centrally and be
owned per builder.

## Decision
- Clients only append events. An `aggregate.yml` Action in each log repo (single
  writer, concurrency-grouped) rebuilds `summary/*.json` on every push — grouped by
  day, skill (source), user, host, tool — then fires `repository_dispatch` at the
  builder's UI repo.
- The UI repo is instantiated from the public template `agent-skill-log-ui-template`
  (`gh repo create --template`): static dashboard + `logui.config.json` + a workflow
  that pulls summaries and publishes GitHub Pages on dispatch.
- `logrepo ui` serves the same dashboard locally via `gh api` for private/free use.

## Consequences
- Summaries always reflect merged truth; dashboards refresh moments after a flush
  with no scheduler anywhere; template fixes propagate to new instantiations.
