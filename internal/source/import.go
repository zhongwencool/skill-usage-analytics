package source

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
)

type ImportOptions struct {
	Format     string
	Profile    string
	SourceName string
}

func ImportFile(path string, opts ImportOptions) ([]model.Event, error) {
	format, sourceName, err := resolveImportProfile(path, opts)
	if err != nil {
		return nil, err
	}

	switch format {
	case "jsonl":
		return ReadJSONL(path)
	case "text":
		return ReadTextLog(path, sourceName)
	case "shell":
		return ReadShellHistory(path, sourceName)
	case "codex-session":
		return ReadCodexArchivedSession(path, sourceName)
	default:
		return nil, fmt.Errorf("unsupported import format: %s", format)
	}
}

func normalizeFormat(path string, format string) string {
	if format != "" && format != "auto" {
		return strings.ToLower(format)
	}

	switch strings.ToLower(filepath.Ext(path)) {
	case ".jsonl":
		return "jsonl"
	}

	lower := strings.ToLower(filepath.Base(path))
	if strings.Contains(lower, "history") {
		return "shell"
	}
	return "text"
}

func resolveImportProfile(path string, opts ImportOptions) (format string, sourceName string, err error) {
	profile := strings.ToLower(strings.TrimSpace(opts.Profile))
	switch profile {
	case "", "auto":
		format = normalizeFormat(path, opts.Format)
	case "codex-text-log":
		format = "text"
		sourceName = "codex-text-log"
	case "codex-archived-session":
		format = "codex-session"
		sourceName = "codex-archived-session"
	case "zsh-history":
		format = "shell"
		sourceName = "zsh-history"
	default:
		return "", "", fmt.Errorf("unsupported profile: %s", opts.Profile)
	}

	if format == "" {
		format = normalizeFormat(path, opts.Format)
	}
	if sourceName == "" {
		if strings.TrimSpace(opts.SourceName) != "" {
			sourceName = opts.SourceName
		} else {
			switch format {
			case "jsonl":
				sourceName = "jsonl-import"
			case "text":
				sourceName = "text-log"
			case "shell":
				sourceName = "shell-history"
			case "codex-session":
				sourceName = "codex-archived-session"
			default:
				sourceName = "unknown"
			}
		}
	}

	return format, sourceName, nil
}
