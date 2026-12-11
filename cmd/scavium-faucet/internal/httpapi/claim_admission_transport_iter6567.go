package httpapi

import (
	"net/http"
	"strings"
)

// Browser metadata is a conservative VETO only. It cannot prove a native app.
// Missing/forged metadata never grants access: the service still requires the
// operator's opt-in and cryptographic verification plus atomic challenge use.
// Inspect key presence, including empty/null and duplicate header values.
func browserClaimRequest6567(r *http.Request) bool {
	for key := range r.Header {
		if strings.EqualFold(key, "Origin") || strings.HasPrefix(strings.ToLower(key), "sec-fetch-") {
			return true
		}
	}
	return false
}

// Closed vocabulary only: custom adapters cannot reflect arbitrary request text.
func claimAdmissionLogMode6567(mode string) string {
	switch mode {
	case "", "captcha":
		return "captcha"
	case "wallet_proof":
		return "wallet_proof"
	default:
		return "invalid"
	}
}
