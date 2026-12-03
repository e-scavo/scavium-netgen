package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A v2 disable receipt snapshots the post-commit campaign. The earlier v1
// schema contained only {"status":"disabled"}; it remains readable for
// backward compatibility, with its existing enabled/version replay guard.
type ownerCampaignDisableReceipt5858 struct {
	Status   string           `json:"status"`
	Campaign *domain.Campaign `json:"campaign,omitempty"`
}

func ownerCampaignDisableReceiptNew5858(ctx context.Context, tx *sql.Tx, owner common.Address, id string) (string, error) {
	campaign, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at FROM campaigns WHERE id=? AND lower(owner_address)=lower(?)`, id, owner.Hex()))
	if err != nil {
		return "", err
	}
	if campaign.Enabled || campaign.OwnerAddress != owner || campaign.ID != id {
		return "", ErrCampaignDisableReplayStale4431
	}
	result, err := json.Marshal(ownerCampaignDisableReceipt5858{Status: "disabled", Campaign: &campaign})
	return string(result), err
}

func ownerCampaignDisableReceiptValid5858(ctx context.Context, tx *sql.Tx, owner common.Address, id, result string) (bool, error) {
	// Historical receipts are immutable, and must not be retroactively rewritten
	// or rejected merely because the new serializer includes a full snapshot.
	if result == `{"status":"disabled"}` {
		return true, nil
	}
	var receipt ownerCampaignDisableReceipt5858
	if err := json.Unmarshal([]byte(result), &receipt); err != nil {
		return false, err
	}
	if receipt.Status != "disabled" || receipt.Campaign == nil || receipt.Campaign.ID != id || receipt.Campaign.OwnerAddress != owner || receipt.Campaign.Enabled {
		return false, errors.New("invalid persisted campaign disable result")
	}
	current, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id,name,token_id,scope,budget_wei,enabled,starts_at,ends_at,owner_address,created_at,updated_at FROM campaigns WHERE id=? AND lower(owner_address)=lower(?)`, id, owner.Hex()))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return ownerCampaignReceiptStateEqual5849(current, *receipt.Campaign), nil
}
