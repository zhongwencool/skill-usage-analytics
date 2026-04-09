package app

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/zhongwencool/skill-usage-analytics/internal/model"
	"github.com/zhongwencool/skill-usage-analytics/internal/report"
	"github.com/zhongwencool/skill-usage-analytics/internal/source"
	"github.com/zhongwencool/skill-usage-analytics/internal/store"
)

func Run(args []string) error {
	if len(args) == 0 {
		printUsage()
		return nil
	}

	switch args[0] {
	case "init":
		return runInit(args[1:])
	case "import":
		return runImport(args[1:])
	case "validate":
		return runValidate(args[1:])
	case "report":
		return runReport(args[1:])
	case "export":
		return runExport(args[1:])
	case "version", "--version", "-version":
		fmt.Println(Version)
		return nil
	case "-h", "--help", "help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage() {
	fmt.Println(`skill-usage-analytics

Usage:
  skill-usage-analytics init [--dir PATH]
  skill-usage-analytics import --input FILE [--format auto|jsonl|text|shell|codex-session] [--output FILE] [--db PATH]
  skill-usage-analytics validate --input FILE
  skill-usage-analytics report <top|trend|sessions|projects|quality> [--input FILE | --db PATH] [--by day|week]
  skill-usage-analytics export [--input FILE | --db PATH] --format json|csv|md --output FILE
  skill-usage-analytics version`)
}

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	dir := fs.String("dir", ".skill-usage-analytics", "workspace directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	paths := []string{
		*dir,
		filepath.Join(*dir, "events"),
		filepath.Join(*dir, "reports"),
		filepath.Join(*dir, "db"),
		filepath.Join(*dir, "profiles"),
	}
	for _, path := range paths {
		if err := os.MkdirAll(path, 0o755); err != nil {
			return err
		}
	}
	fmt.Printf("initialized workspace at %s\n", *dir)
	return nil
}

func runImport(args []string) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	input := fs.String("input", "", "source input file")
	format := fs.String("format", "auto", "input format: auto, jsonl, text, shell, codex-session")
	profile := fs.String("profile", "auto", "parser profile: auto, codex-text-log, codex-archived-session, zsh-history")
	sourceName := fs.String("source-name", "", "override source name stored in imported events")
	output := fs.String("output", "", "normalized output JSONL file")
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *input == "" {
		return errors.New("import requires --input")
	}

	events, err := source.ImportFile(*input, source.ImportOptions{
		Format:     *format,
		Profile:    *profile,
		SourceName: *sourceName,
	})
	if err != nil {
		return err
	}

	db, err := store.Open(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.InsertEvents(events); err != nil {
		return err
	}

	if *output == "" {
		*output = defaultImportOutputPath()
	}

	if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
		return err
	}
	if err := source.WriteJSONL(*output, events); err != nil {
		return err
	}

	fmt.Printf("imported %d events from %s into %s and %s\n", len(events), *input, *output, *dbPath)
	return nil
}

func runValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	input := fs.String("input", "", "input JSONL file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *input == "" {
		return errors.New("validate requires --input")
	}

	events, err := source.ReadJSONL(*input)
	if err != nil {
		return err
	}
	fmt.Printf("validated %d events from %s\n", len(events), *input)
	return nil
}

func runReport(args []string) error {
	if len(args) == 0 {
		return errors.New("report requires a view: top, trend, sessions, projects, or quality")
	}
	view := args[0]
	fs := flag.NewFlagSet("report "+view, flag.ContinueOnError)
	input := fs.String("input", "", "input JSONL file")
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	by := fs.String("by", "day", "trend granularity: day or week")
	minConfidence := fs.Float64("min-confidence", 0, "drop events below this confidence threshold")
	includeHeuristic := fs.Bool("include-heuristic", true, "whether to include heuristic events")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	events, err := loadEvents(*input, *dbPath)
	if err != nil {
		return err
	}
	events = filterEvents(events, *minConfidence, *includeHeuristic)

	switch view {
	case "top":
		fmt.Print(report.RenderTable("Top Skills", report.TopSkills(events)))
	case "trend":
		fmt.Print(report.RenderTable("Skill Trend", report.Trend(events, *by)))
	case "sessions":
		fmt.Print(report.RenderTable("Session Usage", report.SessionUsage(events)))
	case "projects":
		fmt.Print(report.RenderTable("Project Usage", report.Projects(events)))
	case "quality":
		fmt.Print(report.RenderTable("Detection Quality", report.Quality(events)))
	default:
		return fmt.Errorf("unsupported report view: %s", view)
	}
	return nil
}

func runExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	input := fs.String("input", "", "input JSONL file")
	dbPath := fs.String("db", defaultDBPath(), "SQLite database path")
	format := fs.String("format", "json", "output format: json, csv, md")
	output := fs.String("output", "", "output file")
	view := fs.String("view", "top", "report view: top, trend, sessions, projects, quality")
	by := fs.String("by", "day", "trend granularity for trend view")
	minConfidence := fs.Float64("min-confidence", 0, "drop events below this confidence threshold")
	includeHeuristic := fs.Bool("include-heuristic", true, "whether to include heuristic events")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *output == "" {
		return errors.New("export requires --output")
	}

	events, err := loadEvents(*input, *dbPath)
	if err != nil {
		return err
	}
	events = filterEvents(events, *minConfidence, *includeHeuristic)

	var rows []report.Row
	switch *view {
	case "top":
		rows = report.TopSkills(events)
	case "trend":
		rows = report.Trend(events, *by)
	case "sessions":
		rows = report.SessionUsage(events)
	case "projects":
		rows = report.Projects(events)
	case "quality":
		rows = report.Quality(events)
	default:
		return fmt.Errorf("unsupported view: %s", *view)
	}

	switch *format {
	case "json":
		return writeJSON(*output, rows)
	case "csv":
		return writeCSV(*output, rows)
	case "md":
		if err := os.MkdirAll(filepath.Dir(*output), 0o755); err != nil {
			return err
		}
		return os.WriteFile(*output, []byte(report.MarshalMarkdown(*view, rows, time.Now())), 0o644)
	default:
		return fmt.Errorf("unsupported format: %s", *format)
	}
}

func loadEvents(input string, dbPath string) ([]model.Event, error) {
	if input != "" {
		return source.ReadJSONL(input)
	}

	db, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return db.ReadEvents()
}

func defaultDBPath() string {
	return filepath.Join(".skill-usage-analytics", "db", "skill-usage.db")
}

func defaultImportOutputPath() string {
	return filepath.Join(
		".skill-usage-analytics",
		"events",
		fmt.Sprintf("import-%s.jsonl", time.Now().UTC().Format("20060102T150405Z")),
	)
}

func filterEvents(events []model.Event, minConfidence float64, includeHeuristic bool) []model.Event {
	filtered := make([]model.Event, 0, len(events))
	for _, event := range events {
		if event.Confidence < minConfidence {
			continue
		}
		if !includeHeuristic && event.DetectionMethod == "heuristic" {
			continue
		}
		filtered = append(filtered, event)
	}
	return filtered
}

func writeJSON(path string, rows []report.Row) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(rows, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func writeCSV(path string, rows []report.Row) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()

	if err := w.Write([]string{"key", "count"}); err != nil {
		return err
	}
	for _, row := range rows {
		if err := w.Write([]string{row.Key, fmt.Sprintf("%d", row.Count)}); err != nil {
			return err
		}
	}
	return w.Error()
}
