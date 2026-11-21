# PhaseX impl26: iterations 1613-1616, registration HTTP contract

## Iter1613: review dispatch HTTP method and empty identifiers

The recognized `/api/v1/admin/token-registrations/{id}/review` route now returns 405 with `Allow: POST` for unsupported methods instead of 404. Empty identifiers and unrecognized routes continue returning 404. Regression: `TestAdminRegistrationReviewMethodAndRoute1613`.

## Iter1614: list method ordering

`handleAdminTokenRegistrations` rejects unsupported methods with 405 and `Allow: GET` before checking whether the optional TokenAdminService is present. A GET with no service continues to return 503. Regression: `TestAdminRegistrationListMethodPrecedesCapability1614`.

## Iter1615: review capability ordering

`handleAdminTokenRegistrationDispatch` validates route and method before checking optional service capability. This prevents 503 from obscuring invalid routes or methods. Regression: `TestAdminRegistrationReviewCapabilityOrdering1615`.

## Iter1616: historical regression monotonicity

Historical witness identity tests 1603/1607/1610 must tolerate later additional witness mappings. They now assert their original coverage floors rather than a frozen total, without weakening individual test-name assertions.

## Verification scope

`go test -count=1 ./cmd/scavium-faucet/internal/httpapi` PASS;
`go test -race -count=1 ./cmd/scavium-faucet/internal/httpapi` PASS;
Python witness identity tests 1603/1607/1610/1612 PASS.

These changes improve HTTP semantics and regression reliability. They do not certify live Wallet/EVM, multiprocess recovery, global race testing, or full PhaseX acceptance. Contract witness count remains 35/46, and historical functional estimate remains 82% (not measured certification).
