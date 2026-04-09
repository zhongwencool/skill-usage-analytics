package source

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

var (
	explicitSkillPattern = regexp.MustCompile(`\$([a-z0-9][a-z0-9-]*)`)
	derivedSkillPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\busing ([a-z0-9][a-z0-9-]*)\b`),
		regexp.MustCompile(`\buse ([a-z0-9][a-z0-9-]*)\b`),
		regexp.MustCompile(`\b([a-z0-9][a-z0-9-]*) skill\b`),
	}
	zshHistoryPattern = regexp.MustCompile(`^:\s*(\d+):\d+;(.*)$`)
)

func ReadTextLog(path string, sourceName string) ([]model.Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	fallback := info.ModTime().UTC()

	var events []model.Event
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		events = append(events, detectSkillEvents(line, fallback, sourceName, fmt.Sprintf("%s:%d", sourceName, lineNo))...)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func ReadShellHistory(path string, sourceName string) ([]model.Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	fallback := info.ModTime().UTC()

	var events []model.Event
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		ts := fallback
		payload := line
		if matches := zshHistoryPattern.FindStringSubmatch(line); len(matches) == 3 {
			if unixTS, err := parseUnix(matches[1]); err == nil {
				ts = unixTS
			}
			payload = matches[2]
		}

		for _, match := range explicitSkillPattern.FindAllStringSubmatch(payload, -1) {
			events = append(events, model.Event{
				EventID:         fmt.Sprintf("%s:%d:%s", sourceName, lineNo, match[1]),
				Timestamp:       ts,
				EventType:       "skill.invoked",
				SkillName:       match[1],
				Status:          "unknown",
				Source:          sourceName,
				DetectionMethod: "explicit",
				Confidence:      1,
				RawExcerpt:      payload,
				Metadata: map[string]interface{}{
					"parser": "shell-history",
				},
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func detectSkillEvents(line string, fallback time.Time, sourceName string, prefix string) []model.Event {
	timestamp, payload := extractTimestamp(line, fallback)
	var events []model.Event

	for _, match := range explicitSkillPattern.FindAllStringSubmatch(payload, -1) {
		events = append(events, model.Event{
			EventID:         fmt.Sprintf("%s:%s:%s:explicit", prefix, timestamp.Format(time.RFC3339), match[1]),
			Timestamp:       timestamp,
			EventType:       "skill.invoked",
			SkillName:       match[1],
			Status:          "unknown",
			Source:          sourceName,
			DetectionMethod: "explicit",
			Confidence:      1,
			RawExcerpt:      payload,
			Metadata: map[string]interface{}{
				"parser": "text-log",
			},
		})
	}

	if len(events) > 0 {
		return events
	}

	for _, pattern := range derivedSkillPatterns {
		match := pattern.FindStringSubmatch(strings.ToLower(payload))
		if len(match) == 2 {
			events = append(events, model.Event{
				EventID:         fmt.Sprintf("%s:%s:%s:derived", prefix, timestamp.Format(time.RFC3339), match[1]),
				Timestamp:       timestamp,
				EventType:       "skill.suggested",
				SkillName:       match[1],
				Status:          "unknown",
				Source:          sourceName,
				DetectionMethod: "derived",
				Confidence:      0.72,
				RawExcerpt:      payload,
				Metadata: map[string]interface{}{
					"parser": "text-log",
				},
			})
			break
		}
	}

	return events
}

func extractTimestamp(line string, fallback time.Time) (time.Time, string) {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return fallback, line
	}

	candidates := []string{}
	candidates = append(candidates, parts[0])
	if len(parts) >= 2 {
		candidates = append(candidates, parts[0]+" "+parts[1])
	}

	formats := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}

	for _, candidate := range candidates {
		for _, format := range formats {
			if ts, err := time.Parse(format, candidate); err == nil {
				return ts.UTC(), strings.TrimSpace(strings.TrimPrefix(line, candidate))
			}
		}
	}

	return fallback, line
}

func parseUnix(raw string) (time.Time, error) {
	seconds, err := time.ParseDuration(raw + "s")
	if err != nil {
		return time.Time{}, err
	}
	return time.Unix(int64(seconds.Seconds()), 0).UTC(), nil
}
