# Release Announcement Draft

## skill-usage-analytics v0.1.0

`skill-usage-analytics` is a CLI-first skill package for measuring how locally installed skills are actually used.

### What ships in v0.1.0

- offline-first ingestion from:
  - JSONL event files
  - text logs / conversation exports
  - zsh shell history
- SQLite-backed local event storage
- strict event-quality rules with confidence-aware filtering
- four report views:
  - top
  - trend
  - sessions
  - quality
- export to JSON, CSV, and Markdown
- parser profiles for Codex-style text logs and zsh history

### Why this exists

Most skill ecosystems can install skills, but they cannot answer the obvious question: which skills are actually being used?

This package gives you a clean local path to:

- build a skill leaderboard
- inspect adoption over time
- compare high-confidence vs weak detections
- understand usage patterns per session

### What is not in v0.1.0

- real-time watch mode
- daemon mode
- hooks
- dashboard UI
- host-specific deep parsers beyond the initial profiles

Those belong to v2, not this release.
