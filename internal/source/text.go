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
	explicitSkillPattern      = regexp.MustCompile(`\$([a-z0-9][a-z0-9-]*)`)
	codexSkillMarkdownPattern = regexp.MustCompile(`\[\$([a-z0-9][a-z0-9-]*)\]\([^\)]*SKILL\.md\)`)
	derivedSkillPatterns      = []*regexp.Regexp{
		regexp.MustCompile(`\busing ([a-z0-9][a-z0-9-]*)\b`),
		regexp.MustCompile(`\buse ([a-z0-9][a-z0-9-]*)\b`),
		regexp.MustCompile(`\b([a-z0-9][a-z0-9-]*) skill\b`),
	}
	zshHistoryPattern = regexp.MustCompile(`^:\s*(\d+):\d+;(.*)$`)
)

type detectOptions struct {
	parser       string
	sessionID    string
	explicitOnly bool
	metadata     map[string]interface{}
}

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

		timestamp, payload := extractTimestamp(line, fallback)
		events = append(events, detectSkillEventsWithOptions(
			payload,
			timestamp,
			sourceName,
			fmt.Sprintf("%s:%d", sourceName, lineNo),
			detectOptions{parser: "text-log"},
		)...)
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

		events = append(events, detectSkillEventsWithOptions(
			payload,
			ts,
			sourceName,
			fmt.Sprintf("%s:%d", sourceName, lineNo),
			detectOptions{parser: "shell-history", explicitOnly: true},
		)...)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func detectSkillEventsWithOptions(payload string, timestamp time.Time, sourceName string, prefix string, opts detectOptions) []model.Event {
	var events []model.Event

	for _, match := range explicitSkillPattern.FindAllStringSubmatch(payload, -1) {
		metadata := cloneMetadata(opts.metadata)
		metadata["parser"] = opts.parser
		events = append(events, model.Event{
			EventID:         fmt.Sprintf("%s:%s:%s:explicit", prefix, timestamp.Format(time.RFC3339), match[1]),
			Timestamp:       timestamp,
			EventType:       "skill.invoked",
			SkillName:       match[1],
			Status:          "unknown",
			Source:          sourceName,
			SessionID:       opts.sessionID,
			DetectionMethod: "explicit",
			Confidence:      1,
			RawExcerpt:      payload,
			Metadata:        metadata,
		})
	}

	if len(events) > 0 || opts.explicitOnly {
		return events
	}

	for _, pattern := range derivedSkillPatterns {
		match := pattern.FindStringSubmatch(strings.ToLower(payload))
		if len(match) == 2 {
			metadata := cloneMetadata(opts.metadata)
			metadata["parser"] = opts.parser
			events = append(events, model.Event{
				EventID:         fmt.Sprintf("%s:%s:%s:derived", prefix, timestamp.Format(time.RFC3339), match[1]),
				Timestamp:       timestamp,
				EventType:       "skill.suggested",
				SkillName:       match[1],
				Status:          "unknown",
				Source:          sourceName,
				SessionID:       opts.sessionID,
				DetectionMethod: "derived",
				Confidence:      0.72,
				RawExcerpt:      payload,
				Metadata:        metadata,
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

	candidates := []string{parts[0]}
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

func cloneMetadata(in map[string]interface{}) map[string]interface{} {
	out := map[string]interface{}{}
	for k, v := range in {
		out[k] = v
	}
	return out
}
