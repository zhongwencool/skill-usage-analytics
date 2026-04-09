# Releasing

## Version bump

1. Update `VERSION`
2. If needed, update `internal/app/version.go` default dev version after release
3. Commit changes

## Local verification

```bash
make fmt
make test
VERSION=$(cat VERSION) make build
VERSION=$(cat VERSION) make release-dry-run
```

## Tag and publish

```bash
git tag "v$(cat VERSION)"
git push origin "v$(cat VERSION)"
```

The GitHub Actions release workflow builds binaries and attaches them to the tagged release.
