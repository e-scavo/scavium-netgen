package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
)

// ownerCampaignLimit3920 rejects malformed pagination before a one-time wallet
// proof is consumed, rather than silently falling back to the default limit.
func ownerCampaignLimit3920(r *http.Request) (int, error) {
	values, exists := r.URL.Query()["limit"]
	if !exists {
		return 100, nil
	}
	if len(values) != 1 || values[0] == "" {
		return 0, fmt.Errorf("invalid campaign limit")
	}
	limit, err := strconv.Atoi(values[0])
	if err != nil || limit <= 0 || limit > maxAdminListLimit {
		return 0, fmt.Errorf("invalid campaign limit")
	}
	return limit, nil
}
