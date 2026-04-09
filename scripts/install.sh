#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEFAULT_BIN_DIR="${HOME}/.local/bin"
BIN_DIR="${BIN_DIR:-$DEFAULT_BIN_DIR}"
BIN_NAME="skill-usage-analytics"
VERSION="${VERSION:-0.1.0-dev}"

mkdir -p "$BIN_DIR"

if ! command -v go >/dev/null 2>&1; then
  echo "error: Go is required to build ${BIN_NAME}" >&2
  exit 1
fi

echo "building ${BIN_NAME} into ${BIN_DIR}"
(
  cd "$ROOT_DIR"
  go build -ldflags "-X github.com/zhongwencool/skill-usage-analytics/internal/app.Version=${VERSION}" \
    -o "${BIN_DIR}/${BIN_NAME}" ./cmd/skill-usage-analytics
)

chmod +x "${BIN_DIR}/${BIN_NAME}"

echo "installed ${BIN_NAME} to ${BIN_DIR}/${BIN_NAME}"
echo "add ${BIN_DIR} to PATH if it is not already exported"
