package admin

import (
	"errors"
	"strings"
	"time"
)

// ValidateOwnerCampaignRequest3932 validates the public, deterministic campaign
// fields before consuming a one-use wallet proof. Authorization, token ownership,
// uniqueness and atomic writes remain exclusively enforced by the service/store.
func ValidateOwnerCampaignRequest3932(req CampaignRequest) error {
	// Iter4135: reject malformed optimistic versions before consuming a
	// one-use wallet challenge. SQLite remains the final CAS authority.
	if req.ExpectedUpdatedAt != "" {
		v := strings.TrimSpace(req.ExpectedUpdatedAt)
		if _, err := time.Parse(time.RFC3339Nano, v); err != nil {
			return errors.New("invalid expected campaign version")
		}
	}
	// Iter4147: reject malformed request keys before consuming wallet proof.
	if req.RequestKey != "" {
		if strings.TrimSpace(req.RequestKey) == "" || len(strings.TrimSpace(req.RequestKey)) > 128 {
			return errors.New("invalid campaign request key")
		}
	}
	_, err := campaignFromRequest(req, time.Now().UTC())
	return err
}
