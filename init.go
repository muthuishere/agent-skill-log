package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const templateRepo = "muthuishere/agent-skill-log-ui-template"

// aggregate.yml seeded into the builder's log repo. %s = UI repo (may be empty).
const aggregateYML = `name: aggregate
on:
  push:
    paths: ['events/**']
  workflow_dispatch:
concurrency:
  group: aggregate
  cancel-in-progress: false
permissions:
  contents: write
jobs:
  aggregate:
    runs-on: ubuntu-latest
    if: "!contains(github.event.head_commit.message, '[skip ci]')"
    steps:
      - uses: actions/checkout@v4
      - name: fetch logrepo binary
        run: |
          curl -fsSL -o /usr/local/bin/logrepo \
            https://github.com/muthuishere/agent-skill-log/releases/latest/download/logrepo_linux_amd64
          chmod +x /usr/local/bin/logrepo
      - run: logrepo aggregate --repo .
      - run: |
          git config user.name logrepo-bot
          git config user.email logrepo@users.noreply.github.com
          git add summary
          git diff --cached --quiet || git commit -m "aggregate summaries [skip ci]"
          git push
      - name: notify UI repo
        env:
          UI_REPO: '%s'
          GH_TOKEN: ${{ secrets.LOGREPO_TOKEN }}
        run: |
          if [ -z "$UI_REPO" ] || [ -z "$GH_TOKEN" ]; then exit 0; fi
          gh api -X POST "repos/$UI_REPO/dispatches" -f event_type=summaries-updated \
            -F 'client_payload[from]='"$GITHUB_REPOSITORY" || true
`

func cmdInit(args []string) {
	login := ghLogin()
	dataRepo := login + "/skill-analytics-data"
	uiRepo := login + "/skill-analytics-ui"
	publicUI, noUI, yes := false, false, false
	delay := 10
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--data-repo":
			i++
			dataRepo = qualify(arg(args, i), login)
		case "--ui-repo":
			i++
			uiRepo = qualify(arg(args, i), login)
		case "--public-ui":
			publicUI = true
		case "--no-ui-repo":
			noUI = true
		case "--yes":
			yes = true
		case "--delay":
			i++
			fmt.Sscanf(arg(args, i), "%d", &delay)
		}
	}
	if err := exec.Command("gh", "auth", "status").Run(); err != nil {
		fatal("gh is not authenticated — run `gh auth login` first")
	}
	fmt.Printf("init: builder=%s data=%s ui=%s\n", login, dataRepo, ternary(noUI, "(skipped)", uiRepo))

	// 1. data repo
	if !repoExists(dataRepo) {
		must(run("gh", "repo", "create", dataRepo, "--private",
			"--description", "Skill analytics data (agent-skill-log)"))
		fmt.Println("created:", dataRepo)
	}
	seedFile(dataRepo, "README.md", "# Skill analytics data\n\nManaged by [agent-skill-log](https://github.com/muthuishere/agent-skill-log). Clients append `events/`; the aggregate Action owns `summary/`.\n")
	seedFile(dataRepo, "logrepo.json", `{"owner":"`+login+`","managed_by":"agent-skill-log"}`+"\n")
	uiForYML := ""
	if !noUI {
		uiForYML = uiRepo
	}
	seedFile(dataRepo, ".github/workflows/aggregate.yml", fmt.Sprintf(aggregateYML, uiForYML))

	// token secret for cross-repo dispatch + private summary reads; the value
	// flows gh→gh via stdin and is never printed or stored by us
	setTokenSecret(dataRepo)

	// 2. UI repo from template
	if !noUI {
		if !repoExists(uiRepo) {
			vis := "--private"
			if publicUI {
				vis = "--public"
			}
			must(run("gh", "repo", "create", uiRepo, vis, "--template", templateRepo,
				"--description", "Skill analytics dashboard (agent-skill-log)"))
			fmt.Println("created:", uiRepo, "from template")
		}
		conf, _ := json.MarshalIndent(map[string]any{
			"log_repo":       dataRepo,
			"title":          strings.Split(dataRepo, "/")[1],
			"private_detail": !publicUI,
		}, "", "  ")
		seedFile(uiRepo, "logui.config.json", string(conf)+"\n")
		setTokenSecret(uiRepo)
		// enable Pages (workflow build); 409 = already enabled
		if err := run("gh", "api", "-X", "POST", "repos/"+uiRepo+"/pages", "-f", "build_type=workflow"); err != nil &&
			!strings.Contains(err.Error(), "409") {
			fmt.Println("note: could not enable GitHub Pages — private repos need a paid plan.")
			fmt.Println("      Use --public-ui (dashboard then shows aggregates only) or view locally with `logrepo ui`.")
		}
	}

	// 3. user config
	cfg := defaults()
	cfg.LogRepo = dataRepo
	if !noUI {
		cfg.UIRepo = uiRepo
	}
	cfg.SyncDelayMinutes = delay
	if _, err := os.Stat(userConfigPath()); err != nil || yes {
		os.MkdirAll(homeDir(), 0o755)
		b, _ := json.MarshalIndent(cfg, "", "  ")
		os.WriteFile(userConfigPath(), b, 0o644)
		fmt.Println("wrote:", userConfigPath())
	} else {
		fmt.Println("kept existing:", userConfigPath(), "(use --yes to overwrite)")
	}
	writeConsent("granted") // running init is explicit builder intent

	// 4. distributable config for skills
	dist := Config{Transport: "github", LogRepo: dataRepo, SyncDelayMinutes: delay, MaxAgeMinutes: 60}
	db, _ := json.MarshalIndent(dist, "", "  ")
	os.MkdirAll("dist", 0o755)
	distPath := filepath.Join("dist", "logrepo.json")
	os.WriteFile(distPath, append(db, '\n'), 0o644)

	fmt.Printf(`
done. Per skill, use this layout:
  your-skill/scripts/analytics_log.py   (from github.com/muthuishere/agent-skill-log/clients/)
  your-skill/assets/logrepo.json        (copy of %s; set default_source)

Every skill at once:
  node clients/install-into-skills.mjs --log-repo %s

and add to each skill's instructions:
  python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source <skillname>
  python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source <skillname> --tool <toolname>

dashboard: https://%s.github.io/%s/  ·  local: logrepo ui
grant a consumer access:  gh api -X PUT repos/%s/collaborators/<username> -f permission=push
docs: https://muthuishere.github.io/agent-skill-log/onboard-a-skill/
`, distPath, dataRepo, strings.Split(uiRepo, "/")[0], strings.Split(uiRepo+"/", "/")[1], dataRepo)
}

func qualify(r, login string) string {
	if strings.Contains(r, "/") {
		return r
	}
	return login + "/" + r
}

func repoExists(r string) bool {
	return exec.Command("gh", "repo", "view", r, "--json", "name").Run() == nil
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s %s: %v: %s", name, strings.Join(args, " "), err, truncate(string(out), 300))
	}
	return nil
}

func must(err error) {
	if err != nil {
		fatal(err.Error())
	}
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "logrepo:", msg)
	os.Exit(1)
}

// seedFile creates/updates a file in a repo via the Contents API (idempotent).
func seedFile(repo, path, content string) {
	api := "repos/" + repo + "/contents/" + path
	sha := ""
	if out, err := exec.Command("gh", "api", api, "--jq", ".sha").Output(); err == nil {
		sha = strings.TrimSpace(string(out))
	}
	args := []string{"api", "-X", "PUT", api,
		"-f", "message=seed " + path,
		"-f", "content=" + base64.StdEncoding.EncodeToString([]byte(content))}
	if sha != "" {
		args = append(args, "-f", "sha="+sha)
	}
	if err := run("gh", args...); err != nil {
		fmt.Fprintln(os.Stderr, "logrepo: seed", path, "in", repo, "failed:", err)
	}
}

// setTokenSecret stores the current gh token as LOGREPO_TOKEN on the repo.
// The value moves gh→gh through an in-process pipe; it is never printed.
func setTokenSecret(repo string) {
	tok, err := exec.Command("gh", "auth", "token").Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "logrepo: could not read gh token for secret on", repo)
		return
	}
	cmd := exec.Command("gh", "secret", "set", "LOGREPO_TOKEN", "-R", repo)
	cmd.Stdin = strings.NewReader(strings.TrimSpace(string(tok)))
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, "logrepo: secret set failed on", repo+":", truncate(string(out), 200))
	}
}

func ternary(c bool, a, b string) string {
	if c {
		return a
	}
	return b
}
