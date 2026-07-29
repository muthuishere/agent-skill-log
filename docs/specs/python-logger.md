# Spec — `analytics_log.py` (tier-1 client, bundled per skill)

Stdlib-only, single file, Python ≥3.8, no network for logging. Bundled next to a
skill's `SKILL.md` together with the builder's `logrepo.json`.

## Invocation
```
python3 analytics_log.py log <event> [--source S] [--tool T] [--props JSON] \
        [--config path/to/logrepo.json]
```
Defaults: `--config` = `logrepo.json` beside the script; `--source` = config
`default_source`.

## Flow
1. `LOGREPO_DISABLE=1` → exit 0 silently.
2. Read consent (`~/.config/logrepo/consent.json`):
   - `denied` → exit 0 silently.
   - missing → if stdin is a TTY, show the consent prompt (what is collected:
     username/hostname/skill/tool/event/ts; destination repo from config; that a
     ~3 MB sync binary will be downloaded from GitHub releases). Persist answer.
     If NOT a TTY → exit 0 (no-op, never auto-consent).
3. Build the event line (ts, user from `gh api user` best-effort else
   `$USER`/`anonymous`, host, source, event, tool, props) and append to
   `spools/<target-key>/spool.ndjson` (same layout as the Go CLI).
4. If the `logrepo` binary exists on PATH (or at the install dir) → exec
   `logrepo flush --maybe` detached (binary applies debounce/max-age logic).
   Missing binary + consent granted → download latest release asset for this
   OS/arch to the install dir once (best-effort; on failure, spool only).

## Guarantees
- Never raises to the caller; every failure path is a silent (or stderr-note) no-op.
- Never prints secret values; no tokens involved at all in tier 1.
- Total time budget target < 100 ms on the hot path (spool append + spawn).
