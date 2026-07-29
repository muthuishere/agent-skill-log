# ADR 0001 — Use a GitHub repo as the analytics store

**Status:** accepted · 2026-07-30

## Context
We need usage analytics for agent skills (who uses which skill, which tool, how often)
without operating servers or paying a vendor. Volume is agent-scale (thousands of
events/day), not pageview-scale.

## Decision
Events are stored as NDJSON files in a dedicated GitHub "log repo"
(e.g. `deemwar-products/logrepo-data`). Git supplies durability, history, audit,
access control, and free hosting. This follows the proven "git scraping" pattern
(Simon Willison) and GitHub Flat Data.

## Consequences
- Free, permanent, auditable; DuckDB/jq can query raw NDJSON at any time.
- Not real-time and not for high-volume web analytics (documented limit).
- Access control = GitHub repo access (see ADR 0007).
