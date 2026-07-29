# Spike results — 2026-07-30

All spikes ran against real repos under `muthuishere` with the standard `gh` auth.

## Spike 1 — Contents API create + append (ADR 0003) ✅
Against `muthuishere/agent-skill-log-data`,
path `events/2026/07/30/spike-writer.ndjson`:
1. `PUT` with base64 body (no sha) → created, commit `15f0a96`.
2. `GET` → sha + content; decoded, appended a second NDJSON line, `PUT` with sha →
   commit `f638e37`.
3. Readback shows both lines intact, newline-terminated.
Conclusion: gh-only shipping works exactly as designed; sha round-trip is the only
state needed. Race handling = re-GET on 409 and retry.

## Spike 2 — repository_dispatch chain (ADR 0008) ✅
1. Seeded `.github/workflows/spike-dispatch.yml` (on `repository_dispatch`
   types `[summaries-updated]`) via the Contents API — workflows CAN be created
   this way with the standard `gh` OAuth token (workflow scope present).
2. `POST /dispatches` with `client_payload.from=spike`.
3. Run appeared and completed `success` in ~16s (run 30482954376).
Conclusion: event-driven UI refresh (log-repo Action → dispatch → UI repo build)
is viable with zero schedulers.

## Spike 3 — cross-compile + detached spawn (ADR 0004) ✅ (from prototype, 2026-07-29)
`go build` clean for darwin/arm64, linux, windows with build-tagged
`SysProcAttr` (Setsid on unix; DETACHED_PROCESS|CREATE_NEW_PROCESS_GROUP on
windows). `go vet` clean.

## Residue
- `deemwar-products/logrepo` (renamed `agent-skill-log`) and
  `deemwar-products/logrepo-data` are orphaned early prototypes — delete via web UI.
- Spike files in `agent-skill-log-data` (`events/2026/07/30/spike-writer.ndjson`,
  `spike-dispatch.yml`) are cleaned up by the real seeding in the implementation.
