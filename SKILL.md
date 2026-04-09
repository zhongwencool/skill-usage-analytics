---
name: skill-usage-analytics
description: Track and analyze usage frequency for locally installed skills. Use this whenever the user wants to measure which skills are actually being invoked, build a skill leaderboard, inspect trends over time, validate imported skill events, or create usage analytics for an agent skill ecosystem.
---

# Skill Usage Analytics

Use this skill when the user wants **measurement**, not just installation or discovery.

This skill covers:

- tracking how often skills are used
- importing skill events from logs, shell history, or JSONL
- validating event quality
- generating usage leaderboards
- generating time trends
- analyzing per-session skill usage
- evaluating how much of the dataset is explicit vs heuristic detection

Do not use this skill when the user only wants to search for or install more skills. That is a separate concern.

## Package Shape

This package is `CLI-first, skill-second`.

- The CLI performs import, validation, reporting, and export.
- The skill provides routing, event model guidance, and reporting interpretation.

## Core Rules

1. Normalize raw inputs into the standard JSONL event format before treating them as real analytics data.
2. Preserve `raw_excerpt`, `source`, `detection_method`, and `confidence`. If you drop provenance, your analytics become fiction.
3. Default reports should prefer `explicit` and `derived` events. Only include weak `heuristic` events when the user asks for broad coverage or low-confidence analysis.
4. Keep v1 offline-first. Do not drift into daemon or dashboard work unless the user explicitly wants v2 scope.
5. Prefer named parser profiles over ad-hoc parsing rules when a host format is known.

## Standard Workflow

### 1. Initialize a workspace

```bash
go run ./cmd/skill-usage-analytics init
```

This creates a local `.skill-usage-analytics/` workspace with room for normalized events, reports, and future SQLite state.

### 2. Validate a normalized dataset

```bash
go run ./cmd/skill-usage-analytics validate --input ./examples/sample-events.jsonl
```

Use this before trusting a dataset.

### 3. Generate reports

```bash
go run ./cmd/skill-usage-analytics import --input ./examples/sample-events.jsonl --format jsonl
go run ./cmd/skill-usage-analytics import --input ./examples/sample-codex-log.txt --profile codex-text-log
go run ./cmd/skill-usage-analytics import --input ~/.codex/archived_sessions --profile codex-archived-session
go run ./cmd/skill-usage-analytics import --input ./examples/sample-shell-history.txt --profile zsh-history
go run ./cmd/skill-usage-analytics report top
go run ./cmd/skill-usage-analytics report trend --by week
go run ./cmd/skill-usage-analytics report sessions
go run ./cmd/skill-usage-analytics report quality --min-confidence 0.6 --include-heuristic=false
```

## Report Semantics

### `report top`

Use this when the user wants:

- most-used skills
- top N skills
- skill leaderboard

### `report trend`

Use this when the user wants:

- daily or weekly usage trend
- whether a skill is getting used more or less
- historical adoption

### `report sessions`

Use this when the user wants:

- what happened per session
- which skills cluster together
- which sessions are skill-heavy vs skill-light

### `report quality`

Use this when the user wants:

- confidence distribution
- explicit vs heuristic mix
- whether the import pipeline is trustworthy
- whether the dataset survives stricter filtering rules

## Event Schema

Read [schema/skill-event.schema.json](./schema/skill-event.schema.json) when changing ingestion or exporting a canonical event format.
Read [profiles/codex-text-log.json](./profiles/codex-text-log.json), [profiles/codex-archived-session.json](./profiles/codex-archived-session.json), and [profiles/zsh-history.json](./profiles/zsh-history.json) before adding new source parsers.

Important required fields:

- `event_id`
- `timestamp`
- `event_type`
- `skill_name`
- `source`
- `detection_method`
- `confidence`
- `raw_excerpt`

Quality rules already enforced by the code:

- `explicit` requires confidence `>= 0.9`
- `derived` requires confidence in `[0.5, 0.95)`
- `heuristic` requires confidence `< 0.8`

## Codex Archived Sessions

Use the `codex-archived-session` profile when the input is a Codex archived session file or the whole `~/.codex/archived_sessions` directory.

This parser intentionally:

- reads only `event_msg` records with `payload.type == user_message`
- carries `session_meta.id` into emitted events
- rewrites `[$skill](.../SKILL.md)` into explicit skill invocations
- ignores `$CODEX_HOME`-style environment-variable noise

## V1 Boundary

Do not smuggle v2 into v1.

V1 is:

- offline import
- validation
- normalized JSONL
- four reports
- text / JSON / CSV / Markdown outputs

V2 is:

- watch mode
- daemon mode
- hooks
- dashboard
- direct event collectors

## Publish Hygiene

Before calling this package publish-ready:

1. Run the release checklist in [docs/release.md](./docs/release.md).
2. Keep generated data out of git via `.gitignore`.
3. Do not claim support for a host source until it has both a parser profile and a tested parser implementation.

## Output Style

When reporting analytics results:

1. State the dataset source and event count.
2. State whether low-confidence events were included.
3. Present the requested view.
4. Call out obvious quality problems if the data is weak.

If the user asks for interpretation, do not just dump numbers. Explain whether usage is concentrated, broad, noisy, or under-instrumented.
