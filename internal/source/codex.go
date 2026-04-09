package source

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

type codexSessionRow struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

type codexSessionMeta struct {
	ID  string `json:"id"`
	CWD string `json:"cwd"`
}

type codexEventMessage struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

func ReadCodexArchivedSession(path string, sourceName string) ([]model.Event, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return readCodexArchivedSessionDir(path, sourceName)
	}
	return readSingleCodexArchivedSession(path, sourceName)
}

func readCodexArchivedSessionDir(path string, sourceName string) ([]model.Event, error) {
	entries, err := filepath.Glob(filepath.Join(path, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	sort.Strings(entries)

	var all []model.Event
	for _, entry := range entries {
		events, err := readSingleCodexArchivedSession(entry, sourceName)
		if err != nil {
			return nil, err
		}
		all = append(all, events...)
	}
	return all, nil
}

func readSingleCodexArchivedSession(path string, sourceName string) ([]model.Event, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var (
		events      []model.Event
		sessionID   string
		projectPath string
	)

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024*8)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		var row codexSessionRow
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNo, err)
		}

		switch row.Type {
		case "session_meta":
			var meta codexSessionMeta
			if err := json.Unmarshal(row.Payload, &meta); err == nil && strings.TrimSpace(meta.ID) != "" {
				sessionID = meta.ID
				projectPath = meta.CWD
			}
		case "event_msg":
			var payload codexEventMessage
			if err := json.Unmarshal(row.Payload, &payload); err != nil {
				return nil, fmt.Errorf("%s line %d: %w", path, lineNo, err)
			}
			if payload.Type != "user_message" || strings.TrimSpace(payload.Message) == "" {
				continue
			}

			ts, err := time.Parse(time.RFC3339Nano, row.Timestamp)
			if err != nil {
				ts, err = time.Parse(time.RFC3339, row.Timestamp)
				if err != nil {
					return nil, fmt.Errorf("%s line %d: invalid timestamp: %w", path, lineNo, err)
				}
			}

			normalized := normalizeCodexUserMessage(payload.Message)
			detected := detectSkillEventsWithOptions(
				normalized,
				ts.UTC(),
				sourceName,
				fmt.Sprintf("%s:%d", filepath.Base(path), lineNo),
				detectOptions{
					parser:    "codex-archived-session",
					sessionID: sessionID,
					metadata: map[string]interface{}{
						"archived_file": filepath.Base(path),
					},
				},
			)
			for i := range detected {
				detected[i].ProjectPath = projectPath
			}
			events = append(events, detected...)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}

func normalizeCodexUserMessage(message string) string {
	normalized := strings.ReplaceAll(message, "$CODEX_HOME", "CODEX_HOME")
	return codexSkillMarkdownPattern.ReplaceAllString(normalized, "$$$1")
}
