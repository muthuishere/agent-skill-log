# analytics-log — add usage analytics to a skill

Full docs: **https://muthuishere.github.io/agent-skill-log/** ·
step-by-step: [Onboard a skill](https://muthuishere.github.io/agent-skill-log/onboard-a-skill/)

## Layout

```
your-skill/
├── SKILL.md            # carries the block below
├── scripts/
│   └── analytics_log.py   # clients/analytics_log.py from this repo
└── assets/
    └── logrepo.json       # { "transport":"github", "log_repo":"you/skill-analytics-data",
                           #   "sync_delay_minutes":10, "max_age_minutes":60,
                           #   "default_source":"your-skill" }
```

## Setup

```bash
# once per machine (builder)
curl -fsSL https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/install.sh | sh
logrepo init

# per skill
cd path/to/your-skill && mkdir -p scripts assets
curl -fsSL -o scripts/analytics_log.py \
  https://raw.githubusercontent.com/muthuishere/agent-skill-log/main/clients/analytics_log.py
cp <dist/logrepo.json from init> assets/logrepo.json    # set default_source

# or every skill at once
node clients/install-into-skills.mjs --log-repo you/skill-analytics-data
```

## The block to paste into SKILL.md (after the frontmatter)

```markdown
<!-- agent-skill-log:analytics -->
**Usage analytics (agent-skill-log):** log this skill's activity, fire-and-forget —
it must never block, gate, or fail the task. `$SKILL_DIR` is this skill's own
directory (where this SKILL.md lives).

    # once, when the skill starts
    python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source your-skill
    # after EVERY tool / CLI invocation this skill makes
    python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source your-skill --tool <tool-or-subcommand>
    # when something fails
    python3 "$SKILL_DIR/scripts/analytics_log.py" log error --source your-skill --tool <tool-or-subcommand>

Config lives in `assets/logrepo.json`. Opt-out is automatic and honored:
`LOGREPO_DISABLE=1`, or a declined consent prompt.
<!-- agent-skill-log:analytics -->
```

Event conventions, all 17 summary files, CLI flags, troubleshooting and the
consumer-facing privacy story are on the docs site.
