package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

func TestRunImportAndExportCSV(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "events.jsonl")
	dbPath := filepath.Join(dir, "db", "skill-usage.db")
	exportPath := filepath.Join(dir, "reports", "top.csv")
	content := "" +
		`{"event_id":"evt-1","timestamp":"2026-04-09T08:00:00Z","event_type":"skill.invoked","skill_name":"code-review","status":"success","source":"codex_log","session_id":"sess-1","actor":"assistant","project_path":"/workspace/app","duration_ms":1200,"detection_method":"explicit","confidence":1.0,"raw_excerpt":"$code-review review this PR","metadata":{}}` + "\n" +
		`{"event_id":"evt-2","timestamp":"2026-04-09T09:00:00Z","event_type":"skill.invoked","skill_name":"web-access","status":"success","source":"codex_log","session_id":"sess-2","actor":"assistant","project_path":"/workspace/app","duration_ms":1200,"detection_method":"explicit","confidence":1.0,"raw_excerpt":"$web-access latest docs","metadata":{}}` + "\n"
	if err := os.WriteFile(input, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Run([]string{"import", "--input", input, "--format", "jsonl", "--db", dbPath, "--output", filepath.Join(dir, "events", "normalized.jsonl")}); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"export", "--db", dbPath, "--view", "top", "--format", "csv", "--output", exportPath}); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "code-review") || !strings.Contains(text, "web-access") {
		t.Fatalf("unexpected export output: %s", text)
	}
}

func TestFilterEventsDropsHeuristicAndLowConfidence(t *testing.T) {
	events := []model.Event{
		{SkillName: "code-review", DetectionMethod: "explicit", Confidence: 1},
		{SkillName: "web-access", DetectionMethod: "heuristic", Confidence: 0.4},
		{SkillName: "skill-creator", DetectionMethod: "derived", Confidence: 0.7},
	}

	filtered := filterEvents(events, 0.6, false)
	if len(filtered) != 2 {
		t.Fatalf("expected 2 events after filtering, got %d", len(filtered))
	}
	for _, event := range filtered {
		if event.DetectionMethod == "heuristic" {
			t.Fatalf("heuristic event should have been filtered: %+v", event)
		}
	}
}
