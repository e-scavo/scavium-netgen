package admin

import "strings"

// adminKnownResource5305 is an explicit inventory of the routes registered
// by httpapi. The privileged role must not acquire access to a new endpoint
// simply because a handler was mounted below /api/v1/admin/.
// This is an authorization boundary, not a replacement for handler routing:
// handlers still validate verbs, payloads and object-level authority.
func adminKnownResource5305(path string) bool {
	// Registered static routes plus the historical /registrations predicate
	// alias, retained for compatibility (the router does not serve the alias).
	switch path {
	case "/api/v1/admin/whoami", "/api/v1/admin/dashboard", "/api/v1/admin/canonical-alerts",
		"/api/v1/admin/canonical-alerts/summary", "/api/v1/admin/canonical-audit/health",
		"/api/v1/admin/runtime", "/api/v1/admin/wallet", "/api/v1/admin/tokens",
		"/api/v1/admin/token-registrations", "/api/v1/admin/registrations", "/api/v1/admin/queue",
		"/api/v1/admin/verified-revocation", "/api/v1/admin/publication",
		"/api/v1/admin/metrics", "/api/v1/admin/metrics/prometheus",
		"/api/v1/admin/claims", "/api/v1/admin/faucet/mode",
		"/api/v1/admin/policy", "/api/v1/admin/blocklist",
		"/api/v1/admin/campaigns", "/api/v1/admin/campaigns/export.csv",
		"/api/v1/admin/invitations", "/api/v1/admin/allowlist", "/api/v1/admin/audit":
		return true
	}
	if strings.HasPrefix(path, "/api/v1/admin/owner-lifecycle/") {
		parts := strings.Split(strings.TrimPrefix(path, "/api/v1/admin/owner-lifecycle/"), "/")
		return len(parts) == 2 && (parts[0] == "token" || parts[0] == "campaign") && validOperatorClaimID4698(parts[1])
	}
	// Single administrative resources and their enumerated actions.
	for _, resource := range []struct {
		prefix  string
		actions []string
	}{
		{"/api/v1/admin/tokens/", []string{"disable", "enable-verified"}},
		{"/api/v1/admin/token-registrations/", []string{"review"}},
		{"/api/v1/admin/campaigns/", []string{"disable", "enable-verified"}},
		{"/api/v1/admin/claim/", []string{"retry", "cancel"}},
	} {
		if !strings.HasPrefix(path, resource.prefix) {
			continue
		}
		tail := strings.TrimPrefix(path, resource.prefix)
		parts := strings.Split(tail, "/")
		if len(parts) == 1 {
			return validOperatorClaimID4698(parts[0])
		}
		if len(parts) != 2 || !validOperatorClaimID4698(parts[0]) {
			return false
		}
		for _, action := range resource.actions {
			if parts[1] == action {
				return true
			}
		}
		return false
	}
	// Legacy queue controls are registered without a claim identifier in the URL.
	return path == "/api/v1/admin/queue/retry" || path == "/api/v1/admin/queue/cancel"
}

// containsAdminControl5306 rejects bytes with divergent HTTP path semantics.
func containsAdminControl5306(path string) bool {
	for i := 0; i < len(path); i++ {
		if path[i] < 0x20 || path[i] == 0x7f {
			return true
		}
	}
	return false
}
