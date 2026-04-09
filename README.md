# Skill Usage Analytics

[![CI](https://github.com/zhongwencool/skill-usage-analytics/actions/workflows/ci.yml/badge.svg)](https://github.com/zhongwencool/skill-usage-analytics/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zhongwencool/skill-usage-analytics)](https://github.com/zhongwencool/skill-usage-analytics/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](./LICENSE)

`skill-usage-analytics` is a publishable skill package plus a Go CLI for tracking how locally installed skills are used.

The design is `CLI-first, skill-second`:

- The Go binary does the deterministic work: import, validate, aggregate, and export.
- `SKILL.md` teaches an agent when to use the tool, how to interpret the reports, and how to extend the event pipeline.

## Scope

This package targets **all locally installed skills**, not just a single repository or skill bundle.

It tracks usage from three v1 input sources:

- JSONL event files
- text logs / conversation exports
- shell history or command logs

## Current Release Status

This repository is already in a credible v1 pre-release state.

The main remaining work is release discipline, not core implementation:

- tighten host-specific parsers
- tag and publish binaries
- validate the release flow against the real GitHub repository

## V1 Goals

Version 1 is intentionally offline-first:

- import usage events from supported sources
- normalize events into a standard JSONL schema
- validate imported events
- generate four report views:
  - `top`
  - `trend`
  - `sessions`
  - `quality`
- export report data as text, JSON, CSV, or Markdown

## V2 Planned

Version 2 is already part of the roadmap, but not part of the first shipping scope:

- real-time `watch`
- daemon mode
- hook integration
- direct event emission API
- lightweight dashboard
- more parser profiles

## Event Model

The package ships a standard event schema at [schema/skill-event.schema.json](./schema/skill-event.schema.json).

Core event types:

- `skill.invoked`
- `skill.completed`
- `skill.failed`
- `skill.suggested`
- `skill.installed`

Important fields:

- `skill_name`
- `timestamp`
- `session_id`
- `source`
- `detection_method`
- `confidence`
- `raw_excerpt`

The first release treats detection quality as a first-class concern. Every imported event should record `explicit`, `derived`, or `heuristic` provenance plus a confidence score.

## Directory Layout

```text
skill-usage-analytics/
├── SKILL.md
├── README.md
├── .gitignore
├── go.mod
├── docs/
│   └── release.md
├── profiles/
│   ├── codex-text-log.json
│   └── zsh-history.json
├── scripts/
│   └── install.sh
├── cmd/
│   └── skill-usage-analytics/
│       └── main.go
├── internal/
│   ├── app/
│   ├── model/
│   ├── report/
│   ├── source/
│   └── store/
├── examples/
│   └── sample-events.jsonl
└── schema/
    └── skill-event.schema.json
```

## CLI Commands

The skeleton ships these commands:

- `init`
- `import`
- `validate`
- `report top`
- `report trend`
- `report sessions`
- `report quality`
- `export`

The current skeleton already supports:

- initializing a workspace
- importing from `jsonl`, `text`, and `shell` sources
- validating JSONL event files
- writing imported events into SQLite
- generating reports from JSONL input or SQLite state
- filtering reports by confidence threshold
- excluding heuristic detections when the user wants a stricter dataset
- aggregating usage by project path when the source carries repository context

SQLite is now the default persistence layer for imported events, while normalized JSONL remains the exchange format and debugging surface.

## Parser Profiles

This package now ships parser profile examples:

- [`profiles/codex-text-log.json`](./profiles/codex-text-log.json)
- [`profiles/codex-archived-session.json`](./profiles/codex-archived-session.json)
- [`profiles/zsh-history.json`](./profiles/zsh-history.json)

These are not decorative junk. They are the contract surface for future host-specific parsers.

The current Go code already supports:

- generic text logs with explicit and derived skill detection
- Codex archived session JSONL files and directories
- zsh-style shell history with explicit `$skill` extraction
- parser profile selection through `--profile`

When you add more hosts, add a profile first, then code the parser. Doing it in the opposite order is how parser behavior becomes undocumented garbage.

## Quick Start

```bash
cd skill-usage-analytics
./scripts/install.sh
go run ./cmd/skill-usage-analytics init
go run ./cmd/skill-usage-analytics import --input ./examples/sample-events.jsonl --format jsonl
go run ./cmd/skill-usage-analytics import --input ./examples/sample-codex-log.txt --profile codex-text-log
go run ./cmd/skill-usage-analytics import --input ~/.codex/archived_sessions --profile codex-archived-session
go run ./cmd/skill-usage-analytics import --input ./examples/sample-shell-history.txt --profile zsh-history
go run ./cmd/skill-usage-analytics validate --input ./examples/sample-events.jsonl
go run ./cmd/skill-usage-analytics report top
go run ./cmd/skill-usage-analytics report trend --by week
go run ./cmd/skill-usage-analytics report projects
go run ./cmd/skill-usage-analytics report quality --min-confidence 0.6 --include-heuristic=false
```

## Publish Notes

Before publishing:

1. Review [`docs/release.md`](./docs/release.md) and run the full checklist.
2. Decide whether the release ships a prebuilt binary, source-only install, or both.
3. Tighten parser profiles for more host ecosystems.

## Install

### Source install

```bash
git clone https://github.com/zhongwencool/skill-usage-analytics.git
cd skill-usage-analytics
./scripts/install.sh
```

By default this installs the binary into `~/.local/bin`. Override with `BIN_DIR=/your/path ./scripts/install.sh`.

### Direct usage without install

```bash
go run ./cmd/skill-usage-analytics report top
```

## Strict Reporting

When you need cleaner analytics:

```bash
skill-usage-analytics report top --min-confidence 0.6 --include-heuristic=false
skill-usage-analytics export --view quality --format md --output ./reports/quality.md --min-confidence 0.6
```

This trims weak matches before reporting.

## Real Codex Sessions

If you use Codex locally, you can now import archived session logs directly:

```bash
skill-usage-analytics import \
  --input ~/.codex/archived_sessions \
  --profile codex-archived-session
```

The parser only reads `event_msg.user_message` entries, carries `session_id` forward from `session_meta`, rewrites `[$skill](.../SKILL.md)` links into explicit skill events, and ignores environment-variable noise such as `$CODEX_HOME`.

## Release Workflow

The release checklist lives at [`docs/release.md`](./docs/release.md).
The release command flow lives at [`docs/releasing.md`](./docs/releasing.md).
The launch copy draft lives at [`docs/release-announcement-v1.md`](./docs/release-announcement-v1.md).

The short version:

1. bump `VERSION`
2. run tests
3. verify example imports
4. verify install script
5. publish only v1 claims that already work

## Versioning

- current release target: [`VERSION`](./VERSION)
- CLI runtime version: `skill-usage-analytics version`

Build with an explicit release version:

```bash
VERSION=$(cat VERSION) make build
VERSION=$(cat VERSION) make release-dry-run
```

## Parser Strategy

The package treats parser logic as pluggable source profiles:

- structured JSONL is the source of truth
- weak sources import into normalized JSONL
- reports should run on normalized events, not on raw logs

That separation keeps the product sane. Mixing parser heuristics with reporting logic would be lazy design and will rot fast.
