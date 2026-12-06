package httpapi

import (
	"net/http"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// handleAdminWhoAmI6519 identifies only the role already authenticated by the
// normal bearer middleware. It deliberately does not expose a credential,
// token fingerprint, server environment, or inferred mutation permissions.
// This read-only endpoint allows operator-side role acceptance without
// executing a retry, cancellation or any other administrative write.
func handleAdminWhoAmI6519(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		return
	}
	role, ok := admin.RoleFromContext(r.Context())
	if !ok || (role != admin.RoleAdmin && role != admin.RoleOperator && role != admin.RoleViewer) {
		WriteError(w, r, http.StatusForbidden, "forbidden", "authenticated role unavailable", nil)
		return
	}
	WriteJSON(w, http.StatusOK, struct {
		Role admin.Role `json:"role"`
	}{Role: role})
}
