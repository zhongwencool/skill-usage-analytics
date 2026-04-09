package source

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

func ReadJSONL(path string) ([]model.Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var events []model.Event
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var event model.Event
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		if err := event.Validate(); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
		events = append(events, event)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func WriteJSONL(path string, events []model.Event) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	for _, event := range events {
		row := map[string]any{
			"event_id":         event.EventID,
			"timestamp":        event.Timestamp.UTC().Format(time.RFC3339),
			"event_type":       event.EventType,
			"skill_name":       event.SkillName,
			"status":           event.Status,
			"source":           event.Source,
			"session_id":       event.SessionID,
			"actor":            event.Actor,
			"project_path":     event.ProjectPath,
			"duration_ms":      event.DurationMS,
			"detection_method": event.DetectionMethod,
			"confidence":       event.Confidence,
			"raw_excerpt":      event.RawExcerpt,
			"metadata":         event.Metadata,
		}
		if err := enc.Encode(row); err != nil {
			return err
		}
	}

	return nil
}
