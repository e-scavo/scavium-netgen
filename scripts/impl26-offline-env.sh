#!/usr/bin/env bash
# Source from a verifier. Never download a toolchain or dependencies.
export GOPROXY=off GOSUMDB=off
# Iter2240: resolve an already cached automatic toolchain before disabling selection.
# GOPROXY=off prevents downloads during this probe.
_impl26_root=$(GOTOOLCHAIN=auto go env GOROOT 2>/dev/null) || _impl26_root=''
if [[ -n $_impl26_root && -x $_impl26_root/bin/go ]]; then
  export PATH="$_impl26_root/bin:$PATH"
  hash -r
fi
unset _impl26_root
export GOTOOLCHAIN=local
if ! command -v go >/dev/null 2>&1; then
  echo 'Go >= 1.23.2 must be installed and on PATH' >&2
  return 1
fi
_impl26_version=$(go env GOVERSION) || return 1
if [[ ! $_impl26_version =~ ^go([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || ! (( 10#${BASH_REMATCH[1]} > 1 || (10#${BASH_REMATCH[1]} == 1 && (10#${BASH_REMATCH[2]} > 23 || (10#${BASH_REMATCH[2]} == 23 && 10#${BASH_REMATCH[3]} >= 2))) )); then
  echo "Go >= 1.23.2 required; found $_impl26_version. Select the installed toolchain via PATH." >&2
  return 1
fi
if [[ -z ${GOMODCACHE:-} ]]; then
  GOMODCACHE=$(go env GOMODCACHE) || return 1
fi
export GOMODCACHE
if [[ ! -d $GOMODCACHE ]]; then
  echo "Offline module cache not found: $GOMODCACHE" >&2
  return 1
fi
unset _impl26_version
