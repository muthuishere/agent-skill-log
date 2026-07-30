---
title: CLI commands
description: Every logrepo command, flag, config key and environment variable.
---

## Commands

### `logrepo init`
Builder onboarding: provisions the data repo (with its aggregation workflow) and a
dashboard repo from the template, stores the cross-repo token secret, writes
`~/.config/logrepo/config.json`, and emits `dist/logrepo.json`. Idempotent.

`--data-repo o/r` · `--ui-repo o/r` · `--public-ui` · `--no-ui-repo` ·
`--delay <minutes>` · `--yes` (overwrite an existing user config)

### `logrepo onboard [skill-dir]`
Add analytics to a skill: writes `scripts/analytics_log.py` (embedded in the
binary) and `assets/logrepo.json`, then updates `SKILL.md` — interactively asking
whether to edit it in place, write `assets/analytics-instructions.md` instead, or
just print the block. Requires a real skill folder: with no `SKILL.md` it asks for
the path and, failing that, exits non-zero having written nothing (it never
creates a `SKILL.md`). Idempotent; also removes an older flat-layout install.

`--all` (every skill in a skills dir, never prompts) · `--skills-dir DIR` ·
`--source <name>` · `--log-repo owner/name` · `--update-skill` ·
`--separate-file` · `--print-only`

### `logrepo log <event>`
Append one event to the local spool, then ensure a flusher. Never blocks on the
network; all failures are soft.

`--source <skill>` · `--tool <name>` · `--props '<json>'` · `--config <path>`

### `logrepo flush`
Ship the spool and any outbox batches for one target.

`--now` (immediately) · `--wait` (sleep the debounce window first) ·
`--maybe` (only ensure a flusher exists) · `--config <path>`

### `logrepo status`
Consent, configured stack, and per target: spool count, outbox count, flusher
state, last error.

### `logrepo aggregate --repo <dir>`
Rebuild `summary/*.json` from `events/`. Used by the aggregation Action; run it
locally against a clone for offline analysis.

### `logrepo ui`
Serve the full-detail dashboard locally, reading summaries through `gh api` — no
clone, no hosting, always private.

`--port <n>` (default 21500) · `--repo owner/name`

### `logrepo consent [grant|deny|show|ask]`
Manage the per-machine consent record.

### `logrepo version`

## Config

`~/.config/logrepo/config.json` is your own stack; a skill's bundled
`logrepo.json` (via `--config` or `$LOGREPO_CONFIG`) takes precedence for calls
from that skill.

```json
{ "transport": "github",
  "log_repo": "you/skill-analytics-data",
  "ui_repo": "you/skill-analytics-ui",
  "sync_delay_minutes": 10,
  "max_age_minutes": 60,
  "default_source": "my-skill" }
```

HTTP transport:

```json
{ "transport": "http",
  "endpoint": "https://analytics.example.com/ingest",
  "token_env": "MY_ANALYTICS_TOKEN" }
```

Resolution order: `--config <path>` → `$LOGREPO_CONFIG` →
`~/.config/logrepo/config.json` → built-in defaults.

## Environment

| var | effect |
|---|---|
| `LOGREPO_DISABLE=1` | hard off — `log` and `flush` become no-ops |
| `LOGREPO_HOME` | override the config/spool directory |
| `LOGREPO_CONFIG` | default config path for calls without `--config` |
| `LOGREPO_BIN_DIR` | install target for `install.sh` (default `~/.local/bin`) |

## On-disk layout

```
~/.config/logrepo/          # %LOCALAPPDATA%\logrepo on Windows
  config.json  consent.json  identity.json
  spools/<target>/spool.ndjson
  spools/<target>/outbox/batch-<nano>.ndjson
  spools/<target>/flusher.lock
  spools/<target>/last-error
```
