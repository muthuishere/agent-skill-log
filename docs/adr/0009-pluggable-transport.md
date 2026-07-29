# ADR 0009 — Pluggable transport: `github` (default) or `http`

**Status:** accepted · 2026-07-30

## Context
The owner may need to submit batches to an HTTP endpoint (Cloudflare Worker, hub,
third-party collector) as well as, or instead of, GitHub.

## Decision
`logrepo.json` carries `"transport": "github" | "http"`.
- `github`: ship via Contents API (ADR 0003) to `log_repo`.
- `http`: POST the gzipped NDJSON batch to `endpoint`
  (`Content-Type: application/x-ndjson`). Auth header token is named by
  `token_env`; the value is read from the environment at send time only and never
  logged, stored, or echoed.
Spool/debounce/outbox semantics are identical; a batch is deleted only on 2xx /
successful PUT. One transport per config in v1 (`sinks[]` fan-out reserved).

## Consequences
- Same client for company-internal git flow and any future public ingest endpoint.
