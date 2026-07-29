package main

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
)

//go:embed templates/ui/index.html
var uiHTML []byte

// cmdUI serves the dashboard locally, reading summary/*.json straight from the
// log repo via `gh api` — private view, so private_detail is always on.
func cmdUI(args []string) {
	port := "21500"
	repo := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--port":
			i++
			port = arg(args, i)
		case "--repo":
			i++
			repo = arg(args, i)
		}
	}
	if repo == "" {
		repo = resolveTarget("").Cfg.LogRepo
	}
	if repo == "" {
		softFail("no log repo: pass --repo owner/name or run `logrepo init`")
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(uiHTML)
	})
	mux.HandleFunc("/logui.config.json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{
			"title": repo + " · local", "private_detail": true, "log_repo": repo,
		})
	})
	mux.HandleFunc("/summary/", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/summary/")
		if strings.Contains(name, "/") || !strings.HasSuffix(name, ".json") {
			http.Error(w, "bad path", 400)
			return
		}
		out, err := exec.Command("gh", "api",
			fmt.Sprintf("repos/%s/contents/summary/%s", repo, name), "--jq", ".content").Output()
		if err != nil {
			http.Error(w, "not found (has the aggregate Action run?)", 404)
			return
		}
		dec, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(strings.TrimSpace(string(out)), "\\n", ""))
		if err != nil {
			http.Error(w, "decode error", 500)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(dec)
	})
	fmt.Printf("logrepo ui for %s → http://127.0.0.1:%s\n", repo, port)
	http.ListenAndServe("127.0.0.1:"+port, mux)
}
