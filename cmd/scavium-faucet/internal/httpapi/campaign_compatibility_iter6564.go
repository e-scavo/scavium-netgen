package httpapi

import (
	"context"
	"errors"
	"net/http"
	"regexp"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

var compatID6564 = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,95}$`)

func handlePublicCampaignCompatibility6564(read faucet.ReadService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			WriteError(w, r, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
			return
		}
		query := r.URL.Query()
		tokens, campaigns := query["token_id"], query["campaign_id"]
		if len(tokens) != 1 || len(campaigns) != 1 || !compatID6564.MatchString(tokens[0]) || !compatID6564.MatchString(campaigns[0]) {
			WriteError(w, r, http.StatusBadRequest, "invalid_campaign_pair", "invalid campaign pair", nil)
			return
		}
		lookup, ok := read.(interface {
			PublicCampaignCompatibility6564(context.Context, string, string) (faucet.PublicCampaignCompatibility6564, error)
		})
		if !ok {
			WriteError(w, r, http.StatusServiceUnavailable, "campaign_compatibility_unavailable", "campaign compatibility unavailable", nil)
			return
		}
		result, err := lookup.PublicCampaignCompatibility6564(r.Context(), tokens[0], campaigns[0])
		if errors.Is(err, domain.ErrNotFound) {
			WriteError(w, r, http.StatusNotFound, "campaign_pair_not_found", "campaign pair not found", nil)
			return
		}
		if err != nil {
			WriteError(w, r, http.StatusServiceUnavailable, "campaign_compatibility_unavailable", "campaign compatibility unavailable", nil)
			return
		}
		WriteJSON(w, http.StatusOK, result)
	}
}
