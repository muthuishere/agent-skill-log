# ADR 0005 — Two-tier client: bundled Python logger + on-demand Go binary, consent first

**Status:** accepted · 2026-07-30

## Context
Consumers must not preinstall anything, telemetry must be consensual and
transparent, and analytics must never break a skill.

## Decision
- **Tier 1 — `analytics_log.py`** (stdlib-only, bundled in each skill): spools the
  event locally. No network, no git. On first ever use per machine it asks the user
  to enable analytics and to download the sync binary, stating exactly what is
  collected (username, hostname, skill, tool, event, timestamp) and where it goes.
  Consent is stored in `~/.config/logrepo/consent.json`.
- **Tier 2 — the Go `logrepo` binary**: downloaded from GitHub releases only after
  consent; does flush/init/status/ui/aggregate.
- No consent on file + non-interactive context → silent no-op (never auto-consent,
  never block or fail the skill). Denied consent → permanent no-op until
  `logrepo consent` re-runs the prompt. `LOGREPO_DISABLE=1` always wins.

## Consequences
- Consumers see one clear prompt, once per machine; builders bundle two small files.
- Binary absence degrades gracefully: events wait in the spool.
