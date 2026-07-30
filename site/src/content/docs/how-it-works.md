---
title: How it works
description: The path an event takes from a skill to a live dashboard, and why each hop is shaped that way.
---

```
skill (any machine, any OS)
  └─ analytics_log.py  → local spool          (instant, no network)
       └─ logrepo flush  → debounced batch     (10 min, or 1 h self-heal)
            └─ gh Contents API → events/YYYY/MM/DD/<user>-<host>.ndjson
                 └─ aggregate Action → summary/*.json
                      └─ repository_dispatch → dashboard republishes (Pages)
```

## Logging is local and instant

`analytics_log.py` appends one JSON line to
`~/.config/logrepo/spools/<target>/spool.ndjson` and returns. No network call, no
git, no blocking. Every internal failure is swallowed — analytics can never break
the skill that called it.

## Shipping is debounced, not scheduled

There is no cron and no daemon. Logging itself ensures a flusher exists: if none
is running, it spawns a detached one that sleeps the debounce window, rotates the
spool into an outbox, and ships everything accumulated. A burst of fifty events
becomes one commit. If the oldest unshipped event is older than `max_age_minutes`
(default 1 h — say a machine rebooted mid-wait), the next event flushes immediately.

Batches are deleted only after a successful push, so an offline machine simply
retries later. Nothing is lost, nothing is sent twice.

## One writer per file

Each machine appends only to `events/YYYY/MM/DD/<gh-login>-<hostname>.ndjson`. Two
people, or twenty, can push at the same moment without ever touching the same
file — so there are no merge conflicts to resolve, at any fleet size. A sha
conflict can only mean your *own* two processes raced, which a re-read and retry
settles.

## Aggregation happens server-side

Clients never write summaries. An Action in the data repo (single writer,
concurrency-grouped) rebuilds all seventeen `summary/*.json` files on every push
and commits them with `[skip ci]`. That keeps summaries consistent with the merged
truth no matter how many machines report.

## The dashboard refreshes itself

After aggregating, the data repo fires a `repository_dispatch` at the dashboard
repo, which pulls the summaries and republishes Pages. No polling, no schedule —
the chain is event-driven end to end, and typically completes in under a minute.

## Transport is pluggable

The default ships through `gh` to a GitHub repo. Setting
`{"transport":"http","endpoint":"…","token_env":"…"}` in `logrepo.json` sends the
same batches as gzipped NDJSON to any collector instead — spool, debounce and
retry semantics unchanged, and skills need no edit. The token's value is read from
the environment at send time and never stored or logged.

## Why git as the store

Free, permanent, and auditable: `git log` on a shard is the trail of who reported
what and when, and any aggregate can be rebuilt from raw events forever. Access
control is repo access — revoking a collaborator stops collection. The tradeoff is
that this is agent-scale analytics (thousands of events a day), not per-pageview
web analytics; batching keeps it far below any API limit.

The reasoning behind each choice is recorded in the
[ADRs](/agent-skill-log/reference/design/).
