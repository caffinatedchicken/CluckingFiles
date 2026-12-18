#!/usr/bin/env bash
# Builds dist/CluckingFiles.exe for Windows x64. Requires Go 1.24+.
# The resource step (icon/manifest) needs windres from mingw-w64; if it is
# missing, the committed rsrc_windows_amd64.syso is used.
set -euo pipefail
cd "$(dirname "$0")"
if command -v x86_64-w64-mingw32-windres >/dev/null; then
  (cd assets && x86_64-w64-mingw32-windres --preprocessor=cpp --preprocessor-arg=-P -O coff -i cluckingfiles.rc -o ../cmd/cluckingfiles/rsrc_windows_amd64.syso)
fi
VERSION="${VERSION:-$(sed -n 's/^var Version = "\(.*\)"$/\1/p' internal/version/version.go)}"
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -H windowsgui -X github.com/caffinatedchicken/CluckingFiles/internal/version.Version=${VERSION}" \
  -o dist/CluckingFiles.exe ./cmd/cluckingfiles
echo "Built dist/CluckingFiles.exe ${VERSION}"
