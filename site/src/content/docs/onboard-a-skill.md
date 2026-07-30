---
title: Onboard a skill
description: "The exact steps to add analytics to one skill, and to every skill at once."
---

Do step 0 once per machine. After that, `logrepo onboard` does a skill in one
command — the manual steps are documented below it in case you want to see or
script exactly what it does.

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

## The one-command way

```bash
cd path/to/your-skill
logrepo onboard
```

It writes `scripts/analytics_log.py` (carried inside the binary — no download)
and `assets/logrepo.json` (log repo from your config, `default_source` taken from
the skill's `name:` frontmatter or its directory name), then asks:

```
How should the logging instructions be added?
  1) update SKILL.md in place  (recommended)
  2) write assets/analytics-instructions.md and reference it yourself
  3) just print the block, change nothing
```

Choose 1 and it inserts the instruction block after the frontmatter — or refreshes
the existing one, so re-running is always safe.

**It only ever touches a real skill folder.** A folder counts as one when it
contains `SKILL.md`. If the directory you pointed at has none, `onboard` asks for
the right path and installs nothing until it finds one — it never creates a
`SKILL.md`, and if there's nobody to ask (a piped or scripted run) it stops with a
non-zero exit and writes no files at all.

Non-interactive equivalents: `--update-skill`, `--separate-file`, `--print-only`.
Other flags: `--source <name>`, `--log-repo owner/name`, and `--all
[--skills-dir DIR]` to do every skill in a skills directory at once (defaults to
`~/.claude/skills`, skips third-party skills, never prompts).

```bash
logrepo onboard --all                  # every skill, update each SKILL.md
logrepo onboard . --print-only         # see the block without touching anything
```

Everything below is the same thing done by hand.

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

```bash
logrepo onboard --all                       # ~/.claude/skills
logrepo onboard --all --skills-dir /path    # anywhere else
```

Each skill gets its own `default_source`, third-party skills are skipped, and the
marker block is rewritten in place rather than duplicated — so re-run it after
upgrading the CLI to push the newer client everywhere (visible as
`by-client.json` on the dashboard).

A Node equivalent with `--dry-run`, `--only` and `--skip` filters also ships as
[`clients/install-into-skills.mjs`](https://github.com/muthuishere/agent-skill-log/blob/main/clients/install-into-skills.mjs)
if you prefer scripting the rollout without the binary.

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
