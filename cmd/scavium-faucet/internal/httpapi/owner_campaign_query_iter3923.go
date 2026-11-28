package httpapi

import (
	"errors"
	"net/http"
)

// ownerCampaignProofQuery3923 rejects ambiguous identity and one-time proof
// parameters before wallet challenge consumption. URL.Query().Get silently
// selects the first occurrence, which can disagree with upstream validators.
func ownerCampaignProofQuery3923(r *http.Request) (owner, challenge, signature string, err error) {
	q := r.URL.Query()
	single := func(key string) (string, error) {
		values := q[key]
		if len(values) != 1 || values[0] == "" {
			return "", errors.New("invalid wallet campaign proof query")
		}
		return values[0], nil
	}
	if owner, err = single("owner_address"); err != nil {
		return
	}
	if challenge, err = single("wallet_challenge_id"); err != nil {
		return
	}
	signature, err = single("wallet_signature")
	return
}
