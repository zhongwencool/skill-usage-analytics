package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

type SQLiteStore struct {
	db *sql.DB
}

func Open(path string) (*SQLiteStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) InsertEvents(events []model.Event) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	stmt, err := tx.Prepare(`
		INSERT INTO events (
			event_id, timestamp, event_type, skill_name, status, source,
			session_id, actor, project_path, duration_ms, detection_method,
			confidence, raw_excerpt, metadata_json
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(event_id) DO UPDATE SET
			timestamp = excluded.timestamp,
			event_type = excluded.event_type,
			skill_name = excluded.skill_name,
			status = excluded.status,
			source = excluded.source,
			session_id = excluded.session_id,
			actor = excluded.actor,
			project_path = excluded.project_path,
			duration_ms = excluded.duration_ms,
			detection_method = excluded.detection_method,
			confidence = excluded.confidence,
			raw_excerpt = excluded.raw_excerpt,
			metadata_json = excluded.metadata_json
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, event := range events {
		metadata, err := event.MetadataJSON()
		if err != nil {
			return err
		}
		if _, err := stmt.Exec(
			event.EventID,
			event.Timestamp.UTC().Format(time.RFC3339),
			event.EventType,
			event.SkillName,
			event.Status,
			event.Source,
			event.SessionID,
			event.Actor,
			event.ProjectPath,
			event.DurationMS,
			event.DetectionMethod,
			event.Confidence,
			event.RawExcerpt,
			metadata,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLiteStore) ReadEvents() ([]model.Event, error) {
	rows, err := s.db.Query(`
		SELECT event_id, timestamp, event_type, skill_name, status, source,
		       session_id, actor, project_path, duration_ms, detection_method,
		       confidence, raw_excerpt, metadata_json
		FROM events
		ORDER BY timestamp ASC, event_id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []model.Event
	for rows.Next() {
		var (
			event        model.Event
			timestampRaw string
			metadataRaw  string
		)
		if err := rows.Scan(
			&event.EventID,
			&timestampRaw,
			&event.EventType,
			&event.SkillName,
			&event.Status,
			&event.Source,
			&event.SessionID,
			&event.Actor,
			&event.ProjectPath,
			&event.DurationMS,
			&event.DetectionMethod,
			&event.Confidence,
			&event.RawExcerpt,
			&metadataRaw,
		); err != nil {
			return nil, err
		}

		event.Timestamp, err = time.Parse(time.RFC3339, timestampRaw)
		if err != nil {
			return nil, fmt.Errorf("invalid timestamp in db: %w", err)
		}
		if err := event.UnmarshalMetadataJSON(metadataRaw); err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, rows.Err()
}

func (s *SQLiteStore) migrate() error {
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS events (
			event_id TEXT PRIMARY KEY,
			timestamp TEXT NOT NULL,
			event_type TEXT NOT NULL,
			skill_name TEXT NOT NULL,
			status TEXT,
			source TEXT NOT NULL,
			session_id TEXT,
			actor TEXT,
			project_path TEXT,
			duration_ms INTEGER,
			detection_method TEXT NOT NULL,
			confidence REAL NOT NULL,
			raw_excerpt TEXT NOT NULL,
			metadata_json TEXT NOT NULL DEFAULT '{}'
		);
		CREATE INDEX IF NOT EXISTS idx_events_timestamp ON events(timestamp);
		CREATE INDEX IF NOT EXISTS idx_events_skill_name ON events(skill_name);
		CREATE INDEX IF NOT EXISTS idx_events_session_id ON events(session_id);
	`)
	return err
}
