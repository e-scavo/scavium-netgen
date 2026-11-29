package httpapi

import (
	"errors"
	"net/http"
	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func writePolicyKeyError4260(w http.ResponseWriter, r *http.Request, err error) bool {
	if err == nil {
		return false
	}
	switch {
	case errors.Is(err, sqlite.ErrAdminPolicyRequestKeyConflict), errors.Is(err, sqlite.ErrAdminPolicyReplayStateConflict):
		WriteError(w, r, http.StatusConflict, "admin_policy_idempotency_conflict", "policy request conflicts with persisted result or current revision", nil)
	case errors.Is(err, admin.ErrAtomicAuditRequired):
		WriteError(w, r, http.StatusServiceUnavailable, "admin_idempotency_unavailable", "durable policy idempotency unavailable", nil)
	default:
		return false
	}
	return true
}
