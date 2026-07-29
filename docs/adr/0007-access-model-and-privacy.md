# ADR 0007 — Access model: GitHub grants; privacy rules for the UI

**Status:** accepted · 2026-07-30

## Context
Current audience is trusted users the owner explicitly grants access to ("any user
I provide access can build for the company"). Events carry usernames and hostnames.

## Decision
- Write access to a builder's log repo = GitHub collaborator/team grant. No custom
  auth. A consumer without access (or without `gh`) spools locally and `status`
  explains why nothing ships; the skill itself never fails.
- Public dashboards may show only aggregates (counts by skill/tool/date); per-user
  and per-host breakdowns appear only on private Pages or the local `logrepo ui`.
- Future anonymous/public consumers are served by the `http` transport (ADR 0009)
  behind an ingest endpoint — no client redesign.

## Consequences
- Zero infra; auditability via git history; revocation = removing repo access.
