package domain

import (
	"errors"
	"time"
)

// Discovery token intentionally excludes owner identity and private balances.
// enabled in the old /tokens endpoint is a payout policy, not publication.
type CatalogToken6569 struct {
	ID                  string `json:"id"`
	Symbol              string `json:"symbol"`
	Name                string `json:"name"`
	Type                string `json:"type"`
	Address             string `json:"address,omitempty"`
	Decimals            int    `json:"decimals"`
	AmountWei           string `json:"amount_wei"`
	Published           bool   `json:"published"`
	CurationStatus      string `json:"curation_status"`
	DistributionEnabled bool   `json:"distribution_enabled"`
	Description         string `json:"description,omitempty"`
	Website             string `json:"website,omitempty"`
	UpdatedAt           string `json:"updated_at,omitempty"`
}

type OwnerRegistration6569 struct {
	TokenType      string `json:"token_type"`
	Decimals       int    `json:"decimals"`
	AmountWei      string `json:"amount_wei"`
	DailyBudgetWei string `json:"daily_budget_wei"`
	ID             string `json:"id"`
	TokenID        string `json:"token_id"`
	Symbol         string `json:"symbol"`
	Name           string `json:"name"`
	Address        string `json:"address"`
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
}

type CatalogCampaign6569 struct {
	ID                    string     `json:"id"`
	TokenID               string     `json:"token_id"`
	Name                  string     `json:"name"`
	AmountWei             string     `json:"amount_wei"`
	PublicEligibleNow     bool       `json:"public_eligible_now"`
	Reason                string     `json:"reason"`
	LiveAdmissionRequired bool       `json:"live_admission_required"`
	StartsAt              *time.Time `json:"starts_at,omitempty"`
	EndsAt                *time.Time `json:"ends_at,omitempty"`
}

type OwnerClaim6569 struct {
	ID         string `json:"claim_id"`
	CampaignID string `json:"campaign_id"`
	TokenID    string `json:"token_id"`
	Address    string `json:"address"`
	AmountWei  string `json:"amount_wei"`
	Status     string `json:"status"`
	TxHash     string `json:"tx_hash,omitempty"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type OwnerInvitation6569 struct {
	Code      string `json:"code"`
	MaxUses   int    `json:"max_uses"`
	Uses      int    `json:"uses"`
	Enabled   bool   `json:"enabled"`
	UpdatedAt string `json:"updated_at"`
}

type OwnerAllowlist6569 struct {
	Address   string `json:"address"`
	Note      string `json:"note"`
	CreatedAt string `json:"created_at"`
}

type OwnerResourceRequest6569 struct {
	// Kind/Target are set only from the validated route, not client JSON.
	Kind        string  `json:"-"`
	Target      string  `json:"-"`
	Action      string  `json:"action"`
	RequestKey  string  `json:"request_key"`
	Description *string `json:"description,omitempty"`
	Website     *string `json:"website,omitempty"`
	Published   *bool   `json:"published,omitempty"`
	Code        string  `json:"code,omitempty"`
	MaxUses     int     `json:"max_uses,omitempty"`
	Address     string  `json:"address,omitempty"`
	Note        string  `json:"note,omitempty"`
}

var ErrOwnerResourceInvalid6569 = errors.New("invalid owner resource request")
var ErrOwnerResourceConflict6569 = errors.New("owner resource conflict")
