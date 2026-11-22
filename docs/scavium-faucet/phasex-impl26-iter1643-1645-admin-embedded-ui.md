# Impl26 iterations 1643–1645: embedded admin UI and PX2.3 evidence

## Reproducible defect (1643)

The frontend embeds `all:web`, whereas the operator HTML and JavaScript live in
`internal/frontend/admin`. Consequently `/admin/` was routed through the public
SPA fallback instead of serving the operator entry point. A new regression
initially failed against the existing code and passed after the fix.

The handler now embeds both trees, routes `/admin` and `/admin/` to the operator
entry, serves `/admin/admin.js` from the operator tree, and does not substitute
the public index for missing operator assets. `/admin/index.html` retains the
standard `http.FileServer` canonical redirect to `/admin/`.

## Evidence (1644–1645)

`TestAdmin1643NoSecretEditing` exercises the embedded operator HTML and JS and
checks that there are no obvious server-secret editing controls or endpoints.
`TestAdmin1644StaticDispatch` exercises both operator entry routes, the JS
asset, canonical redirect, and unknown asset handling. Both are mapped to
PX2.3 as **narrow offline witnesses**; this is not a browser security audit,
CSP review, or full PhaseX certification. Session-scoped bearer entry remains
an authentication mechanism, not a server configuration editor.

## Verification commands

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 ./cmd/scavium-faucet/internal/frontend
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -race -count=1 ./cmd/scavium-faucet/internal/frontend
python3 scripts/verify-impl26-iter1461-contract-evidence.py --output /tmp/impl26-1645-evidence.json
```

No live RPC, browser, funds or deployment was exercised.
