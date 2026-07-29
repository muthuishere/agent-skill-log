# ADR 0006 — Per-writer shard files and per-target spools

**Status:** accepted · 2026-07-30

## Context
Many users on many machines write to one log repo; one consumer machine may carry
skills from several builders (several target repos).

## Decision
- **Shard path:** `events/YYYY/MM/DD/<gh-login>-<hostname>.ndjson`. Each writer
  appends only to its own file, so concurrent writers can never conflict — the
  Contents API sha check only ever races a writer with itself (retry resolves it).
- **Spool layout:** `~/.config/logrepo/spools/<target-key>/` where target-key is
  the sanitized log repo (or http endpoint host). Each target gets its own spool,
  outbox, and flusher lock; skills sharing a builder share batches.

## Consequences
- Conflict-free at any fleet size; per-user attribution is structural (the filename).
- Aggregation must walk a deeper tree (cheap, done server-side per ADR 0008).
