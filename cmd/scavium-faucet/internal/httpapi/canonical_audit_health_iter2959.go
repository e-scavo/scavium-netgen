package httpapi

import (
	"context"
	"net/http"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// CanonicalAuditHealthReader2959 is an optional read-only administrative
// capability. No public endpoint or payment mutation is introduced.
type CanonicalAuditHealthReader2959 interface {
	CanonicalAuditHealth2958(context.Context) (sqlite.CanonicalAuditHealth2958, error)
}

func handleAdminCanonicalAuditHealth2959(reader CanonicalAlertReader2952) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		healthReader, ok := reader.(CanonicalAuditHealthReader2959)
		if !ok || healthReader == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_audit_unavailable", "canonical audit unavailable", nil)
			return
		}
		health, err := healthReader.CanonicalAuditHealth2958(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_audit_unavailable", "canonical audit unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, health)
	}
}
