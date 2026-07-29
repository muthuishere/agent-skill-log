# Spec — Event schema and storage layout

## Event (one NDJSON line)
```json
{"ts":"2026-07-30T09:12:44Z","user":"muthuishere","host":"newmac",
 "source":"chrome-agent","event":"tool-used","tool":"post-linkedin",
 "props":{"duration_ms":1200}}
```

| field | req | rule |
|---|---|---|
| `ts` | ✓ | RFC3339 UTC, client clock at `log` time |
| `user` | ✓ | `gh` login (cached); `"anonymous"` if unavailable |
| `host` | ✓ | `os.Hostname()` |
| `source` | ✓ | **skill name** — the primary grouping dimension |
| `event` | ✓ | verb-ish name: `skill-invoked`, `tool-used`, `error`, … |
| `tool` |  | tool name when the event concerns a tool |
| `props` |  | free JSON object; must be valid JSON; keep < 1 KB |

Unknown fields are preserved. Never put secrets/PII beyond user+host in events.

## Storage (log repo)
```
events/YYYY/MM/DD/<user>-<host>.ndjson   # per-writer shard, append-only
summary/                                  # Action-owned, never client-written
  daily.json          {"2026-07-30": 41, ...}
  by-skill.json       {"chrome-agent": 120, ...}          # from source
  by-user.json        {"muthuishere": 200, ...}
  by-host.json
  by-tool.json
  by-skill-daily.json {"chrome-agent": {"2026-07-30": 12}, ...}
  recent.json         [last 500 events, newest first]
  meta.json           {"generated": ts, "total_events": n}
logrepo.json                              # repo-level notes (retention, owner)
.github/workflows/aggregate.yml
```
Standard event names skills should use: `skill-invoked`, `tool-used`,
`completed`, `error` (with `props.message`).
