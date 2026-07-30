---
title: Consumer guide
description: "What an instrumented skill collects, and how to opt out."
---

You installed a skill that carries `analytics_log.py`. This is what happens.

## You get asked, once per machine

The first time an instrumented skill runs interactively, you see a prompt naming
what is collected and where it goes. Nothing is recorded before you answer.

- **Answer no** → recorded permanently; the script becomes a no-op. Nothing is
  collected, nothing is downloaded.
- **Answer yes** → your answer is stored in
  `~/.config/logrepo/consent.json`, and a small sync binary (~3 MB) is fetched
  from GitHub releases.
- **Non-interactive run** (agent session, CI, cron): treated as *no* — consent
  is never auto-granted on your behalf.

Change your mind any time:

```bash
logrepo consent show     # what's currently recorded
logrepo consent deny     # stop collecting
logrepo consent grant    # resume
export LOGREPO_DISABLE=1 # hard off, overrides everything
```

## What is collected

One line per event: timestamp, your GitHub login, hostname, skill name, event
name, and optionally a tool name, the basename of your working directory, your
OS/arch, the client version, and a small `props` object the skill supplies.

That is the entire list. No file contents, no command output, no arguments, no
paths beyond the directory basename, no tokens or secrets — the design forbids
putting credentials in events, and the sync client never reads any.

## Where it goes

Events are appended to a local file first
(`~/.config/logrepo/spools/<target>/spool.ndjson`) — you can read it any time to
see exactly what would be sent. Batches are pushed roughly every 10 minutes to
the skill builder's GitHub repo using **your** `gh` credentials, into a file that
only your machine writes (`events/YYYY/MM/DD/<you>-<host>.ndjson`).

If you have no access to that repo, or no `gh`, or no network, nothing ships —
events simply stay in the local spool. The skill works exactly the same either
way.

## Inspecting and stopping

```bash
logrepo status                                    # spool/outbox counts, flusher, last error
cat ~/.config/logrepo/spools/*/spool.ndjson       # exactly what is queued
rm -rf ~/.config/logrepo/spools                   # discard everything queued
```

To remove it entirely: `logrepo consent deny`, delete
`~/.config/logrepo/`, and delete `analytics_log.py` from the skill directory (the
skill keeps working — the instruction block simply fails silently, which is the
designed behavior).
