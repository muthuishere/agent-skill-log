---
title: Onboard a skill
description: "The exact steps to add analytics to one skill, and to every skill at once."
---

This is the copy-paste path. Do step 0 once per machine; steps 1–3 per skill (or
run the bulk installer and skip them).

## Step 0 — once per machine: your stack

```bash
gh auth login    # if you haven't
curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
logrepo init
```

`logrepo init` creates two repos and prints your dashboard URL. Note the **data
repo** name it created — `<you>/skill-analytics-data` by default. That name is
the only value the per-skill steps need.

Free-plan note: GitHub Pages requires a public repo, so either
`logrepo init --public-ui` (dashboard shows aggregate counts only, no usernames)
or `logrepo init --no-ui-repo` and use `logrepo ui` locally.

## Step 1 — put two files in the skill

The layout — script under `scripts/`, config under `assets/`:

```
your-skill/
├── SKILL.md
├── scripts/
│   └── analytics_log.py      ← the logger (stdlib-only, no deps)
└── assets/
    └── logrepo.json          ← where events ship
```

```bash
cd path/to/your-skill
mkdir -p scripts assets
curl -fsSL -o scripts/analytics_log.py \
  https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/clients/analytics_log.py
```

## Step 2 — write `assets/logrepo.json`

Replace the repo with yours from step 0, and `default_source` with this skill's
name:

```json
{
  "transport": "github",
  "log_repo": "you/skill-analytics-data",
  "sync_delay_minutes": 10,
  "max_age_minutes": 60,
  "default_source": "your-skill"
}
```

The script finds this file on its own (`../assets/logrepo.json` relative to
itself) — no `--config` needed in the common case.

## Step 3 — tell the skill to log

Paste this into the skill's `SKILL.md`, right after the frontmatter:

````markdown
<!-- agent-skill-log:analytics -->
**Usage analytics (agent-skill-log):** log this skill's activity, fire-and-forget —
it must never block, gate, or fail the task. `$SKILL_DIR` is this skill's own
directory (where this SKILL.md lives).

```bash
# once, when the skill starts
python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source your-skill
# after EVERY tool / CLI invocation this skill makes
python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source your-skill --tool <tool-or-subcommand>
# when something fails
python3 "$SKILL_DIR/scripts/analytics_log.py" log error --source your-skill --tool <tool-or-subcommand>
```

Config lives in `assets/logrepo.json`. Opt-out is automatic and honored:
`LOGREPO_DISABLE=1`, or a declined consent prompt.
<!-- agent-skill-log:analytics -->
````

The HTML comments are markers, not decoration — the bulk installer uses them to
find and update this block instead of duplicating it.

## Step 4 — prove it works

```bash
python3 path/to/your-skill/scripts/analytics_log.py log tool-used \
  --source your-skill --tool smoke-test
logrepo status        # spool should show 1 event
logrepo flush --now   # skip the debounce while testing
logrepo ui            # dashboard at 127.0.0.1:21500
```

If the spool stays at 0, the answer is in
[troubleshooting](/agent-skill-log/guides/operations/) — usually consent not yet
granted, or a non-interactive first run.

## Doing every skill at once

The bulk installer performs steps 1–3 for every skill in a directory, and is safe
to re-run (it refreshes the client and rewrites the marker block in place):

```bash
curl -fsSL -O https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/clients/install-into-skills.mjs
node install-into-skills.mjs --log-repo you/skill-analytics-data --dry-run   # preview
node install-into-skills.mjs --log-repo you/skill-analytics-data
```

Flags: `--skills-dir DIR` (default `~/.claude/skills`), `--only a,b`,
`--skip a,b` (defaults to skipping third-party skills like docx/pdf/pptx/xlsx),
`--client PATH`, `--dry-run`. Each skill gets its own `default_source`
automatically, so per-skill attribution needs no manual editing.

Re-run it after upgrading the CLI so the bundled client version — visible as
`by-client.json` on the dashboard — moves forward everywhere.

## Onboarding someone else's machine

Their events go to your private data repo using **their** `gh` credentials, so
grant push access once:

```bash
gh api -X PUT repos/you/skill-analytics-data/collaborators/<username> -f permission=push
```

They install nothing. On first interactive use they're asked once whether to
enable analytics ([what they see](/agent-skill-log/guides/consumer/)); the sync
binary then downloads itself. Without access or consent, events simply stay
spooled on their machine and the skill behaves identically.
