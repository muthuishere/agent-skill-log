package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type Config struct {
	Transport        string `json:"transport"` // "github" | "http"
	LogRepo          string `json:"log_repo,omitempty"`
	UIRepo           string `json:"ui_repo,omitempty"`
	Endpoint         string `json:"endpoint,omitempty"`
	TokenEnv         string `json:"token_env,omitempty"`
	SyncDelayMinutes int    `json:"sync_delay_minutes"`
	MaxAgeMinutes    int    `json:"max_age_minutes"`
	DefaultSource    string `json:"default_source,omitempty"`
}

// Target = a resolved config plus the spool namespace derived from it.
type Target struct {
	Cfg Config
	Key string
}

func homeDir() string {
	if d := os.Getenv("LOGREPO_HOME"); d != "" {
		return d
	}
	if os.PathSeparator == '\\' {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "logrepo")
		}
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".config", "logrepo")
}

func userConfigPath() string { return filepath.Join(homeDir(), "config.json") }

func defaults() Config {
	return Config{Transport: "github", SyncDelayMinutes: 10, MaxAgeMinutes: 60, DefaultSource: "unknown"}
}

// resolveTarget: --config path / $LOGREPO_CONFIG → user config → defaults (ADR 0002).
func resolveTarget(configFlag string) Target {
	cfg := defaults()
	path := configFlag
	if path == "" {
		path = os.Getenv("LOGREPO_CONFIG")
	}
	if path == "" {
		path = userConfigPath()
	}
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &cfg)
	}
	if cfg.SyncDelayMinutes <= 0 {
		cfg.SyncDelayMinutes = 10
	}
	if cfg.MaxAgeMinutes <= 0 {
		cfg.MaxAgeMinutes = 60
	}
	id := cfg.LogRepo
	if cfg.Transport == "http" {
		id = cfg.Endpoint
	}
	if id == "" {
		id = "unconfigured"
	}
	return Target{Cfg: cfg, Key: sanitize(id)}
}

var unsafeChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func sanitize(s string) string {
	s = strings.TrimPrefix(strings.TrimPrefix(s, "https://"), "http://")
	return strings.Trim(unsafeChars.ReplaceAllString(s, "-"), "-")
}

func (t Target) spoolDir() string  { return filepath.Join(homeDir(), "spools", t.Key) }
func (t Target) spoolPath() string { return filepath.Join(t.spoolDir(), "spool.ndjson") }
func (t Target) outboxDir() string { return filepath.Join(t.spoolDir(), "outbox") }
func (t Target) lockPath() string  { return filepath.Join(t.spoolDir(), "flusher.lock") }

// ---- consent (ADR 0005) ----

type Consent struct {
	Status string `json:"status"` // granted | denied
	TS     string `json:"ts"`
}

func consentPath() string { return filepath.Join(homeDir(), "consent.json") }

func readConsent() string {
	var c Consent
	if b, err := os.ReadFile(consentPath()); err == nil && json.Unmarshal(b, &c) == nil {
		return c.Status
	}
	return ""
}

func disabled() bool { return os.Getenv("LOGREPO_DISABLE") == "1" }

// ---- identity ----

func ghLogin() string {
	p := filepath.Join(homeDir(), "identity.json")
	var id struct {
		Login string `json:"login"`
	}
	if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &id) == nil && id.Login != "" {
		return id.Login
	}
	out, err := exec.Command("gh", "api", "user", "--jq", ".login").Output()
	login := strings.TrimSpace(string(out))
	if err != nil || login == "" {
		if u := os.Getenv("USER"); u != "" {
			return u
		}
		return "anonymous"
	}
	id.Login = login
	os.MkdirAll(homeDir(), 0o755)
	b, _ := json.Marshal(id)
	os.WriteFile(p, b, 0o644)
	return login
}
