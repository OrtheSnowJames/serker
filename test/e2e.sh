#!/usr/bin/env bash

set -euo pipefail

PKG="madler/zlib"

# Resolve paths relative to this script so it can be run from anywhere.
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
SERKER_BIN="$REPO_DIR/serker"
INSTALL_ROOT="$HOME/.serk/install"
BUILD_DIR="$(mktemp -d "${TMPDIR:-/tmp}/serker-e2e.XXXXXX")"

# Track whether we managed to install the package so cleanup only trashes it
# when appropriate.
INSTALLED=0

cleanup() {
    echo
    echo "==> Cleaning up"
    if [ "$INSTALLED" -eq 1 ]; then
        "$SERKER_BIN" remove "$PKG" || true
    fi
    "$SERKER_BIN" clean || true
    rm -rf "$BUILD_DIR"
}
trap cleanup EXIT

fail() {
    echo "FAIL: $*" >&2
    exit 1
}

echo "==> Building serker"
( cd "$REPO_DIR" && go build -o serker . )

echo "==> Fetching $PKG"
"$SERKER_BIN" fetch "$PKG"
INSTALLED=1

echo "==> Verifying install"
[ -f "$INSTALL_ROOT/include/zlib.h" ] || fail "zlib.h was not installed"
ls "$INSTALL_ROOT"/lib/libz.* >/dev/null 2>&1 || fail "libz was not installed"

echo "==> Compiling C++ test program"
c++ -std=c++17 \
    -I"$INSTALL_ROOT/include" \
    "$SCRIPT_DIR/main.cpp" \
    -L"$INSTALL_ROOT/lib" -lz \
    -o "$BUILD_DIR/app"

echo "==> Running C++ test program"
OUTPUT="$(DYLD_LIBRARY_PATH="$INSTALL_ROOT/lib" LD_LIBRARY_PATH="$INSTALL_ROOT/lib" "$BUILD_DIR/app")"
echo "$OUTPUT"

echo "$OUTPUT" | grep -q "OK: roundtrip matches" || fail "C++ program did not report a successful roundtrip"

echo
echo "PASS: serker fetched $PKG and a C++ project linked against it successfully"
