package httpapi

// Public claim details and request logs share an explicit, stable vocabulary.
// Reasons from external captcha and risk adapters are not a public API: they
// can contain arbitrary upstream errors, internal paths and configuration.
func publicClaimReason5491(reason string) string {
	switch reason {
	case "invalid_token", "invalid_amount", "invalid_wallet_challenge", "wallet_proof_incomplete",
		"invalid_wallet_signature", "wallet_signature_mismatch", "noncanonical_claim_identity",
		"idempotency_key_conflict", "invalid_invitation_code", "invalid_campaign",
		"campaign_budget_exceeded", "cooldown_active", "daily_budget_exceeded",
		"IP rate limit exceeded", "address rate limit exceeded", "fingerprint rate limit exceeded",
		"blocked by abuse policy", "claim rejected by risk engine",
		"faucet mode is paused", "faucet mode is disabled", "faucet mode is maintenance",
		"captcha failed", "daily budget exceeded":
		return reason
	default:
		return ""
	}
}
