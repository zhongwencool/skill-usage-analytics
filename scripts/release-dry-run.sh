#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP="skill-usage-analytics"
VERSION="${VERSION:-$(cat "${ROOT_DIR}/VERSION")}"
DIST_DIR="${ROOT_DIR}/dist/${VERSION}"

mkdir -p "${DIST_DIR}"

targets=(
  "darwin amd64"
  "darwin arm64"
  "linux amd64"
  "linux arm64"
  "windows amd64"
)

for target in "${targets[@]}"; do
  read -r goos goarch <<<"${target}"
  ext=""
  if [[ "${goos}" == "windows" ]]; then
    ext=".exe"
  fi
  out="${DIST_DIR}/${APP}_${VERSION}_${goos}_${goarch}${ext}"
  echo "building ${out}"
  (
    cd "${ROOT_DIR}"
    GOOS="${goos}" GOARCH="${goarch}" \
      go build \
      -ldflags "-X github.com/zhongwencool/skill-usage-analytics/internal/app.Version=${VERSION}" \
      -o "${out}" ./cmd/${APP}
  )
done

echo "release dry run complete: ${DIST_DIR}"
