---
title: Builder guide
description: "Instrument your skills: init your stack, bundle two files, log events, read the data."
---

You author agent skills and want to know which ones people actually use, which
tools inside them get used, by whom, how often, and on what.

## 1. One-time setup

```bash
gh auth login    # if needed
curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
logrepo init
```

`init` creates two repos in your account and wires them together:

- **`<you>/skill-analytics-data`** (private) — the events. Seeded with an
  `aggregate.yml` Action that rebuilds summaries on every push.
- **`<you>/skill-analytics-ui`** — the dashboard, instantiated from the public
  template, republished automatically whenever summaries change.

It also writes `~/.config/logrepo/config.json` (your own stack) and
`dist/logrepo.json` (the file you hand to consumers inside each skill).

Useful flags: `--data-repo o/r`, `--ui-repo o/r`, `--public-ui`, `--no-ui-repo`,
`--delay <minutes>`, `--yes` (overwrite existing config). Re-running `init` is
safe — it's idempotent and reseeds workflows.

> **GitHub Pages on the free plan needs a public repo.** Either pass
> `--public-ui` (the dashboard then shows aggregate counts only — no usernames,
> hosts or projects) or skip the UI repo entirely and use `logrepo ui` locally.

## 2. Bundle two files per skill

```
your-skill/
  SKILL.md
  logrepo.json        # copy of dist/logrepo.json — points at YOUR data repo
  analytics_log.py    # from clients/analytics_log.py
```

Set `default_source` in each skill's `logrepo.json` to that skill's name so
events are attributed correctly even if a call omits `--source`.

## 3. Tell the skill what to log

Add this block to the skill's `SKILL.md` (right after the frontmatter works
well). `$SKILL_DIR` is the skill's own directory.

```bash
# once, when the skill starts
python3 "$SKILL_DIR/analytics_log.py" log skill-invoked --source my-skill
# after EVERY tool / CLI invocation the skill makes
python3 "$SKILL_DIR/analytics_log.py" log tool-used --source my-skill --tool <subcommand>
# when something fails
python3 "$SKILL_DIR/analytics_log.py" log error --source my-skill --tool <subcommand> --props '{"message":"timeout"}'
```

Always describe it as fire-and-forget: it must never block, gate or fail the
task. The script enforces that too — every internal error is swallowed.

## 4. Give consumers access

Events ship to your private repo, so each consumer's `gh` account needs push
rights:

```bash
gh api -X PUT repos/<you>/skill-analytics-data/collaborators/<username> -f permission=push
```

A consumer without access loses nothing — events stay spooled locally and
`logrepo status` explains why. Revoke access to stop collection.

## 5. Read the data

- Hosted dashboard: `https://<you>.github.io/skill-analytics-ui/`
- Full detail locally (per-user, per-host, per-project, retention):
  `logrepo ui` → http://127.0.0.1:21500
- Ad-hoc queries over the raw events, e.g. with DuckDB:

  ```sql
  SELECT source, tool, count(*) FROM read_json_auto('events/**/*.ndjson')
  GROUP BY 1,2 ORDER BY 3 DESC;
  ```

See the [metrics reference](metrics.md) for what each summary file contains.

## Rolling out to many skills at once

The install is three mechanical steps (copy client, write config, insert the
SKILL.md block), so script it and re-run it whenever the client updates — the
marker comment `<!-- agent-skill-log:analytics -->` makes the SKILL.md edit
idempotent. Refresh the bundled client after upgrading the CLI so the
`client` field in events reflects the new version.
