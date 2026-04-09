package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Event struct {
	EventID         string                 `json:"event_id"`
	Timestamp       time.Time              `json:"timestamp"`
	EventType       string                 `json:"event_type"`
	SkillName       string                 `json:"skill_name"`
	Status          string                 `json:"status,omitempty"`
	Source          string                 `json:"source"`
	SessionID       string                 `json:"session_id,omitempty"`
	Actor           string                 `json:"actor,omitempty"`
	ProjectPath     string                 `json:"project_path,omitempty"`
	DurationMS      int64                  `json:"duration_ms,omitempty"`
	DetectionMethod string                 `json:"detection_method"`
	Confidence      float64                `json:"confidence"`
	RawExcerpt      string                 `json:"raw_excerpt"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

func (e *Event) UnmarshalJSON(data []byte) error {
	type alias struct {
		EventID         string                 `json:"event_id"`
		Timestamp       string                 `json:"timestamp"`
		EventType       string                 `json:"event_type"`
		SkillName       string                 `json:"skill_name"`
		Status          string                 `json:"status,omitempty"`
		Source          string                 `json:"source"`
		SessionID       string                 `json:"session_id,omitempty"`
		Actor           string                 `json:"actor,omitempty"`
		ProjectPath     string                 `json:"project_path,omitempty"`
		DurationMS      int64                  `json:"duration_ms,omitempty"`
		DetectionMethod string                 `json:"detection_method"`
		Confidence      float64                `json:"confidence"`
		RawExcerpt      string                 `json:"raw_excerpt"`
		Metadata        map[string]interface{} `json:"metadata,omitempty"`
	}

	var raw alias
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	ts, err := time.Parse(time.RFC3339, raw.Timestamp)
	if err != nil {
		return fmt.Errorf("timestamp must be RFC3339: %w", err)
	}

	e.EventID = raw.EventID
	e.Timestamp = ts
	e.EventType = raw.EventType
	e.SkillName = raw.SkillName
	e.Status = raw.Status
	e.Source = raw.Source
	e.SessionID = raw.SessionID
	e.Actor = raw.Actor
	e.ProjectPath = raw.ProjectPath
	e.DurationMS = raw.DurationMS
	e.DetectionMethod = raw.DetectionMethod
	e.Confidence = raw.Confidence
	e.RawExcerpt = raw.RawExcerpt
	e.Metadata = raw.Metadata
	return nil
}

func (e Event) Validate() error {
	if strings.TrimSpace(e.EventID) == "" {
		return fmt.Errorf("event_id is required")
	}
	if strings.TrimSpace(e.EventType) == "" {
		return fmt.Errorf("event_type is required")
	}
	if strings.TrimSpace(e.SkillName) == "" {
		return fmt.Errorf("skill_name is required")
	}
	if strings.TrimSpace(e.Source) == "" {
		return fmt.Errorf("source is required")
	}
	if strings.TrimSpace(e.DetectionMethod) == "" {
		return fmt.Errorf("detection_method is required")
	}
	if strings.TrimSpace(e.RawExcerpt) == "" {
		return fmt.Errorf("raw_excerpt is required")
	}
	if e.Confidence < 0 || e.Confidence > 1 {
		return fmt.Errorf("confidence must be between 0 and 1")
	}

	switch e.EventType {
	case "skill.invoked", "skill.completed", "skill.failed", "skill.suggested", "skill.installed":
	default:
		return fmt.Errorf("unsupported event_type: %s", e.EventType)
	}

	switch e.DetectionMethod {
	case "explicit", "derived", "heuristic":
	default:
		return fmt.Errorf("unsupported detection_method: %s", e.DetectionMethod)
	}

	switch e.Status {
	case "", "success", "failure", "unknown":
	default:
		return fmt.Errorf("unsupported status: %s", e.Status)
	}

	if err := e.validateQualityRules(); err != nil {
		return err
	}

	return nil
}

func (e Event) ConfidenceBand() string {
	switch {
	case e.Confidence >= 0.9:
		return "high"
	case e.Confidence >= 0.6:
		return "medium"
	default:
		return "low"
	}
}

func (e Event) MetadataJSON() (string, error) {
	if len(e.Metadata) == 0 {
		return "{}", nil
	}
	data, err := json.Marshal(e.Metadata)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (e *Event) UnmarshalMetadataJSON(raw string) error {
	if strings.TrimSpace(raw) == "" {
		e.Metadata = map[string]interface{}{}
		return nil
	}

	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &metadata); err != nil {
		return fmt.Errorf("invalid metadata_json: %w", err)
	}
	e.Metadata = metadata
	return nil
}

func (e Event) validateQualityRules() error {
	switch e.DetectionMethod {
	case "explicit":
		if e.Confidence < 0.9 {
			return fmt.Errorf("explicit events must have confidence >= 0.9")
		}
	case "derived":
		if e.Confidence < 0.5 || e.Confidence >= 0.95 {
			return fmt.Errorf("derived events must have confidence in [0.5, 0.95)")
		}
	case "heuristic":
		if e.Confidence >= 0.8 {
			return fmt.Errorf("heuristic events must have confidence < 0.8")
		}
	}

	switch e.EventType {
	case "skill.failed":
		if e.Status != "" && e.Status != "failure" {
			return fmt.Errorf("skill.failed events must use failure status")
		}
	case "skill.completed":
		if e.Status == "failure" {
			return fmt.Errorf("skill.completed events cannot use failure status")
		}
	}

	return nil
}
