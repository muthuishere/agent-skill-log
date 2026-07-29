# ADR 0004 — Debounced self-spawning flusher; no cron, no daemon

**Status:** accepted · 2026-07-30

## Context
Events must batch (one commit per burst) without asking users to install cron/launchd
entries or run a daemon. Skills are the only guaranteed execution trigger.

## Decision
`logrepo log` appends to a local spool instantly, then:
1. If a flusher lockfile is fresh → done (a flusher is already waiting).
2. If the oldest unshipped event is older than `max_age_minutes` (default 60) →
   spawn `flush --now` (self-heal after downtime).
3. Otherwise spawn a detached `flush --wait` that sleeps `sync_delay_minutes`
   (default 10), then rotates spool → outbox and ships everything accumulated.
Rotation is an atomic rename; outbox batches are deleted only after a successful
ship, so offline/failed flushes retry on the next `log` from any skill.

## Consequences
- Zero standing processes; ship latency ≤ delay while active, next-log after idle.
- Events logged just before a long silence wait in the spool (never lost).
- Lockfile staleness (mtime > 3× delay) guards against dead flushers.
