---
title: Metrics & event schema
description: Every event field and every summary file, explained.
---

## The event

One NDJSON line per event:

```json
{"ts":"2026-07-30T09:12:44Z","user":"muthuishere","host":"newmac",
 "source":"chrome-agent","event":"tool-used","tool":"post-linkedin",
 "os":"darwin","arch":"arm64","project":"deemwar-site","client":"py/0.2.0",
 "props":{"duration_ms":1200}}
```

| field | set by | meaning |
|---|---|---|
| `ts` | client | RFC3339 UTC at log time |
| `user` | client | `gh` login (falls back to `$USER`, then `anonymous`) |
| `host` | client | machine hostname |
| `source` | caller | **skill name** — the primary grouping dimension |
| `event` | caller | `skill-invoked`, `tool-used`, `completed`, `error` |
| `tool` | caller | tool or subcommand the event concerns |
| `os` / `arch` | client | platform, filled automatically |
| `project` | client | basename of the working directory — which repo it was used in |
| `client` | client | `go/<version>` or `py/<version>` — adoption of client upgrades |
| `props` | caller | free JSON object, keep under 1 KB, never secrets |

Standard event names keep summaries comparable across skills: **`skill-invoked`**
once on entry, **`tool-used`** per tool call, **`completed`** on success,
**`error`** on failure (put the reason in `props.message`).

## Summary files

Rebuilt by the aggregation Action on every push, from all events ever recorded.

| file | shape | answers |
|---|---|---|
| `meta.json` | `{generated, total_events}` | is the pipeline fresh? |
| `daily.json` | `{"2026-07-30": 41}` | volume over time |
| `by-skill.json` | `{skill: count}` | which skills get used |
| `by-tool.json` | `{tool: count}` | which tools inside them |
| `by-event.json` | `{event: count}` | invocations vs errors |
| `by-os.json` | `{darwin: 9}` | platform mix |
| `by-hour.json` | `{"00".."23": count}` | time-of-day pattern (UTC) |
| `by-weekday.json` | `{Monday: count}` | weekday pattern |
| `by-project.json` | `{repo: count}` | where a skill is used |
| `by-client.json` | `{"py/0.2.0": count}` | client-version rollout |
| `by-user.json` | `{user: count}` | who uses them |
| `by-host.json` | `{host: count}` | which machines |
| `by-skill-daily.json` | `{skill: {day: count}}` | per-skill trend |
| `by-skill-tool.json` | `{skill: {tool: count}}` | tool mix within a skill |
| `users-per-skill.json` | `{skill: distinct users}` | reach, not just volume |
| `active-days.json` | `{user: distinct days}` | retention / stickiness |
| `recent.json` | last 500 events | the live feed and filters |

Public dashboards render only the aggregate files; the user, host, project,
client, retention and raw-feed panels appear on private Pages and `logrepo ui`
only.

## Querying raw events

Summaries are for the dashboard; raw NDJSON answers anything else. In a clone of
the data repo:

```sql
-- DuckDB: tool usage per skill per week
SELECT source, tool, date_trunc('week', CAST(ts AS TIMESTAMP)) AS wk, count(*)
FROM read_json_auto('events/**/*.ndjson')
GROUP BY 1,2,3 ORDER BY 4 DESC;
```

```bash
# jq: error rate per skill
jq -rs 'group_by(.source)[] | "\(.[0].source) \([.[]|select(.event=="error")]|length)/\(length)"' \
  events/**/*.ndjson
```
