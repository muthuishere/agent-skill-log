# Spec — `agent-skill-log-ui-template` (public template repo) + workflows

## UI repo contents (instantiated per builder)
```
index.html          # dashboard (same file the CLI embeds for `logrepo ui`)
logui.config.json   # {"log_repo":"owner/data-repo","title":"...","private_detail":false}
summary/            # copied from the log repo by the sync workflow
.github/workflows/publish.yml
```

## Dashboard (index.html)
Static, no external hosts (works on Pages and via `logrepo ui`). Panels:
total events, daily bars (30d), by-skill, by-user*, by-host*, by-tool, recent
table* with filters (skill / user / date range). Panels marked * render only when
`private_detail` is true (private Pages or local UI) — public dashboards show
aggregates only (ADR 0007). Light/dark via `prefers-color-scheme` +
`data-theme` override. Data loaded from `./summary/*.json`.

## publish.yml (UI repo)
- on: `repository_dispatch` types `[summaries-updated]` + `workflow_dispatch`.
- Steps: checkout → fetch `summary/*.json` from the log repo via
  `gh api` (`GH_TOKEN` = repo-scoped PAT secret `LOGREPO_READ_TOKEN` set by init;
  same-owner private data repo) → commit if changed → deploy Pages
  (actions/deploy-pages).

## aggregate.yml (log repo, seeded by init)
- on: push paths `events/**` + `workflow_dispatch`; concurrency group `aggregate`.
- Steps: checkout → download `logrepo` release binary → `logrepo aggregate
  --repo .` → commit `summary/` with `[skip ci]` guard → `POST /dispatches`
  (`summaries-updated`) at the UI repo if configured.

## release.yml (this repo)
- on tag `v*`: go build matrix darwin/linux/windows × amd64/arm64, upload
  release assets `logrepo_<os>_<arch>[.exe]` + `install.sh` + checksums.
