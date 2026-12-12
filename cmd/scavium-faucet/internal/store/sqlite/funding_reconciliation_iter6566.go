package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/common"
)

var _ funding.DepositReconciliationReader6566 = (*Store)(nil)

// ReconcileFundingDeposit6566 uses ONE consistent SQLite read transaction for
// the owner authorization and the GLOBAL hash lookup. A campaign-scoped query
// is insufficient: it would falsely report not_credited for another owner,
// asset or campaign. The canonical hash is indexed as a global PRIMARY KEY.
func (s *Store) ReconcileFundingDeposit6566(ctx context.Context, owner common.Address, campaignID, asset string, txHash common.Hash, chainID int64) (funding.DepositReconciliation6566, error) {
	var result funding.DepositReconciliation6566
	if s == nil || s.db == nil || ctx == nil || chainID <= 0 {
		return result, errors.New("funding reconciliation store unavailable")
	}
	if owner == (common.Address{}) || strings.TrimSpace(campaignID) != campaignID || campaignID == "" || txHash == (common.Hash{}) || (asset != "erc20" && asset != "scv") {
		return result, funding.ErrInvalidDeposit
	}
	// When the last statement fails, Commit is never attempted. A successful
	// Commit is required before returning even a negative observation.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	// Verify the actual authoritative table still has the required GLOBAL
	// primary key. If a migrated/corrupted database silently lost that
	// invariant, even zero rows cannot justify saying "not_credited".
	if err := globalFundingKeyIntact6566(ctx, tx); err != nil {
		return result, err
	}
	var ownerRaw, tokenOwner, tokenID, source, kind string
	err = tx.QueryRowContext(ctx, `SELECT c.owner_address,t.owner_address,c.token_id,t.source,t.token_type FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id WHERE c.id=?`, campaignID).Scan(&ownerRaw, &tokenOwner, &tokenID, &source, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return result, domain.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	if !common.IsHexAddress(ownerRaw) || common.HexToAddress(ownerRaw) == (common.Address{}) {
		return result, funding.ErrDepositLedgerInconsistent6566
	}
	if common.HexToAddress(ownerRaw) != owner || source == "wallet_registration" && (!common.IsHexAddress(tokenOwner) || common.HexToAddress(tokenOwner) != owner) {
		return result, funding.ErrNotOwner
	}
	// The API is owner-scoped for wallet-registered ERC20 campaign funding.
	if tokenID == "" {
		return result, funding.ErrDepositLedgerInconsistent6566
	}
	if source != "wallet_registration" || kind != "erc20" {
		return result, domain.ErrNotFound
	}
	result = funding.DepositReconciliation6566{
		ChainID: strconv.FormatInt(chainID, 10), CampaignID: campaignID,
		TokenID: tokenID, OwnerAddress: owner.Hex(), Asset: asset,
		TxHash: strings.ToLower(txHash.Hex()), Status: "not_credited", CreditedAmountWei: "0",
	}
	// COLLATE NOCASE prevents a case-variant row (including an incorrectly
	// imported historical row) from being silently mistaken for absence. LIMIT
	// 2 detects conflicting case variants despite a case-sensitive PRIMARY KEY.
	rows, err := tx.QueryContext(ctx, `SELECT tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash FROM owner_campaign_funding_deposits_6562 WHERE tx_hash = ? COLLATE NOCASE LIMIT 2`, result.TxHash)
	if err != nil {
		return funding.DepositReconciliation6566{}, err
	}
	var hashRaw, rowCampaign, rowToken, rowAsset, amount, rowOwner, distributor, blockHash string
	var rowChain, blockNumber int64
	found := rows.Next()
	if found {
		err = rows.Scan(&hashRaw, &rowCampaign, &rowToken, &rowAsset, &amount, &rowOwner, &distributor, &rowChain, &blockNumber, &blockHash)
		if err == nil && rows.Next() {
			err = funding.ErrDepositLedgerInconsistent6566
		}
	}
	if err == nil {
		err = rows.Err()
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return funding.DepositReconciliation6566{}, err
	}
	if found {
		// All identity mismatches return the SAME uninformative conflict. A
		// cross-owner lookup never receives the foreign row's metadata.
		if !common.IsHexAddress(rowOwner) || common.HexToAddress(rowOwner) == (common.Address{}) {
			return funding.DepositReconciliation6566{}, funding.ErrDepositLedgerInconsistent6566
		}
		if rowCampaign != campaignID || rowToken != tokenID || rowAsset != asset || rowChain != chainID || common.HexToAddress(rowOwner) != owner {
			return funding.DepositReconciliation6566{}, funding.ErrDepositAttributionConflict6566
		}
		// A malformed same-context row is neither a trusted credit nor an
		// absent hash. Fail closed; do not query chain or recompute balances.
		n, parseErr := positiveDecimal6562(amount)
		if parseErr != nil || n.Sign() <= 0 || hashRaw != result.TxHash || !common.IsHexAddress(distributor) || common.HexToAddress(distributor) == (common.Address{}) || blockNumber < 0 || len(blockHash) != 66 || !strings.HasPrefix(blockHash, "0x") || !isHexHash6566(blockHash) || common.HexToHash(blockHash) == (common.Hash{}) {
			return funding.DepositReconciliation6566{}, funding.ErrDepositLedgerInconsistent6566
		}
		result.Status = "credited"
		result.CreditedAmountWei = n.String()
	}
	if err := tx.Commit(); err != nil {
		return funding.DepositReconciliation6566{}, fmt.Errorf("funding reconciliation read commit: %w", err)
	}
	return result, nil
}

func isHexHash6566(s string) bool {
	if len(s) != 66 || s[:2] != "0x" {
		return false
	}
	for _, ch := range s[2:] {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F') {
			return false
		}
	}
	return true
}

// The migration defines tx_hash TEXT PRIMARY KEY NOT NULL. Enforce that
// invariant inside the SAME read snapshot used for attribution. This does
// not rely on caller trust or a campaign-filtered COUNT(*).
func globalFundingKeyIntact6566(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, `PRAGMA table_info(owner_campaign_funding_deposits_6562)`)
	if err != nil {
		return err
	}
	var pkColumns int
	var validHashPK bool
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var defaultValue sql.NullString
		if err = rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			break
		}
		if pk > 0 {
			pkColumns++
			if name == "tx_hash" && strings.EqualFold(typ, "TEXT") && notNull == 1 && pk == 1 {
				validHashPK = true
			}
		}
	}
	if err == nil {
		err = rows.Err()
	}
	if closeErr := rows.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if !validHashPK || pkColumns != 1 {
		return funding.ErrDepositLedgerInconsistent6566
	}
	return nil
}
