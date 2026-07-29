package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type Event struct {
	TS      string          `json:"ts"`
	User    string          `json:"user"`
	Host    string          `json:"host"`
	Source  string          `json:"source"`
	Event   string          `json:"event"`
	Tool    string          `json:"tool,omitempty"`
	OS      string          `json:"os,omitempty"`
	Arch    string          `json:"arch,omitempty"`
	Project string          `json:"project,omitempty"` // basename of cwd at log time
	Client  string          `json:"client,omitempty"`  // e.g. go/0.2.0, py/0.2.0
	Props   json.RawMessage `json:"props,omitempty"`
}

// cmdLog appends locally and nudges the flusher. Every failure is soft: exit 0
// with a stderr note — analytics must never break a skill (spec: cli.md).
func cmdLog(args []string) {
	if readConsent() == "denied" {
		return
	}
	var configFlag string
	ev := Event{TS: time.Now().UTC().Format(time.RFC3339),
		OS: runtime.GOOS, Arch: runtime.GOARCH, Client: "go/" + version}
	ev.Host, _ = os.Hostname()
	if cwd, err := os.Getwd(); err == nil {
		ev.Project = filepath.Base(cwd)
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config":
			i++
			configFlag = arg(args, i)
		case "--source":
			i++
			ev.Source = arg(args, i)
		case "--tool":
			i++
			ev.Tool = arg(args, i)
		case "--props":
			i++
			p := arg(args, i)
			if !json.Valid([]byte(p)) {
				softFail("--props is not valid JSON; event dropped")
				return
			}
			ev.Props = json.RawMessage(p)
		default:
			if ev.Event == "" && !strings.HasPrefix(args[i], "--") {
				ev.Event = args[i]
			}
		}
	}
	if ev.Event == "" {
		softFail("event name required")
		return
	}
	t := resolveTarget(configFlag)
	if ev.Source == "" {
		ev.Source = t.Cfg.DefaultSource
	}
	ev.User = ghLogin()

	line, _ := json.Marshal(ev)
	if err := os.MkdirAll(t.spoolDir(), 0o755); err != nil {
		softFail(err.Error())
		return
	}
	f, err := os.OpenFile(t.spoolPath(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		softFail(err.Error())
		return
	}
	f.Write(append(line, '\n'))
	f.Close()

	nudgeFlusher(t, configFlag)
	fmt.Println("logged:", ev.Event, "→", t.Key)
}

func arg(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

func softFail(msg string) { fmt.Fprintln(os.Stderr, "logrepo:", msg) }

// nudgeFlusher: max-age breach → flush now; else ensure one debounced flusher
// per target (ADR 0004).
func nudgeFlusher(t Target, configFlag string) {
	cfgArgs := []string{}
	if configFlag != "" {
		cfgArgs = []string{"--config", configFlag}
	}
	if age := oldestUnshippedAge(t); age > time.Duration(t.Cfg.MaxAgeMinutes)*time.Minute {
		spawnDetached(append([]string{"flush", "--now"}, cfgArgs...)...)
		return
	}
	if fi, err := os.Stat(t.lockPath()); err == nil {
		stale := time.Duration(t.Cfg.SyncDelayMinutes*3+5) * time.Minute
		if time.Since(fi.ModTime()) < stale {
			return // a flusher is already waiting
		}
		os.Remove(t.lockPath())
	}
	spawnDetached(append([]string{"flush", "--wait"}, cfgArgs...)...)
}

func oldestUnshippedAge(t Target) time.Duration {
	oldest := time.Time{}
	consider := func(p string) {
		f, err := os.Open(p)
		if err != nil {
			return
		}
		defer f.Close()
		buf := make([]byte, 4096)
		n, _ := f.Read(buf)
		if i := strings.IndexByte(string(buf[:n]), '\n'); i > 0 {
			var e Event
			if json.Unmarshal(buf[:i], &e) == nil {
				if ts, err := time.Parse(time.RFC3339, e.TS); err == nil && (oldest.IsZero() || ts.Before(oldest)) {
					oldest = ts
				}
			}
		}
	}
	consider(t.spoolPath())
	if entries, err := os.ReadDir(t.outboxDir()); err == nil {
		for _, e := range entries {
			consider(t.outboxDir() + string(os.PathSeparator) + e.Name())
		}
	}
	if oldest.IsZero() {
		return 0
	}
	return time.Since(oldest)
}

func spawnDetached(args ...string) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = nil, nil, nil
	setDetached(cmd)
	if cmd.Start() == nil {
		cmd.Process.Release()
	}
}
