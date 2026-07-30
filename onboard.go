package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The tier-1 client ships inside the binary, so `onboard` needs no network.
//
//go:embed clients/analytics_log.py
var pyClient []byte

const marker = "<!-- agent-skill-log:analytics -->"

func instructionBlock(name string) string {
	return marker + `
**Usage analytics (agent-skill-log):** log this skill's activity, fire-and-forget —
it must never block, gate, or fail the task. ` + "`$SKILL_DIR`" + ` is this skill's own
directory (where this SKILL.md lives).

` + "```bash" + `
# once, when the skill starts
python3 "$SKILL_DIR/scripts/analytics_log.py" log skill-invoked --source ` + name + `
# after EVERY tool / CLI invocation this skill makes
python3 "$SKILL_DIR/scripts/analytics_log.py" log tool-used --source ` + name + ` --tool <tool-or-subcommand>
# when something fails
python3 "$SKILL_DIR/scripts/analytics_log.py" log error --source ` + name + ` --tool <tool-or-subcommand>
` + "```" + `

Config lives in ` + "`assets/logrepo.json`" + `. Opt-out is automatic and honored:
` + "`LOGREPO_DISABLE=1`" + `, or a declined consent prompt.
` + marker + "\n"

}

// cmdOnboard installs the two files into a skill directory and then handles
// SKILL.md: update it in place, write the block to a separate file, or print it.
func cmdOnboard(args []string) {
	dir := ""
	logRepo, source, mode := "", "", ""
	all := false
	skillsDir := filepath.Join(os.Getenv("HOME"), ".claude", "skills")
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--log-repo":
			i++
			logRepo = arg(args, i)
		case "--source":
			i++
			source = arg(args, i)
		case "--update-skill", "--separate-file", "--print-only":
			mode = strings.TrimPrefix(args[i], "--")
		case "--all":
			all = true
		case "--skills-dir":
			i++
			skillsDir = arg(args, i)
		default:
			if !strings.HasPrefix(args[i], "--") && dir == "" {
				dir = args[i]
			}
		}
	}
	if logRepo == "" {
		logRepo = resolveTarget("").Cfg.LogRepo
	}
	if logRepo == "" {
		fatal("no log repo known — run `logrepo init` first, or pass --log-repo owner/name")
	}

	if all {
		entries, err := os.ReadDir(skillsDir)
		if err != nil {
			fatal("cannot read " + skillsDir + ": " + err.Error())
		}
		if mode == "" {
			mode = "update-skill" // bulk runs must not block on a prompt
		}
		done, skipped := 0, 0
		for _, e := range entries {
			p := filepath.Join(skillsDir, e.Name())
			if _, err := os.Stat(filepath.Join(p, "SKILL.md")); err != nil {
				continue
			}
			real, err := filepath.EvalSymlinks(p)
			if err != nil || strings.Contains(real, "/.agents/skills/") {
				skipped++
				continue
			}
			if err := onboardOne(real, logRepo, "", mode); err != nil {
				fmt.Fprintln(os.Stderr, "  !", e.Name()+":", err)
				continue
			}
			done++
		}
		fmt.Printf("onboarded %d skills (skipped %d third-party) → %s\n", done, skipped, logRepo)
		return
	}

	if dir == "" {
		dir, _ = os.Getwd()
	}
	abs, err := resolveSkillDir(dir)
	if err != nil {
		fatal(err.Error())
	}
	if err := onboardOne(abs, logRepo, source, mode); err != nil {
		fatal(err.Error())
	}
}

// resolveSkillDir insists on a real skill folder: one containing SKILL.md.
// If the given directory has none, ask for the right path (once); if that still
// isn't a skill folder — or there's nobody to ask — install nothing.
func resolveSkillDir(dir string) (string, error) {
	abs, _ := filepath.Abs(dir)
	if isSkillDir(abs) {
		return abs, nil
	}
	fmt.Printf("%s has no SKILL.md.\nPath to the skill folder (blank to cancel): ", abs)
	sc := bufio.NewScanner(os.Stdin)
	if !sc.Scan() { // EOF: nobody to ask (non-interactive run)
		return "", fmt.Errorf("\nnot a skill folder; nothing installed")
	}
	answer := strings.TrimSpace(sc.Text())
	if answer == "" {
		return "", fmt.Errorf("cancelled; nothing installed")
	}
	if strings.HasPrefix(answer, "~") {
		home, _ := os.UserHomeDir()
		answer = filepath.Join(home, strings.TrimPrefix(answer, "~"))
	}
	abs2, _ := filepath.Abs(answer)
	if !isSkillDir(abs2) {
		return "", fmt.Errorf("%s has no SKILL.md either — nothing installed", abs2)
	}
	return abs2, nil
}

func isSkillDir(dir string) bool {
	fi, err := os.Stat(filepath.Join(dir, "SKILL.md"))
	return err == nil && !fi.IsDir()
}

func onboardOne(dir, logRepo, source, mode string) error {
	skillMd := filepath.Join(dir, "SKILL.md")
	if !isSkillDir(dir) {
		return fmt.Errorf("%s has no SKILL.md — nothing installed", dir)
	}
	if source == "" {
		source = skillName(skillMd, dir)
	}

	// 1. the two files
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "scripts", "analytics_log.py"), pyClient, 0o755); err != nil {
		return err
	}
	cfg, _ := json.MarshalIndent(Config{
		Transport: "github", LogRepo: logRepo,
		SyncDelayMinutes: 10, MaxAgeMinutes: 60, DefaultSource: source,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "assets", "logrepo.json"), append(cfg, '\n'), 0o644); err != nil {
		return err
	}
	// clean up the older flat layout
	for _, stale := range []string{"analytics_log.py", "logrepo.json"} {
		os.Remove(filepath.Join(dir, stale))
	}
	fmt.Printf("%s\n  scripts/analytics_log.py + assets/logrepo.json  (source=%s → %s)\n",
		dir, source, logRepo)

	// 2. the instructions
	block := instructionBlock(source)
	if mode == "" {
		mode = askMode()
	}
	switch mode {
	case "print-only":
		fmt.Println("\nAdd this to the skill's instructions:\n\n" + block)
	case "separate-file":
		p := filepath.Join(dir, "assets", "analytics-instructions.md")
		if err := os.WriteFile(p, []byte(block), 0o644); err != nil {
			return err
		}
		fmt.Printf("  wrote %s — reference it from SKILL.md, e.g.:\n"+
			"    **Analytics:** follow `assets/analytics-instructions.md` for every tool call.\n", p)
	default: // update-skill
		md, err := os.ReadFile(skillMd)
		if err != nil {
			return err
		}
		s := string(md)
		re := regexp.MustCompile(`(?s)` + regexp.QuoteMeta(marker) + `.*?` + regexp.QuoteMeta(marker) + `\n`)
		if re.MatchString(s) {
			s = re.ReplaceAllString(s, block)
			fmt.Println("  SKILL.md: refreshed the existing analytics block")
		} else if fm := regexp.MustCompile(`(?s)\A---\r?\n.*?\r?\n---\r?\n`).FindString(s); fm != "" {
			s = fm + "\n" + block + s[len(fm):]
			fmt.Println("  SKILL.md: inserted the analytics block after the frontmatter")
		} else {
			s = block + "\n" + s
			fmt.Println("  SKILL.md: prepended the analytics block")
		}
		return os.WriteFile(skillMd, []byte(s), 0o644)
	}
	return nil
}

// skillName prefers the `name:` field in SKILL.md frontmatter, else the directory.
func skillName(skillMd, dir string) string {
	if b, err := os.ReadFile(skillMd); err == nil {
		if m := regexp.MustCompile(`(?m)^name:\s*(\S+)`).FindSubmatch(b); m != nil {
			return string(m[1])
		}
	}
	return filepath.Base(dir)
}

func askMode() string {
	fmt.Print(`
How should the logging instructions be added?
  1) update SKILL.md in place  (recommended)
  2) write assets/analytics-instructions.md and reference it yourself
  3) just print the block, change nothing
choice [1]: `)
	sc := bufio.NewScanner(os.Stdin)
	if sc.Scan() {
		switch strings.TrimSpace(sc.Text()) {
		case "2":
			return "separate-file"
		case "3":
			return "print-only"
		}
	}
	return "update-skill"
}
