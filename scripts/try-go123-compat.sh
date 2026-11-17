#!/usr/bin/env bash
set -Eeuo pipefail
# Non-destructive Go 1.23.2 compatibility experiment for impl26/iter904.
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${1:-$ROOT/go123-compat-results}"
mkdir -p "$OUT"
OUT="$(cd "$OUT" && pwd)"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/repo"
# Preserve tracked and untracked source; omit VCS and transient outputs.
tar -C "$ROOT" --exclude='./.git' --exclude='./go123-compat-results' --exclude='./vendor' -cf - . | tar -C "$TMP/repo" -xf -
cd "$TMP/repo"
{
 echo '=== BASELINE ==='; go version; head -5 go.mod
 echo '=== CANDIDATE: go-ethereum 1.15.11, x/sys 0.35.0 ==='
 go get github.com/ethereum/go-ethereum@v1.15.11 golang.org/x/sys@v0.35.0
 go mod tidy
 go mod edit -go=1.23.2
 echo '=== DEPENDENCY GO REQUIREMENTS (Go 1.24 toolchain) ==='
 go list -m -f '{{if and .GoVersion (not .Main)}}{{.Path}} {{.Version}} go={{.GoVersion}}{{end}}' all | awk '$0 ~ /go=1\.(2[4-9]|[3-9][0-9])/' || true
 echo '=== GO 1.23.2 VERSION ==='
 GOTOOLCHAIN=go1.23.2 go version
 echo '=== GO 1.23.2 TESTS ==='
 GOTOOLCHAIN=go1.23.2 go test -mod=mod -count=1 ./... -timeout 300s
 echo '=== GO 1.23.2 VET ==='
 GOTOOLCHAIN=go1.23.2 go vet -mod=mod ./...
 echo '=== FINAL MOD ==='; head -8 go.mod
} > "$OUT/compat-run.log" 2>&1 || { echo "FAILED: inspect $OUT/compat-run.log"; tail -50 "$OUT/compat-run.log"; exit 1; }
cp go.mod "$OUT/go.mod.candidate"
cp go.sum "$OUT/go.sum.candidate"
echo "PASS: inspect $OUT/compat-run.log and candidate module files. Original project unchanged."
