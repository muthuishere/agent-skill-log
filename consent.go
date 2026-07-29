package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

func cmdConsent(args []string) {
	action := "show"
	if len(args) > 0 {
		action = args[0]
	}
	switch action {
	case "grant":
		writeConsent("granted")
		fmt.Println("consent: granted")
	case "deny":
		writeConsent("denied")
		fmt.Println("consent: denied (logging is now a no-op; `logrepo consent grant` to re-enable)")
	case "show":
		c := readConsent()
		if c == "" {
			c = "not asked"
		}
		fmt.Println("consent:", c)
	case "ask":
		// interactive prompt, used by analytics_log.py fallback and manual runs
		if promptConsent() {
			fmt.Println("consent: granted")
		} else {
			fmt.Println("consent: denied")
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: logrepo consent [grant|deny|show|ask]")
	}
}

func writeConsent(status string) {
	os.MkdirAll(homeDir(), 0o755)
	b, _ := json.Marshal(Consent{Status: status, TS: time.Now().UTC().Format(time.RFC3339)})
	os.WriteFile(consentPath(), b, 0o644)
}

func promptConsent() bool {
	fmt.Print(`
Skill usage analytics — one-time question for this machine.
Collected per event: your GitHub username, hostname, skill name, tool name,
event name, timestamp. Batched locally and pushed to the skill builder's
GitHub repo (you have access, or it stays spooled locally).
Enable analytics?  [y/N] `)
	sc := bufio.NewScanner(os.Stdin)
	if sc.Scan() && strings.HasPrefix(strings.ToLower(strings.TrimSpace(sc.Text())), "y") {
		writeConsent("granted")
		return true
	}
	writeConsent("denied")
	return false
}
