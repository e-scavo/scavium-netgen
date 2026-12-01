package admin

import "strings"

// adminReadResource5128 is the read-only counterpart of the explicit
// operator write allowlist. It must be reviewed whenever httpapi registers a
// new admin route: adding a handler must not automatically grant access to
// lower-privileged roles. The legacy /registrations alias is retained for
// callers of the exported permission predicate; it has no HTTP handler.
func adminReadResource5128(path string) bool {
	switch path {
	case "/api/v1/admin/dashboard", "/api/v1/admin/canonical-alerts",
		"/api/v1/admin/canonical-alerts/summary", "/api/v1/admin/canonical-audit/health",
		"/api/v1/admin/runtime", "/api/v1/admin/wallet", "/api/v1/admin/tokens",
		"/api/v1/admin/token-registrations", "/api/v1/admin/registrations",
		"/api/v1/admin/queue", "/api/v1/admin/metrics",
		"/api/v1/admin/metrics/prometheus", "/api/v1/admin/claims",
		"/api/v1/admin/faucet/mode", "/api/v1/admin/policy",
		"/api/v1/admin/blocklist", "/api/v1/admin/campaigns",
		"/api/v1/admin/campaigns/export.csv", "/api/v1/admin/invitations",
		"/api/v1/admin/allowlist", "/api/v1/admin/audit":
		return true
	}
	// Dynamic resources are limited to one canonical identifier and an
	// explicitly known read-only subresource where applicable.
	for _, prefix := range []string{
		"/api/v1/admin/tokens/", "/api/v1/admin/token-registrations/",
		"/api/v1/admin/queue/", "/api/v1/admin/claim/",
		"/api/v1/admin/campaigns/",
	} {
		if strings.HasPrefix(path, prefix) {
			suffix := strings.TrimPrefix(path, prefix)
			if validOperatorClaimID4698(suffix) {
				return true
			}
		}
	}
	return false
}
