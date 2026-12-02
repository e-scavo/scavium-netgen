package httpapi

import (
	"errors"
	"net/http"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

// writeWalletRegistrationError5487 preserves the public rejection contract
// without exposing arbitrary store, RPC or filesystem errors to an anonymous
// wallet caller. Only known domain reasons may appear in error details.
func writeWalletRegistrationError5487(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, domain.ErrTokenRegistrationPending) {
		// Pending review is a durable business conflict, not a 503 outage.
		// Only this well-known code/reason is exposed, never the token ID or SQL.
		WriteError(w, r, http.StatusConflict, "token_registration_conflict", "token registration conflict", map[string]any{"reason": "token_registration_pending"})
		return
	}
	if errors.Is(err, faucet.ErrClaimRejected) || errors.Is(err, faucet.ErrWalletChallengeInvalid) {
		var details map[string]any
		var claim *faucet.ClaimError
		if errors.As(err, &claim) {
			switch claim.Reason {
			case "invalid_token_registration", "wallet_proof_incomplete", "reserved_token_id", "token_already_exists", "invalid_wallet_challenge", "invalid_wallet_signature", "wallet_signature_mismatch":
				details = map[string]any{"reason": claim.Reason}
			}
		}
		WriteError(w, r, http.StatusBadRequest, "token_registration_failed", "token registration failed", details)
		return
	}
	// An unexpected adapter failure is not a malformed wallet request.
	// Do not leak infrastructure errors or tell clients a persistent outage is 400.
	WriteError(w, r, http.StatusServiceUnavailable, "token_registration_unavailable", "token registration unavailable", nil)
}
