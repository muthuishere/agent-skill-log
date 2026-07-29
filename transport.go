package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// shipGitHub appends lines to today's per-writer shard via the Contents API
// (ADR 0003/0006): GET sha → append → PUT, retrying sha races.
func shipGitHub(t Target, lines []string) error {
	if t.Cfg.LogRepo == "" {
		return fmt.Errorf("log_repo not configured")
	}
	host, _ := os.Hostname()
	path := fmt.Sprintf("events/%s/%s.ndjson",
		time.Now().UTC().Format("2006/01/02"), sanitize(ghLogin()+"-"+host))
	api := fmt.Sprintf("repos/%s/contents/%s", t.Cfg.LogRepo, path)
	payload := strings.Join(lines, "\n") + "\n"

	for attempt := 1; ; attempt++ {
		var sha, existing string
		out, err := exec.Command("gh", "api", api).Output()
		if err == nil {
			var resp struct {
				SHA     string `json:"sha"`
				Content string `json:"content"`
			}
			if json.Unmarshal(out, &resp) == nil {
				sha = resp.SHA
				if dec, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(resp.Content, "\n", "")); err == nil {
					existing = string(dec)
				}
			}
		}
		content := base64.StdEncoding.EncodeToString([]byte(existing + payload))
		args := []string{"api", "-X", "PUT", api,
			"-f", fmt.Sprintf("message=sync: %d events", len(lines)),
			"-f", "content=" + content}
		if sha != "" {
			args = append(args, "-f", "sha="+sha)
		}
		put := exec.Command("gh", args...)
		putOut, err := put.CombinedOutput()
		if err == nil {
			return nil
		}
		msg := string(putOut)
		conflict := strings.Contains(msg, "409") || strings.Contains(msg, "does not match") ||
			strings.Contains(msg, "422")
		if attempt >= 4 || !conflict {
			return fmt.Errorf("gh put (attempt %d): %v: %s", attempt, err, truncate(msg, 300))
		}
		time.Sleep(time.Duration(attempt) * 2 * time.Second)
	}
}

// shipHTTP posts the gzipped NDJSON batch (ADR 0009). The token VALUE is read
// from the env var named by token_env at send time and is never logged.
func shipHTTP(t Target, lines []string) error {
	if t.Cfg.Endpoint == "" {
		return fmt.Errorf("endpoint not configured")
	}
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write([]byte(strings.Join(lines, "\n") + "\n"))
	zw.Close()

	req, err := http.NewRequest("POST", t.Cfg.Endpoint, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-ndjson")
	req.Header.Set("Content-Encoding", "gzip")
	if t.Cfg.TokenEnv != "" {
		if tok := os.Getenv(t.Cfg.TokenEnv); tok != "" {
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("endpoint returned %s", resp.Status)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
