package admin

import "time"

// ValidateOwnerCampaignRequest3932 validates the public, deterministic campaign
// fields before consuming a one-use wallet proof. Authorization, token ownership,
// uniqueness and atomic writes remain exclusively enforced by the service/store.
func ValidateOwnerCampaignRequest3932(req CampaignRequest) error {
	_, err := campaignFromRequest(req, time.Now().UTC())
	return err
}
