#!/usr/bin/env bash
# Impl26/1722,1723,1725: resumable, snapshot-bound package acceptance.
# A PASS is valid only for an unchanged source tree and Go environment.
set -euo pipefail
cd "$(dirname "$0")/.."
: "${GOMODCACHE:?Set GOMODCACHE to an offline module cache}"
export GOPROXY="${GOPROXY:-off}" GOSUMDB="${GOSUMDB:-off}" GOTOOLCHAIN="${GOTOOLCHAIN:-local}"
MODE="${1:-normal}"
case "$MODE" in normal|race) ;; *) echo "usage: $0 [normal|race]" >&2; exit 2;; esac
OUT="${SCAVIUM_VERIFY_LOG_DIR:-/tmp/scavium-impl26-1722}"
mkdir -p "$OUT/$MODE"
# Iter1725: serialize runs sharing the same output. Without this lock, two
# processes can replace each other's package inventory, logs and PASS markers.
exec 8>"$OUT/acceptance.lock"
flock -n 8 || { echo "FAIL: package acceptance already running: $OUT" >&2; exit 1; }
PKGS="$OUT/packages.txt"
go list ./... > "$PKGS"
[[ -s "$PKGS" ]] || { echo "no Go packages discovered" >&2; exit 1; }
# Include Go sources, embedded assets, scripts and module metadata. The
# fingerprint is recalculated after EACH package and at the end, not just once
# at startup: otherwise a concurrent edit can create stale PASS markers.
snapshot() {
  local files packages environment
  files="$(find . -type f \( -name '*.go' -o -name 'go.mod' -o -name 'go.sum' -o -name '*.sql' -o -name '*.html' -o -name '*.js' -o -name '*.css' -o -name '*.json' -o -name '*.sh' -o -name '*.py' -o -name '*.yaml' -o -name '*.yml' -o -name '*.dart' -o -name '*.svg' -o -name '*.ts' -o -name '*.tsx' -o -name '*.jsx' -o -name '*.proto' -o -name '*.toml' -o -name '*.tmpl' \) -not -path './.git/*' -print0 | LC_ALL=C sort -z | xargs -0 -r sha256sum | sha256sum | cut -d ' ' -f1)"
  packages="$(sha256sum "$PKGS" | cut -d ' ' -f1)"
  environment="$(go version; go env GOOS GOARCH CGO_ENABLED GOMOD GOWORK GOMODCACHE GOPROXY GOTOOLCHAIN; printf '%s\n' "$MODE")"
  printf '%s\n%s\n%s\n' "$files" "$packages" "$environment" | sha256sum | cut -d ' ' -f1
}
RUN_FINGERPRINT="$(snapshot)"
[[ -n "$RUN_FINGERPRINT" ]] || { echo "cannot fingerprint sources" >&2; exit 1; }
# A previous complete PASS cannot survive an interrupted or failed run.
rm -f "$OUT/$MODE/acceptance.pass"
while IFS= read -r pkg; do
  [[ -n "$pkg" ]] || continue
  [[ "$(snapshot)" == "$RUN_FINGERPRINT" ]] || { echo "FAIL: sources or Go environment changed during acceptance" >&2; exit 1; }
  slug="${pkg//\//_}"
  log="$OUT/$MODE/$slug.log"
  marker="$OUT/$MODE/$slug.pass"
  if [[ -f "$marker" && "$(cat "$marker")" == "$RUN_FINGERPRINT" ]]; then
    printf 'SKIP verified %s\n' "$pkg"
    continue
  fi
  rm -f "$marker"
  printf 'RUN %s (%s)\n' "$pkg" "$MODE"
  args=(-count=1 -timeout=900s)
  if [[ "$MODE" == race ]]; then args+=(-race); fi
  if go test "${args[@]}" "$pkg" > "$log" 2>&1; then
    [[ "$(snapshot)" == "$RUN_FINGERPRINT" ]] || { echo "FAIL: sources or Go environment changed while testing $pkg" >&2; exit 1; }
    printf '%s\n' "$RUN_FINGERPRINT" > "$marker"
    printf 'PASS %s\n' "$pkg"
  else
    printf 'FAIL %s; log: %s\n' "$pkg" "$log" >&2
    tail -n 35 "$log" >&2
    exit 1
  fi
done < "$PKGS"
[[ "$(snapshot)" == "$RUN_FINGERPRINT" ]] || { echo "FAIL: sources or Go environment changed before final PASS" >&2; exit 1; }
printf '%s\n' "$RUN_FINGERPRINT" > "$OUT/$MODE/acceptance.pass"
printf 'PASS: all %s packages verified (%s)\n' "$(wc -l < "$PKGS")" "$MODE"
