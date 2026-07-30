---
title: Quickstart
description: Install, provision your stack, instrument a skill, see the data.
---

## 1. Install the CLI

```bash
curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
```

macOS and Linux, amd64 and arm64. On Windows, download `logrepo_windows_<arch>.exe`
from the [latest release](https://github.com/muthuishere/agent-skill-log/releases/latest).
`gh` must be installed and authenticated (`gh auth login`) — it is the only
credential this tool uses.

## 2. Provision your stack

```bash
logrepo init
```

Creates `<you>/skill-analytics-data` (private, with an aggregation workflow) and
`<you>/skill-analytics-ui` (a dashboard from the template), writes
`~/.config/logrepo/config.json`, and emits `dist/logrepo.json` — the file you
bundle in each skill.

On the GitHub free plan, Pages needs a public repo: use `logrepo init --public-ui`
(dashboard shows aggregate counts only) or skip it and view everything locally
with `logrepo ui`.

## 3. Instrument a skill

Put the logger in `scripts/` and the config in `assets/`:

```bash
cd path/to/your-skill && mkdir -p scripts assets
curl -fsSL -o scripts/analytics_log.py \
  https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/clients/analytics_log.py
cp ~/path/to/dist/logrepo.json assets/logrepo.json   # from step 2
```

Then add to the skill's instructions:

```bash
python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source your-skill
python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source your-skill --tool <subcommand>
```

Full step-by-step (including doing every skill at once):
[Onboard a skill](/agent-skill-log/onboard-a-skill/).

## 4. See it

```bash
logrepo status        # what's spooled, flusher state, last error
logrepo flush --now   # skip the 10-minute debounce while testing
logrepo ui            # full-detail dashboard at 127.0.0.1:21500
```

The hosted dashboard is `https://<you>.github.io/skill-analytics-ui/`; it
republishes itself within a minute of each flush.

## 5. Let others' machines report

Events go to your private repo using each consumer's own `gh` credentials, so
grant them push access:

```bash
gh api -X PUT repos/<you>/skill-analytics-data/collaborators/<username> -f permission=push
```

Without access nothing is lost — events stay spooled on their machine, and the
skill behaves identically.

Next: the [builder guide](/agent-skill-log/guides/builder/) for the full setup, or
[how it works](/agent-skill-log/how-it-works/) for the mechanics.
