#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
output="${1:-bin/microvmm}"
mkdir -p "$(dirname "$output")"
go build -o "$output" ./cmd/microvmm
codesign --force --sign - --entitlements entitlements.plist "$output"
