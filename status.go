package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func cmdStatus() {
	fmt.Println("logrepo", version)
	fmt.Println("home:   ", homeDir())
	c := readConsent()
	if c == "" {
		c = "not asked"
	}
	fmt.Println("consent:", c)
	if disabled() {
		fmt.Println("DISABLED via LOGREPO_DISABLE=1")
	}
	if _, err := os.Stat(userConfigPath()); err == nil {
		t := resolveTarget("")
		fmt.Println("own stack:", t.Cfg.LogRepo, "(transport:", t.Cfg.Transport+")")
	} else {
		fmt.Println("own stack: none (run `logrepo init` to become a builder)")
	}
	spools := filepath.Join(homeDir(), "spools")
	entries, err := os.ReadDir(spools)
	if err != nil || len(entries) == 0 {
		fmt.Println("targets:  none")
		return
	}
	fmt.Println("targets:")
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(spools, e.Name())
		spool := countLines(filepath.Join(dir, "spool.ndjson"))
		outbox := 0
		if batches, err := os.ReadDir(filepath.Join(dir, "outbox")); err == nil {
			for _, b := range batches {
				outbox += countLines(filepath.Join(dir, "outbox", b.Name()))
			}
		}
		flusher := "idle"
		if fi, err := os.Stat(filepath.Join(dir, "flusher.lock")); err == nil {
			flusher = "waiting since " + fi.ModTime().Format(time.Kitchen)
		}
		line := fmt.Sprintf("  %-40s spool=%d outbox=%d flusher=%s", e.Name(), spool, outbox, flusher)
		if b, err := os.ReadFile(filepath.Join(dir, "last-error")); err == nil {
			line += "\n    last error: " + strings.TrimSpace(string(b))
		}
		fmt.Println(line)
	}
}

func countLines(p string) int {
	b, err := os.ReadFile(p)
	if err != nil || len(b) == 0 {
		return 0
	}
	return strings.Count(strings.TrimSuffix(string(b), "\n"), "\n") + 1
}
