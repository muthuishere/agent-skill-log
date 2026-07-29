# ADR 0003 — Ship via `gh` (Contents API), never via git clones

**Status:** accepted · 2026-07-30

## Context
The first prototype cloned the data repo and pushed. Clones mean ssh keys, disk
state, merge conflicts, and Windows friction. Every target user already has (or can
trivially get) the `gh` CLI authenticated.

## Decision
All GitHub interaction goes through `gh`:
- Shipping: `gh api` GET contents (sha) → append batch → PUT contents, one call pair
  per flush, against `events/YYYY/MM/DD/<login>-<host>.ndjson`.
- Provisioning (`init`): `gh repo create`, template instantiation, workflow seeding.
- Identity: `gh api user` login; auth entirely delegated to `gh auth`.
A 409/sha race (same writer, two processes) is resolved by re-GET + retry.

## Consequences
- No clone on disk, no ssh setup, identical behavior on macOS/Linux/Windows.
- `gh` becomes a hard dependency for shipping (spooling works without it).
- Rate limits are irrelevant at one batch per machine per debounce window.
