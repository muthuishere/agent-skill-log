# Spec — `logrepo` CLI (Go, single static binary)

Config dir: `~/.config/logrepo` (`%LOCALAPPDATA%\logrepo` on Windows);
override with `$LOGREPO_HOME`.

```
~/.config/logrepo/
  config.json                      # user's own stack (builder)
  consent.json                     # {"status":"granted|denied","ts":...}
  identity.json                    # cached gh login
  spools/<target-key>/spool.ndjson # target-key = sanitized repo/endpoint
  spools/<target-key>/outbox/batch-<nano>.ndjson
  spools/<target-key>/flusher.lock
```

## Commands
- `logrepo init` — builder onboarding. Flags: `--data-repo`, `--ui-repo`,
  `--public-ui`, `--no-ui-repo`, `--delay`, `--yes`. Steps: verify `gh auth` →
  create data repo (private) + seed `aggregate.yml`, `logrepo.json`, README →
  create UI repo from template (`--template muthuishere/agent-skill-log-ui-template`)
  + set `logui.config.json` + enable Pages → write user config → write
  `dist/logrepo.json` (the file to bundle in skills) and print adoption snippet.
- `logrepo log <event> [--config p] [--source s] [--tool t] [--props json]` —
  append to the target's spool; then max-age check → `flush --now`, else ensure
  debounced flusher (ADR 0004). Exit 0 fast; never network in-process.
- `logrepo flush [--now|--wait] [--config p]` — acquire per-target lock; optional
  sleep; rotate spool→outbox; ship ALL outbox batches via transport; delete on
  success only.
- `logrepo status` — per-target spool/outbox counts, flusher state, consent,
  config paths, last error.
- `logrepo aggregate --repo <dir>` — rebuild `summary/*.json` from `events/`
  (used by the Action; walks tree, groups per event-schema spec).
- `logrepo ui [--port 21500] [--repo owner/name]` — serve embedded dashboard on
  127.0.0.1; fetch `summary/*.json` live via `gh api` (no clone).
- `logrepo consent [grant|deny|show]` — manage/re-run the consent prompt.

## Transports (ADR 0009)
- `github`: GET contents sha → append → PUT (retry ×3 on 409/422-sha with re-GET,
  exponential backoff). Path: `events/YYYY/MM/DD/<user>-<host>.ndjson` (UTC of ship
  day is fine; per-event day comes from `ts` during aggregation — shard day is
  transport detail, not truth).
- `http`: POST gzip NDJSON to `endpoint`; header `Authorization: Bearer $<token_env>`
  read at send time only. Success = 2xx.

## config / logrepo.json
```json
{ "transport": "github",
  "log_repo": "muthuishere/agent-skill-log-data",
  "ui_repo": "muthuishere/agent-skill-log-ui",
  "sync_delay_minutes": 10, "max_age_minutes": 60,
  "default_source": "unknown" }
```
http variant: `{"transport":"http","endpoint":"https://...","token_env":"X_TOKEN"}`

## Behavior rules
- `LOGREPO_DISABLE=1` → every command that would record/ship is a no-op (exit 0).
- Denied consent → `log`/`flush` no-op (exit 0). CLI presence implies builder
  intent, but consent gate still honored for uniformity.
- All failures in `log` are soft (stderr note, exit 0) — analytics never breaks a
  skill. `flush` may exit non-zero (retried later).
- Release: goreleaser-style matrix (darwin/linux/windows × amd64/arm64) via
  Actions on tag; `install.sh` + `install.ps1` fetch latest release to
  `~/.local/bin` / `%LOCALAPPDATA%\logrepo\bin`.
