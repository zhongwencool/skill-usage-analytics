# Release Checklist

Use this checklist before publishing `skill-usage-analytics`.

## 1. Repository Identity

- Replace the placeholder module path in `go.mod`
- Decide the canonical repository URL
- Add a real license file
- Add repository metadata to README once the URL is final

## 2. Quality Gate

- Run `gofmt -w ./cmd ./internal`
- Run `go test ./...`
- Run the CLI against `examples/sample-events.jsonl`
- Run the CLI against `examples/sample-codex-log.txt`
- Run the CLI against `examples/sample-shell-history.txt`

## 3. Package Shape

- Keep `SKILL.md` aligned with the actual CLI
- Keep `schema/skill-event.schema.json` aligned with the model
- Keep `profiles/*.json` aligned with supported parser behavior
- Keep generated files out of git via `.gitignore`

## 4. Release Artifacts

- Decide whether to ship source only, prebuilt binaries, or both
- If shipping binaries, produce darwin/linux/windows builds
- If shipping source only, verify `scripts/install.sh` works on a clean machine

## 5. V1 Boundary

Do not ship unfinished v2 claims as if they already exist.

V1 promises:

- offline import
- validation
- sqlite-backed persistence
- top / trend / sessions / quality reports
- json / csv / markdown export

V2 belongs in roadmap only:

- watch mode
- daemon mode
- hooks
- dashboard
