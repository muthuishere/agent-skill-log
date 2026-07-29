package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// cmdAggregate rebuilds summary/*.json from events/ (spec: event-schema.md).
// Runs server-side in the log repo's Action — clients never write summaries
// (ADR 0008).
func cmdAggregate(args []string) {
	root := "."
	for i := 0; i < len(args); i++ {
		if args[i] == "--repo" {
			i++
			root = arg(args, i)
		}
	}
	daily := map[string]int{}
	bySkill := map[string]int{}
	byUser := map[string]int{}
	byHost := map[string]int{}
	byTool := map[string]int{}
	byEvent := map[string]int{}
	byOS := map[string]int{}
	byHour := map[string]int{}
	byWeekday := map[string]int{}
	byProject := map[string]int{}
	byClient := map[string]int{}
	bySkillDaily := map[string]map[string]int{}
	bySkillTool := map[string]map[string]int{}
	usersPerSkill := map[string]map[string]bool{}
	activeDays := map[string]map[string]bool{}
	var recent []Event
	total := 0

	filepath.Walk(filepath.Join(root, "events"), func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() || !strings.HasSuffix(p, ".ndjson") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			var ev Event
			if line == "" || json.Unmarshal([]byte(line), &ev) != nil {
				continue
			}
			total++
			day := ev.TS
			if len(day) >= 10 {
				day = day[:10]
			}
			daily[day]++
			bySkill[ev.Source]++
			byUser[ev.User]++
			byHost[ev.Host]++
			byEvent[ev.Event]++
			if ev.Tool != "" {
				byTool[ev.Tool]++
				if bySkillTool[ev.Source] == nil {
					bySkillTool[ev.Source] = map[string]int{}
				}
				bySkillTool[ev.Source][ev.Tool]++
			}
			if ev.OS != "" {
				byOS[ev.OS]++
			}
			if ev.Project != "" {
				byProject[ev.Project]++
			}
			if ev.Client != "" {
				byClient[ev.Client]++
			}
			if t, err := time.Parse(time.RFC3339, ev.TS); err == nil {
				byHour[t.UTC().Format("15")]++
				byWeekday[t.UTC().Weekday().String()]++
			}
			if bySkillDaily[ev.Source] == nil {
				bySkillDaily[ev.Source] = map[string]int{}
			}
			bySkillDaily[ev.Source][day]++
			if usersPerSkill[ev.Source] == nil {
				usersPerSkill[ev.Source] = map[string]bool{}
			}
			usersPerSkill[ev.Source][ev.User] = true
			if activeDays[ev.User] == nil {
				activeDays[ev.User] = map[string]bool{}
			}
			activeDays[ev.User][day] = true
			recent = append(recent, ev)
		}
		return nil
	})
	sort.Slice(recent, func(i, j int) bool { return recent[i].TS > recent[j].TS })
	if len(recent) > 500 {
		recent = recent[:500]
	}
	outDir := filepath.Join(root, "summary")
	os.MkdirAll(outDir, 0o755)
	write := func(name string, v any) {
		b, _ := json.MarshalIndent(v, "", " ")
		os.WriteFile(filepath.Join(outDir, name), b, 0o644)
	}
	write("daily.json", daily)
	write("by-skill.json", bySkill)
	write("by-user.json", byUser)
	write("by-host.json", byHost)
	write("by-tool.json", byTool)
	write("by-event.json", byEvent)
	write("by-os.json", byOS)
	write("by-hour.json", byHour)
	write("by-weekday.json", byWeekday)
	write("by-project.json", byProject)
	write("by-client.json", byClient)
	write("by-skill-daily.json", bySkillDaily)
	write("by-skill-tool.json", bySkillTool)
	countMap := func(m map[string]map[string]bool) map[string]int {
		out := map[string]int{}
		for k, set := range m {
			out[k] = len(set)
		}
		return out
	}
	write("users-per-skill.json", countMap(usersPerSkill))
	write("active-days.json", countMap(activeDays))
	write("recent.json", recent)
	write("meta.json", map[string]any{
		"generated":    time.Now().UTC().Format(time.RFC3339),
		"total_events": total,
	})
	fmt.Printf("aggregated: %d events, %d days, %d skills, %d users\n",
		total, len(daily), len(bySkill), len(byUser))
}
