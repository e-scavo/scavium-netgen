# Implementation 26 / iteration 1034 — campaign schedule writes

## Productive changes

- Shared schedule validation for `CreateCampaign`, `CreateCampaignWithAudit`, `UpdateCampaign`, `UpdateCampaignWithAudit`.
- Reject inverted windows for all campaign writes, including disabled archival records.
- Reject already expired enabled campaigns in all four creation/update paths.
- `SetCampaignEnabled` additionally checks stored end/start window atomically in its SQL UPDATE before enabling.
- Disabled expired campaigns remain valid archival records; valid future windows remain supported.

## Validation

- New regression `TestCampaignScheduleWrites1034`, compatibility regression for enabling native campaigns, verified-token activation guards and campaign budget preflight: PASS (3 repetitions).
- `internal/chain`, `internal/faucet`, `internal/httpapi`: PASS.
- Full SQLite suite attempted but exceeded execution window; NOT certified. Global suite NOT certified.

## Remaining

- More complete X.7 authority transition matrix and activation-time policy enforcement.
- Multiprocess worker recovery/fencing/finality and end-to-end X.1–X.7 acceptance.
- No real EVM network transactions in this iteration.
