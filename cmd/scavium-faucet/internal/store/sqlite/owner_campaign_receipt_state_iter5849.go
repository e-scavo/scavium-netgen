package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable receipt describes the ORIGINAL committed state, not permission to
// return the old success body after arbitrary changes to a campaign. Ordinary
// owner writers advance updated_at, but historical code, manual recovery and
// corrupted rows may change fields without advancing that version. A replay
// therefore verifies the entire persisted state under the SAME transaction.
func ownerCampaignReceiptStateCurrent5849(ctx context.Context, tx *sql.Tx, owner common.Address, receipt domain.Campaign) (bool, error) {
	current, err := scanCampaign(tx.QueryRowContext(ctx, `SELECT id, name, token_id, scope, budget_wei, enabled, starts_at, ends_at, owner_address, created_at, updated_at FROM campaigns WHERE id=? AND lower(owner_address)=lower(?)`, receipt.ID, owner.Hex()))
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !ownerCampaignReceiptStateEqual5849(current, receipt) {
		return false, nil
	}
	var tokenEnabled int
	err = tx.QueryRowContext(ctx, `SELECT enabled FROM faucet_tokens WHERE id=? AND lower(owner_address)=lower(?)`, current.TokenID, owner.Hex()).Scan(&tokenEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if tokenEnabled != 1 {
		return false, nil
	}
	// Iter5860: an ordinary enable receipt is no longer an authorization
	// after an independently verified on-chain registration appears. Fresh
	// ordinary creates/updates are fenced by the same verified-token policy.
	if receipt.Enabled {
		var verified int
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM token_registrations WHERE token_id=? AND status='approved' AND reason IN ('verified_owner_onchain','verified_role_onchain'))`, current.TokenID).Scan(&verified)
		if err != nil {
			return false, err
		}
		if verified != 0 {
			return false, nil
		}
	}
	return true, nil
}

func ownerCampaignReceiptStateEqual5849(a, b domain.Campaign) bool {
	return a.ID == b.ID && a.Name == b.Name && a.TokenID == b.TokenID &&
		a.Scope == b.Scope && a.Enabled == b.Enabled && a.OwnerAddress == b.OwnerAddress &&
		a.CreatedAt.Equal(b.CreatedAt) && a.UpdatedAt.Equal(b.UpdatedAt) &&
		ownerCampaignReceiptBudgetEqual5849(a.BudgetWei, b.BudgetWei) &&
		ownerCampaignReceiptTimeEqual5849(a.StartsAt, b.StartsAt) &&
		ownerCampaignReceiptTimeEqual5849(a.EndsAt, b.EndsAt)
}

func ownerCampaignReceiptBudgetEqual5849(a, b *big.Int) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Cmp(b) == 0
}
func ownerCampaignReceiptTimeEqual5849(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
