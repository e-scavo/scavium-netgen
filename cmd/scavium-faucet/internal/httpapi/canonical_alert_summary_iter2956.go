package httpapi

import (
	"context"
	"net/http"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// CanonicalAlertSummaryReader2956 is an optional read-only operational capability.
// The summary is historical observation state, not a finality assertion.
type CanonicalAlertSummaryReader2956 interface {
	CanonicalAlertSummary2956(context.Context) (sqlite.CanonicalAlertSummary2956, error)
}

func handleAdminCanonicalAlertSummary2956(reader CanonicalAlertReader2952) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		summaryReader, ok := reader.(CanonicalAlertSummaryReader2956)
		if !ok || summaryReader == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_alerts_unavailable", "canonical alerts unavailable", nil)
			return
		}
		summary, err := summaryReader.CanonicalAlertSummary2956(r.Context())
		if err != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_alerts_unavailable", "canonical alerts unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, summary)
	}
}
