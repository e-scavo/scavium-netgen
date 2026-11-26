package httpapi

import (
	"context"
	"net/http"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"strconv"
)

// CanonicalAlertReader2952 is a read-only operational capability. It cannot
// mutate a confirmed payment, acknowledge a discrepancy or trigger rebroadcast.
type CanonicalAlertReader2952 interface {
	ListCanonicalAlerts2940(context.Context, string, int) ([]sqlite.CanonicalAlert2940, error)
}

func handleAdminCanonicalAlerts2952(reader CanonicalAlertReader2952) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		if reader == nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_alerts_unavailable", "canonical alerts unavailable", nil)
			return
		}
		q := r.URL.Query()
		limit := 100
		if raw := q.Get("limit"); raw != "" {
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 || n > 500 {
				WriteError(w, r, http.StatusBadRequest, "invalid_limit", "limit must be 1..500", nil)
				return
			}
			limit = n
		}
		after := q.Get("after")
		if len(after) > 256 {
			WriteError(w, r, http.StatusBadRequest, "invalid_cursor", "cursor too long", nil)
			return
		}
		items, err := reader.ListCanonicalAlerts2940(r.Context(), after, limit)
		if err != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "canonical_alerts_unavailable", "canonical alerts unavailable", nil)
			return
		}
		if items == nil {
			items = []sqlite.CanonicalAlert2940{}
		}
		next := ""
		if len(items) == limit {
			next = items[len(items)-1].ClaimID
		}
		WriteJSON(w, http.StatusOK, struct {
			Items []sqlite.CanonicalAlert2940 `json:"items"`
			Next  string                      `json:"next,omitempty"`
		}{items, next})
	}
}
