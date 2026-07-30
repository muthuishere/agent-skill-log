---
title: Operations & troubleshooting
description: "Nothing shipping, stale summaries, stale dashboard — and the health checks that matter."
---

Start here: `logrepo status`. It prints consent, your configured stack, and per
target the spool count, outbox count, flusher state and last error.

## Nothing appears in the data repo

Work down this list — the first mismatch is almost always the cause.

1. **Still inside the debounce window.** Events ship `sync_delay_minutes`
   (default 10) after a burst begins. Force it: `logrepo flush --now`.
2. **Consent not granted.** `logrepo consent show` → grant if it says denied or
   not asked. Remember non-interactive runs never auto-grant.
3. **`LOGREPO_DISABLE=1`** is set in that shell.
4. **No access to the log repo.** `gh api repos/<owner>/<data-repo>` must
   succeed with push rights. Ask the builder for a collaborator invite.
5. **A stale flusher lock.** If `status` shows a flusher "waiting" far longer
   than the delay, remove `~/.config/logrepo/spools/<target>/flusher.lock` and
   flush again. Locks older than 3× the delay are cleaned up automatically.
6. **Read the recorded error.** `cat ~/.config/logrepo/spools/<target>/last-error`.

Events are never lost while any of this is broken — they accumulate in the spool
and outbox, and ship on the next successful flush.

## Summaries are stale

Summaries are built by the `aggregate` Action in the data repo, not by clients.

```bash
gh run list -R <owner>/<data-repo> --workflow=aggregate.yml --limit 5
gh workflow run aggregate.yml -R <owner>/<data-repo>     # rebuild by hand
```

The Action downloads the released Linux binary and runs `logrepo aggregate
--repo .`, then commits `summary/` with `[skip ci]` so it can't loop.

## Dashboard is stale

The data repo pings the UI repo with a `repository_dispatch` after aggregating;
the UI repo then republishes Pages.

```bash
gh run list -R <owner>/<ui-repo> --limit 5
gh workflow run publish.yml -R <owner>/<ui-repo>        # republish by hand
```

Common causes: the `LOGREPO_TOKEN` secret is missing on either repo (re-run
`logrepo init`, which sets it), Pages isn't enabled (free plan needs a public
repo), or `logui.config.json` points at the wrong `log_repo`. Pages responses are
CDN-cached for a few minutes — append `?t=$(date +%s)` when checking with curl.

## Known operational facts

- Changing a repo's visibility briefly locks it; API writes return
  `403 Repository has been locked`. Wait a few seconds and retry.
- The `go.mod` module path must match the repo path, or `go run <repo>@main`
  fails with "module declares its path as…". The aggregate Action avoids this
  entirely by using the release binary.
- Private repos on the free plan cannot serve Pages; use `--public-ui` (public
  dashboard, aggregates only) or `logrepo ui` locally.
- A shard file is only ever written by one machine+user, so pushes from many
  people never conflict. A 409 on the Contents API means *your own* two
  processes raced; the client re-reads the sha and retries up to four times.

## Health checks worth scripting

```bash
logrepo status                                     # local pipeline
gh run list -R <owner>/<data-repo>  --limit 1      # aggregation healthy?
gh run list -R <owner>/<ui-repo>    --limit 1      # publish healthy?
curl -s "https://<owner>.github.io/<ui-repo>/summary/meta.json?t=$(date +%s)"
```

`meta.json`'s `generated` timestamp is the freshest end-to-end signal: if it's
recent, the whole chain (spool → gh → aggregate → dispatch → Pages) is working.
