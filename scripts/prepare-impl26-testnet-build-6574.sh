#!/usr/bin/env bash
# RC4 preparation only: build a sealed candidate staging set; no install or
# distribution. The manifest digest identifies the verified delta, not a Git commit.
set -euo pipefail
cd "$(dirname "$0")/.."
[[ $# -eq 1 ]] || { echo "Usage: $0 NEW_OUTPUT_DIRECTORY" >&2; exit 2; }
out=$(realpath -m "$1")
[[ ! -e "$out" ]] || { echo 'Output already exists; choose a fresh directory' >&2; exit 2; }
# The ZIP is not a Git checkout. Do not invent a commit or change go.mod/go.sum.
export GOTOOLCHAIN=${GOTOOLCHAIN:-local} PYTHONDONTWRITEBYTECODE=1
python3 scripts/impl26/verify_impl26_delivery_6574.py --check-cut-6574
seal=$(sha256sum docs/scavium-faucet/SCAVIUM_Faucet_Impl26_SHA256_Corte6574.txt | awk '{print $1}')
build_date=${BUILD_DATE_UTC:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}
[[ "$build_date" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$ ]] || { echo 'Invalid BUILD_DATE_UTC' >&2; exit 2; }
parent=$(dirname "$out")
mkdir -p "$parent"
tmp=$(mktemp -d "$parent/.scavium-6574-build.XXXXXXXX")
trap 'rm -rf -- "$tmp"' EXIT
pkg=scavium-netgen/cmd/scavium-faucet/internal/version
flags="-X $pkg.Version=impl26-6574-testnet-candidate -X $pkg.Commit=manifest-sha256:$seal -X $pkg.BuildDate=$build_date"
cmds=(scavium-netgen wallet-new wallet-balance tx-send tx-receipt faucet-send scavium-net-inspect scavium-faucet scavium-stress-test)
maintenance=(accounting-reconcile abuse-ip-normalize approver-rollover recovery-inspect sending-quarantine rpc-rehearsal sqlite-upgrade-rehearsal staging-acceptance)
for cmd in "${cmds[@]}"; do
    echo "BUILD $cmd"
    go build -mod=readonly -trimpath -buildvcs=false -ldflags "$flags" -o "$tmp/$cmd" "./cmd/$cmd"
done
for cmd in "${maintenance[@]}"; do
    echo "BUILD $cmd"
    go build -mod=readonly -trimpath -buildvcs=false -ldflags "$flags" -o "$tmp/$cmd" "./cmd/scavium-faucet/maintenance/$cmd"
done
{
    echo 'status=PREPARED_NOT_EXTERNAL_RC'
    echo 'cut=6574'
    echo 'contract=6572 r2'
    echo "delivery_manifest_sha256=$seal"
    echo "build_date_utc=$build_date"
    go version
    go env GOOS GOARCH CGO_ENABLED
    echo 'source_identity=operator 6573 base plus verified 6574 delta; not a git commit'
    echo 'external_release_requires=RC0-RC4 and operator acta'
} >"$tmp/BUILD-INFO.txt"
(
    cd "$tmp"
    sha256sum "${cmds[@]}" "${maintenance[@]}" BUILD-INFO.txt >SHA256SUMS
    sha256sum -c SHA256SUMS
)
# Same-parent rename; no overwrite of an existing release.
[[ ! -e "$out" ]]
mv -T --no-clobber "$tmp" "$out"
[[ ! -e "$tmp" && -f "$out/SHA256SUMS" ]]
echo "PASS prepared 17 binaries and manifest; NOT external RC: $out"
