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

## 2 & 3. Instrument each skill

Standard layout — logger under `scripts/`, config under `assets/`:

```
your-skill/
├── SKILL.md            # carries the analytics instruction block
├── scripts/
│   └── analytics_log.py
└── assets/
    └── logrepo.json    # default_source = this skill's name
```

The exact commands, the block to paste, and the bulk installer for doing every
skill at once are on [Onboard a skill](/agent-skill-log/onboard-a-skill/).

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

See the [metrics reference](/agent-skill-log/reference/metrics/) for what each summary file contains.

## Rolling out to many skills at once

```bash
curl -fsSL -O https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/clients/install-into-skills.mjs
node install-into-skills.mjs --log-repo you/skill-analytics-data --dry-run
node install-into-skills.mjs --log-repo you/skill-analytics-data
```

It creates `scripts/` + `assets/` in every skill under `~/.claude/skills`
(override with `--skills-dir`), gives each its own `default_source`, and inserts
the instruction block after the frontmatter. Re-running is safe: the
`<!-- agent-skill-log:analytics -->` markers let it rewrite the block in place, it
refreshes the bundled client, and it migrates any older flat-layout install.

Third-party skills (docx, pdf, pptx, xlsx, claude-api, jira, playwright-cli) are
skipped by default — override with `--skip` or target specific ones with
`--only a,b`. Nothing is ever committed to a git repo; review with
`git status` and commit when you are happy.

Re-run it after upgrading the CLI so the client version — visible as
`by-client.json` on the dashboard — moves forward everywhere.
