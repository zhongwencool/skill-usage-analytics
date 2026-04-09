package report

import (
	"testing"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

func TestTrendByWeek(t *testing.T) {
	events := []model.Event{
		{SkillName: "code-review", Timestamp: time.Date(2026, 4, 9, 0, 0, 0, 0, time.UTC)},
		{SkillName: "web-access", Timestamp: time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)},
		{SkillName: "skill-creator", Timestamp: time.Date(2026, 4, 17, 0, 0, 0, 0, time.UTC)},
	}

	rows := Trend(events, "week")
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0].Count != 2 {
		t.Fatalf("expected top week count 2, got %d", rows[0].Count)
	}
}

func TestQualityIncludesDetectionAndConfidenceBands(t *testing.T) {
	events := []model.Event{
		{DetectionMethod: "explicit", Confidence: 1},
		{DetectionMethod: "derived", Confidence: 0.72},
		{DetectionMethod: "heuristic", Confidence: 0.41},
	}

	rows := Quality(events)
	keys := map[string]bool{}
	for _, row := range rows {
		keys[row.Key] = true
	}

	for _, key := range []string{
		"detection:explicit",
		"detection:derived",
		"detection:heuristic",
		"confidence:high",
		"confidence:medium",
		"confidence:low",
	} {
		if !keys[key] {
			t.Fatalf("missing quality row %s", key)
		}
	}
}

func TestProjectsAggregatesByProjectPath(t *testing.T) {
	events := []model.Event{
		{ProjectPath: "/repo/a"},
		{ProjectPath: "/repo/a"},
		{ProjectPath: "/repo/b"},
		{ProjectPath: ""},
	}

	rows := Projects(events)
	if len(rows) != 3 {
		t.Fatalf("expected 3 rows, got %d", len(rows))
	}
	if rows[0].Key != "/repo/a" || rows[0].Count != 2 {
		t.Fatalf("unexpected top project row: %+v", rows[0])
	}
}
