package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// cmdFlush ships spool+outbox for one target. Modes: --now (immediate),
// --wait (sleep the debounce delay first), --maybe (only if flusher absent —
// used by analytics_log.py). Lock per target; batches deleted only on success.
func cmdFlush(args []string) {
	if readConsent() == "denied" {
		return
	}
	var configFlag string
	mode := "--now"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config":
			i++
			configFlag = arg(args, i)
		case "--now", "--wait", "--maybe":
			mode = args[i]
		}
	}
	t := resolveTarget(configFlag)
	if t.Key == "unconfigured" {
		softFail("no log_repo/endpoint configured; nothing to flush")
		return
	}
	os.MkdirAll(t.spoolDir(), 0o755)

	if mode == "--maybe" {
		nudgeFlusher(t, configFlag)
		return
	}
	lf, err := os.OpenFile(t.lockPath(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return // another flusher owns this target
	}
	fmt.Fprintf(lf, "%d\n", os.Getpid())
	lf.Close()
	defer os.Remove(t.lockPath())

	if mode == "--wait" {
		time.Sleep(time.Duration(t.Cfg.SyncDelayMinutes) * time.Minute)
	}
	if err := ship(t); err != nil {
		recordError(t, err)
		fmt.Fprintln(os.Stderr, "logrepo: flush failed (will retry on next log):", err)
		os.Exit(1)
	}
	recordError(t, nil)
	fmt.Println("flushed:", t.Key)
}

func ship(t Target) error {
	os.MkdirAll(t.outboxDir(), 0o755)
	if _, err := os.Stat(t.spoolPath()); err == nil {
		batch := filepath.Join(t.outboxDir(), fmt.Sprintf("batch-%d.ndjson", time.Now().UnixNano()))
		if err := os.Rename(t.spoolPath(), batch); err != nil {
			return err
		}
	}
	entries, err := os.ReadDir(t.outboxDir())
	if err != nil || len(entries) == 0 {
		return nil
	}
	var lines []string
	var batchFiles []string
	for _, e := range entries {
		p := filepath.Join(t.outboxDir(), e.Name())
		batchFiles = append(batchFiles, p)
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			if strings.TrimSpace(l) != "" {
				lines = append(lines, l)
			}
		}
	}
	if len(lines) > 0 {
		var serr error
		switch t.Cfg.Transport {
		case "http":
			serr = shipHTTP(t, lines)
		default:
			serr = shipGitHub(t, lines)
		}
		if serr != nil {
			return serr
		}
	}
	for _, p := range batchFiles {
		os.Remove(p)
	}
	return nil
}

func recordError(t Target, err error) {
	p := filepath.Join(t.spoolDir(), "last-error")
	if err == nil {
		os.Remove(p)
		return
	}
	os.WriteFile(p, []byte(time.Now().UTC().Format(time.RFC3339)+" "+err.Error()+"\n"), 0o644)
}
