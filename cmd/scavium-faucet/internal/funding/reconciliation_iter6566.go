package funding

import (
	"context"
	"errors"

	"github.com/ethereum/go-ethereum/common"
)

// ErrDepositAttributionConflict6566 deliberately carries no foreign owner,
// campaign, token or amount. Callers must never expose a conflicting row.
var ErrDepositAttributionConflict6566 = errors.New("funding deposit attribution conflict")

// ErrDepositLedgerInconsistent6566 is fail-closed: storage corruption cannot
// be represented as an absent deposit or as a successfully credited amount.
var ErrDepositLedgerInconsistent6566 = errors.New("funding deposit ledger inconsistent")

// DepositReconciliation6566 is an authoritative SQLite observation, not a
// confirmation of chain finality and not a reservation against later writes.
// Decimal quantities are strings to avoid floating-point interpretation.
type DepositReconciliation6566 struct {
	ChainID           string `json:"chain_id"`
	CampaignID        string `json:"campaign_id"`
	TokenID           string `json:"token_id"`
	OwnerAddress      string `json:"owner_address"`
	Asset             string `json:"asset"`
	TxHash            string `json:"tx_hash"`
	Status            string `json:"status"`
	CreditedAmountWei string `json:"credited_amount_wei"`
}

// DepositReconciliationReader6566 performs authorization and a *global* hash
// lookup in a single, read-only SQLite snapshot. It must never infer absence
// from a campaign-filtered query, an RPC response or a failed SQL read.
type DepositReconciliationReader6566 interface {
	ReconcileFundingDeposit6566(context.Context, common.Address, string, string, common.Hash, int64) (DepositReconciliation6566, error)
}

// ReconcileDeposit6566 intentionally has NO RPC, signer or wallet proof
// capability. HTTP authenticates and consumes its one-use challenge first;
// the SQLite reader then establishes a single authoritative snapshot.
func (p *Processor) ReconcileDeposit6566(ctx context.Context, owner common.Address, campaignID, asset string, txHash common.Hash) (DepositReconciliation6566, error) {
	if ctx == nil || p == nil || p.Repo == nil || p.ChainID <= 0 {
		return DepositReconciliation6566{}, errors.New("funding reconciliation unavailable")
	}
	if owner == (common.Address{}) || campaignID == "" || txHash == (common.Hash{}) || (asset != "erc20" && asset != "scv") {
		return DepositReconciliation6566{}, ErrInvalidDeposit
	}
	reader, ok := p.Repo.(DepositReconciliationReader6566)
	if !ok {
		return DepositReconciliation6566{}, errors.New("funding reconciliation reader unavailable")
	}
	return reader.ReconcileFundingDeposit6566(ctx, owner, campaignID, asset, txHash, p.ChainID)
}
