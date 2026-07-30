// logrepo — git-backed analytics for agent skills.
// Spool events locally, debounce-flush batches via gh (Contents API) or HTTP,
// aggregate server-side, view on a Pages dashboard or `logrepo ui`.
// Design: docs/adr/ · Specs: docs/specs/
package main

import (
	"fmt"
	"os"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}
	// global kill switch: recording/shipping commands become no-ops (ADR 0005)
	if disabled() {
		switch os.Args[1] {
		case "log", "flush":
			return
		}
	}
	switch os.Args[1] {
	case "log":
		cmdLog(os.Args[2:])
	case "flush":
		cmdFlush(os.Args[2:])
	case "status":
		cmdStatus()
	case "aggregate":
		cmdAggregate(os.Args[2:])
	case "ui":
		cmdUI(os.Args[2:])
	case "init":
		cmdInit(os.Args[2:])
	case "onboard":
		cmdOnboard(os.Args[2:])
	case "consent":
		cmdConsent(os.Args[2:])
	case "version", "--version":
		fmt.Println("logrepo", version)
	default:
		usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `logrepo — git-backed analytics for agent skills

builder:
  logrepo init [--data-repo o/r] [--ui-repo o/r] [--public-ui] [--no-ui-repo] [--delay m] [--yes]
  logrepo onboard [skill-dir]                   add analytics to a skill folder (needs SKILL.md;
                                                writes scripts/ + assets/, then asks about SKILL.md)
  logrepo onboard --all [--skills-dir DIR]      every skill in a skills directory
  logrepo ui [--port 21500] [--repo o/r]        local dashboard (reads via gh api)
  logrepo aggregate --repo <dir>                rebuild summary/*.json (used by Action)

logging (skills call these; also via clients/analytics_log.py):
  logrepo log <event> [--config p] [--source skill] [--tool t] [--props '{"k":1}']
  logrepo flush [--now|--wait|--maybe] [--config p]
  logrepo status
  logrepo consent [grant|deny|show]

config: ~/.config/logrepo/config.json · per-skill logrepo.json via --config/$LOGREPO_CONFIG
env:    LOGREPO_DISABLE=1 (no-op) · LOGREPO_HOME (config dir)`)
}
