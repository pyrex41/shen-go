#!/usr/bin/env bash
# Fetch a ShenOSKernel release into kernel/<version>/, checking the archive's
# SHA-256. Usage: scripts/fetch-kernel.sh [version ...]   (default: all)
set -euo pipefail
cd "$(dirname "$0")/.."

[ $# -gt 0 ] || set -- $(cut -f1 kernel/pins.tsv)
for v in "$@"; do
    want=$(awk -v v="$v" '$1 == v {print $2}' kernel/pins.tsv)
    [[ "$v" =~ ^[0-9]+[.][0-9]+$ && "$want" =~ ^[0-9a-f]{64}$ ]] || { echo "unknown kernel $v" >&2; exit 1; }
    tmp=$(mktemp -d)
    name="ShenOSKernel-$v"
    curl -fsSL -o "$tmp/$name.tar.gz" \
        "https://github.com/Shen-Language/shen-sources/releases/download/shen-$v/$name.tar.gz"
    got=$(shasum -a 256 "$tmp/$name.tar.gz" | cut -d' ' -f1)
    [ "$got" = "$want" ] || { echo "fetch-kernel: $name: SHA-256 $got, want $want" >&2; exit 1; }
    tar -xzf "$tmp/$name.tar.gz" -C "$tmp"
    # shen-go builds nothing from the archive's lib/. Only the copy under the
    # default kernel is carried (cmd/shen/stlib/PROVENANCE.md refers to it).
    if [ "$v" != 43.7 ]; then
        rm -rf "$tmp/$name/lib"
    fi
    # PROVENANCE.md is this repository's own file, not part of the archive.
    if [ -f "kernel/$v/klambda/PROVENANCE.md" ]; then
        cp "kernel/$v/klambda/PROVENANCE.md" "$tmp/$name/klambda/"
    fi
    rm -rf "kernel/$v"
    mkdir -p kernel
    mv "$tmp/$name" "kernel/$v"
    rm -rf "$tmp"
    echo "fetched ShenOSKernel $v into kernel/$v"
done
