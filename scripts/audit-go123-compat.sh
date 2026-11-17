#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${1:-$ROOT/go123-compat-report.txt}"
cd "$ROOT"
{
  echo '=== Go toolchain ==='
  go version
  echo '=== Main module ==='
  sed -n '1,12p' go.mod
  echo '=== Dependencies requiring Go > 1.23 ==='
  go list -m -json all | awk '
    /^\{/ {path=""; version=""; gov=""}
    /"Path":/ {gsub(/[",]/,"",$2); path=$2}
    /"Version":/ {gsub(/[",]/,"",$2); version=$2}
    /"GoVersion":/ {gsub(/[",]/,"",$2); gov=$2}
    /^\}/ {split(gov,v,"."); if ((v[1]+0)>1 || ((v[1]+0)==1 && (v[2]+0)>23)) print path,version,"go="gov}
  '
  echo '=== Source-level vet (current toolchain) ==='
  go vet ./...
  echo '=== Tests (current toolchain) ==='
  go test -count=1 ./... -timeout 300s
} > "$OUT" 2>&1 || { echo "Audit incomplete; inspect $OUT"; exit 1; }
echo "Report: $OUT"
