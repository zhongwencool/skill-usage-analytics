package source

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestReadTextLogParsesExplicitAndDerivedEvents(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "codex.log")
	content := "" +
		"2026-04-09T08:00:00Z assistant: $code-review review this PR\n" +
		"2026-04-09T08:03:00Z assistant: using skill-creator to draft a new skill package\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	events, err := ReadTextLog(path, "text-log")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].SkillName != "code-review" || events[0].DetectionMethod != "explicit" {
		t.Fatalf("unexpected first event: %+v", events[0])
	}
	if events[1].SkillName != "skill-creator" || events[1].DetectionMethod != "derived" {
		t.Fatalf("unexpected second event: %+v", events[1])
	}
}

func TestReadShellHistoryParsesZshFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.txt")
	content := "" +
		": 1775683200:0;$code-review review this PR\n" +
		": 1775686800:0;$web-access latest docs\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	events, err := ReadShellHistory(path, "shell-history")
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].SkillName != "code-review" || events[1].SkillName != "web-access" {
		t.Fatalf("unexpected skill names: %+v", events)
	}
}

func TestImportFileUsesProfileOverrides(t *testing.T) {
	events, err := ImportFile(
		filepath.Join("..", "..", "examples", "sample-shell-history.txt"),
		ImportOptions{Profile: "zsh-history"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected parsed events")
	}
	if events[0].Source != "zsh-history" {
		t.Fatalf("expected source zsh-history, got %s", events[0].Source)
	}
}

func TestReadCodexArchivedSessionParsesSessionIDAndMarkdownSkill(t *testing.T) {
	events, err := ReadCodexArchivedSession(
		filepath.Join("..", "..", "examples", "sample-codex-archived-session.jsonl"),
		"codex-archived-session",
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
	if events[0].SkillName != "askemq-discourse-ops" {
		t.Fatalf("unexpected first skill: %+v", events[0])
	}
	if events[0].SessionID != "019d6ff7-f608-7322-8f3c-fea680a2e4cc" {
		t.Fatalf("expected session id, got %+v", events[0])
	}
	if events[1].SkillName != "skill-creator" {
		t.Fatalf("unexpected second skill: %+v", events[1])
	}
}

func TestReadCodexArchivedSessionDirectory(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join("..", "..", "examples", "sample-codex-archived-session.jsonl")
	for i := 0; i < 2; i++ {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("session-%d.jsonl", i)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	events, err := ImportFile(dir, ImportOptions{Profile: "codex-archived-session"})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 4 {
		t.Fatalf("expected 4 events, got %d", len(events))
	}
}
