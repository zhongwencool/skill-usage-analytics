package report

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

type Row struct {
	Key   string `json:"key"`
	Count int    `json:"count"`
}

func TopSkills(events []model.Event) []Row {
	counts := map[string]int{}
	for _, event := range events {
		counts[event.SkillName]++
	}
	return sortedRows(counts)
}

func Trend(events []model.Event, by string) []Row {
	counts := map[string]int{}
	for _, event := range events {
		key := event.Timestamp.Format("2006-01-02")
		if by == "week" {
			year, week := event.Timestamp.ISOWeek()
			key = fmt.Sprintf("%04d-W%02d", year, week)
		}
		counts[key]++
	}
	return sortedRows(counts)
}

func SessionUsage(events []model.Event) []Row {
	counts := map[string]int{}
	for _, event := range events {
		key := event.SessionID
		if strings.TrimSpace(key) == "" {
			key = "unknown-session"
		}
		counts[key]++
	}
	return sortedRows(counts)
}

func Projects(events []model.Event) []Row {
	counts := map[string]int{}
	for _, event := range events {
		key := strings.TrimSpace(event.ProjectPath)
		if key == "" {
			key = "unknown-project"
		}
		counts[key]++
	}
	return sortedRows(counts)
}

func Quality(events []model.Event) []Row {
	counts := map[string]int{}
	for _, event := range events {
		counts["detection:"+event.DetectionMethod]++
		counts["confidence:"+event.ConfidenceBand()]++
	}
	return sortedRows(counts)
}

func sortedRows(counts map[string]int) []Row {
	rows := make([]Row, 0, len(counts))
	for key, count := range counts {
		rows = append(rows, Row{Key: key, Count: count})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Count == rows[j].Count {
			return rows[i].Key < rows[j].Key
		}
		return rows[i].Count > rows[j].Count
	})
	return rows
}

func RenderTable(title string, rows []Row) string {
	var b strings.Builder
	b.WriteString(title)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("=", len(title)))
	b.WriteString("\n")
	for _, row := range rows {
		b.WriteString(fmt.Sprintf("%-24s %d\n", row.Key, row.Count))
	}
	return b.String()
}

func MarshalMarkdown(title string, rows []Row, generatedAt time.Time) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString("Generated: ")
	b.WriteString(generatedAt.UTC().Format(time.RFC3339))
	b.WriteString("\n\n")
	b.WriteString("| Key | Count |\n")
	b.WriteString("| --- | ---: |\n")
	for _, row := range rows {
		b.WriteString(fmt.Sprintf("| %s | %d |\n", row.Key, row.Count))
	}
	return b.String()
}
