#!/bin/bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd -- "$repo_root"

if [[ $(uname -s) != Darwin ]]; then
    echo 'Hypervisor.framework tests require macOS.' >&2
    exit 1
fi

build_dir=$(mktemp -d "${TMPDIR:-/tmp}/microvmm-hvf.XXXXXXXX")
trap 'rm -rf -- "$build_dir"' EXIT

go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}' ./... > "$build_dir/packages"
binary="$build_dir/hvf.test"

while IFS= read -r package_dir <&3; do
    [[ -n $package_dir ]] || continue
    (
        cd -- "$package_dir"
        go test -c -o "$binary" .
        codesign --force --sign - --entitlements "$repo_root/entitlements.plist" "$binary"
        "$binary" "$@"
    )
    rm -- "$binary"
done 3< "$build_dir/packages"
