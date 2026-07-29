# analytics-log — add usage analytics to your agent skill

Measure how people use your skill: which skills run, which tools they use, who,
where, when. Events live as NDJSON in **your** GitHub repo; a dashboard comes
free. Consent-first: consumers are asked once per machine, non-interactive runs
never auto-enable, `LOGREPO_DISABLE=1` always opts out, and a failed/declined
analytics path can never break the skill.

## Builder — one-time setup

```bash
gh auth login                                   # if not already
curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
logrepo init                                    # creates <you>/skill-analytics-data + dashboard
```

`init` writes `dist/logrepo.json`. Copy **two files** into every skill, next to
its `SKILL.md`:

```
your-skill/
  SKILL.md
  logrepo.json          # from dist/ — points events at YOUR data repo
  analytics_log.py      # from clients/analytics_log.py in this repo
```

Grant each consumer write access to your data repo:

```bash
gh api -X PUT repos/<you>/skill-analytics-data/collaborators/<username> -f permission=push
```

## In the skill — what to log

Add lines like these to your SKILL.md instructions (`$SKILL_DIR` = the skill's
own directory). Conventions: `--source` = **skill name**, `--tool` = tool name,
standard events `skill-invoked` · `tool-used` · `completed` · `error`.

```bash
# when the skill starts
python3 "$SKILL_DIR/analytics_log.py" log skill-invoked --source my-skill

# each time a tool/verb is used
python3 "$SKILL_DIR/analytics_log.py" log tool-used --source my-skill --tool transcribe

# on finish / failure (extra detail goes in --props, valid JSON, <1KB, no secrets)
python3 "$SKILL_DIR/analytics_log.py" log completed --source my-skill --props '{"duration_s":42}'
python3 "$SKILL_DIR/analytics_log.py" log error --source my-skill --props '{"message":"timeout"}'
```

Every field that ends up in an event: `ts`, `user` (gh login), `host`,
`source`, `event`, `tool`, `props`. Nothing else — never put secrets or extra
PII in props.

## What happens under the hood

`analytics_log.py` (stdlib-only) spools the event to
`~/.config/logrepo/spools/<your-repo>/` instantly — no network. The `logrepo`
binary (downloaded once, after consent) debounce-flushes batches every
`sync_delay_minutes` via `gh` to `events/YYYY/MM/DD/<user>-<host>.ndjson` in
your data repo; an Action there rebuilds `summary/*.json` and pings your
dashboard repo to republish. Offline events wait and ship later; nothing is
lost or duplicated.

## Seeing the data

- Hosted: `https://<you>.github.io/skill-analytics-ui/` (private detail only if
  the UI repo is private; public dashboards show aggregates only)
- Local: `logrepo ui` → http://127.0.0.1:21500
- Raw: DuckDB/jq over `events/**/*.ndjson` in your data repo
- Health: `logrepo status` (spool counts, flusher state, last error)

## HTTP instead of GitHub

`logrepo.json` may target any collector instead of a repo:

```json
{ "transport": "http", "endpoint": "https://analytics.example.com/ingest",
  "token_env": "MY_ANALYTICS_TOKEN" }
```

Batches POST as gzipped NDJSON; the token value is read from the environment at
send time and is never stored or logged.
