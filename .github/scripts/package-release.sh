#!/usr/bin/env bash
# Cross-compile tipsy for one GOOS/GOARCH pair and write a release archive.
set -euo pipefail

VERSION="${VERSION:?VERSION is required}"
GOOS="${GOOS:?GOOS is required}"
GOARCH="${GOARCH:?GOARCH is required}"
DIST_DIR="${DIST_DIR:-dist}"

binary="tipsy"
if [[ "${GOOS}" == "windows" ]]; then
  binary="tipsy.exe"
fi

archive_base="tipsy_${VERSION}_${GOOS}_${GOARCH}"
stage_dir="${DIST_DIR}/${archive_base}"

mkdir -p "${stage_dir}"

CGO_ENABLED=0 GOOS="${GOOS}" GOARCH="${GOARCH}" go build \
  -trimpath \
  -ldflags="-s -w -X main.Version=${VERSION}" \
  -o "${stage_dir}/${binary}" \
  ./cmd/tipsy

cp LICENSE README.md README-zh.md "${stage_dir}/"

if [[ "${GOOS}" == "windows" ]]; then
  (
    cd "${stage_dir}"
    zip -q -r "../${archive_base}.zip" .
  )
else
  tar -C "${stage_dir}" -czf "${DIST_DIR}/${archive_base}.tar.gz" .
fi

rm -rf "${stage_dir}"
