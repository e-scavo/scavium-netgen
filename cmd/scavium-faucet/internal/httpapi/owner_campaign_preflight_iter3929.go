package httpapi

import (
	"errors"
	"strings"
)

// ownerCampaignUpdateID3929 rejects contradictory resource identities before
// a one-use wallet challenge is consumed. The service retains the final check.
func ownerCampaignUpdateID3929(pathID, bodyID string) error {
	if strings.TrimSpace(pathID) == "" || strings.TrimSpace(pathID) != pathID {
		return errors.New("invalid campaign path id")
	}
	if bodyID != "" && bodyID != pathID {
		return errors.New("campaign id mismatch")
	}
	return nil
}
