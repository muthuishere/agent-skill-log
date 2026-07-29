# ADR 0002 — Two personas: skill builders and skill consumers

**Status:** accepted · 2026-07-30

## Context
The product measures how users use agent skills. The people involved split into:
**builders** (author skills, want the analytics) and **consumers** (install and use
skills; they generate events but should set up nothing).

## Decision
- Builders run `logrepo init` once: it provisions their log repo + UI repo and emits
  a distributable `logrepo.json` they bundle inside each skill.
- Consumers never run init. The skill's bundled config tells the client where to
  ship. Consumers only need the tiny Python logger the skill carries (ADR 0005).
- Config resolution order: `--config <path>` / `$LOGREPO_CONFIG` (skill-bundled) →
  `~/.config/logrepo/config.json` (user's own stack) → built-in defaults.

## Consequences
- One CLI serves both roles; a consumer can become a builder by running init.
- A consumer machine may target several builders' repos → per-target spools (ADR 0006).
