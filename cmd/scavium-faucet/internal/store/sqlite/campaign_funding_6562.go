package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

var _ funding.Repository = (*Store)(nil)

func positiveDecimal6562(s string) (*big.Int, error) {
	if s == "" || len(s) > 78 || (len(s) > 1 && s[0] == '0') {
		return nil, fmt.Errorf("invalid balance decimal")
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return nil, fmt.Errorf("invalid balance decimal")
		}
	}
	x, ok := new(big.Int).SetString(s, 10)
	if !ok || x.Sign() < 0 || x.BitLen() > 256 {
		return nil, fmt.Errorf("balance exceeds uint256")
	}
	return x, nil
}
func plus6562(a, b *big.Int) *big.Int { return new(big.Int).Add(a, b) }
func minusClamp6562(a, b *big.Int) *big.Int {
	v := new(big.Int).Sub(a, b)
	if v.Sign() < 0 {
		return new(big.Int)
	}
	return v
}
func fundAssetSum6562(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, campaignID, asset string) (*big.Int, error) {
	rows, err := q.QueryContext(ctx, `SELECT amount_wei FROM owner_campaign_funding_deposits_6562 WHERE campaign_id=? AND asset=?`, campaignID, asset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	total := new(big.Int)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		x, err := positiveDecimal6562(v)
		if err != nil {
			return nil, err
		}
		total.Add(total, x)
		if total.BitLen() > 256 {
			return nil, fmt.Errorf("funding aggregate exceeds uint256")
		}
	}
	return total, rows.Err()
}

func (s *Store) FundingCampaign(ctx context.Context, owner common.Address, id string) (funding.CampaignIdentity, error) {
	if s == nil || s.db == nil || ctx == nil || owner == (common.Address{}) || id == "" || id != strings.TrimSpace(id) {
		return funding.CampaignIdentity{}, funding.ErrNotOwner
	}
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		return funding.CampaignIdentity{}, e
	}
	defer tx.Rollback()
	c, e := fundingCampaignIdentity6569(ctx, tx, owner, id)
	if e != nil {
		return c, e
	}
	var n int
	if e = tx.QueryRowContext(ctx, "SELECT CASE WHEN "+lifecycleManagedSQL6572("?")+" THEN 1 ELSE 0 END", c.TokenID, c.TokenID).Scan(&n); e != nil {
		return funding.CampaignIdentity{}, e
	}
	// The historical processor may read credits but never issues positive
	// instructions for managed resources, even when the new adapter is absent.
	if n != 0 {
		c.TokenEnabled = false
	}
	return c, nil
}
func fundingCampaignIdentity6569(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, owner common.Address, id string) (funding.CampaignIdentity, error) {
	var c funding.CampaignIdentity
	var ownerAddr, tokenOwner, contract, kind, source, per, budget string
	var enabled, tokenEnabled int
	err := q.QueryRowContext(ctx, `SELECT c.id,c.token_id,c.owner_address,t.owner_address,t.token_address,t.token_type,t.source,t.amount_wei,c.budget_wei,c.enabled,t.enabled FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id WHERE c.id=?`, id).Scan(&c.CampaignID, &c.TokenID, &ownerAddr, &tokenOwner, &contract, &kind, &source, &per, &budget, &enabled, &tokenEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return c, domain.ErrNotFound
	}
	if err != nil {
		return c, err
	}
	if !common.IsHexAddress(ownerAddr) || common.HexToAddress(ownerAddr) != owner || source == "wallet_registration" && (!common.IsHexAddress(tokenOwner) || common.HexToAddress(tokenOwner) != owner) {
		return funding.CampaignIdentity{}, funding.ErrNotOwner
	}
	if !common.IsHexAddress(contract) {
		return c, fmt.Errorf("invalid token contract")
	}
	c.Owner = owner
	c.TokenContract = common.HexToAddress(contract)
	c.TokenType = kind
	c.TokenSource = source
	c.Enabled = enabled == 1
	c.TokenEnabled = tokenEnabled == 1
	c.PerClaimWei, err = positiveDecimal6562(per)
	if err != nil || c.PerClaimWei.Sign() <= 0 {
		return c, fmt.Errorf("invalid funded token per-claim amount: %w", err)
	}
	if budget == "" {
		c.BudgetWei = new(big.Int)
	} else {
		c.BudgetWei, err = positiveDecimal6562(budget)
		if err != nil {
			return c, err
		}
	}
	return c, nil
}

func (s *Store) FundingSnapshot(ctx context.Context, owner common.Address, id string) (funding.Snapshot, error) {
	if s == nil || s.db == nil || ctx == nil || owner == (common.Address{}) || id == "" || id != strings.TrimSpace(id) {
		return funding.Snapshot{}, funding.ErrNotOwner
	}
	// Authorization and balances must belong to the same snapshot.
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return funding.Snapshot{}, err
	}
	defer tx.Rollback()
	snap, err := fundingSnapshotTx6572(ctx, tx, owner, id)
	if err != nil {
		return snap, err
	}
	return snap, tx.Commit()
}

// The existing ledger calculation can also run inside the managed business
// writer; a separate reader snapshot cannot authorize a concurrent mutation.
func fundingSnapshotTx6572(ctx context.Context, tx *sql.Tx, owner common.Address, id string) (funding.Snapshot, error) {
	ident, err := fundingCampaignIdentity6569(ctx, tx, owner, id)
	if err != nil {
		return funding.Snapshot{}, err
	}
	snap := funding.Snapshot{CampaignID: id, TokenID: ident.TokenID, Enabled: ident.Enabled, BudgetWei: ident.BudgetWei.String(), PerClaimWei: ident.PerClaimWei.String(), Status: "unfunded", AffordableClaims: "0", Solvent: false}
	credits, err := fundAssetSum6562(ctx, tx, id, "erc20")
	if err != nil {
		return snap, err
	}
	gasCredits, err := fundAssetSum6562(ctx, tx, id, "scv")
	if err != nil {
		return snap, err
	}
	tokenSpent, tokenPending, gasSpent, gasPending := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
	rows, err := tx.QueryContext(ctx, `SELECT r.status,f.reserved_token_wei,f.reserved_gas_wei,f.gas_spent_wei,f.gas_settled FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id WHERE f.campaign_id=?`, id)
	if err != nil {
		return snap, err
	}
	for rows.Next() {
		var status, tRaw, gRaw, spentRaw string
		var settled int
		if err := rows.Scan(&status, &tRaw, &gRaw, &spentRaw, &settled); err != nil {
			rows.Close()
			return snap, err
		}
		t, e := positiveDecimal6562(tRaw)
		if e != nil {
			rows.Close()
			return snap, e
		}
		g, e := positiveDecimal6562(gRaw)
		if e != nil {
			rows.Close()
			return snap, e
		}
		spent, e := positiveDecimal6562(spentRaw)
		if e != nil {
			rows.Close()
			return snap, e
		}
		if settled != 0 && settled != 1 {
			rows.Close()
			return snap, fmt.Errorf("invalid funding settlement")
		}
		if settled == 1 {
			gasSpent.Add(gasSpent, spent)
		} else if status != "failed" && status != "rejected" {
			gasPending.Add(gasPending, g)
		}
		switch status {
		case "confirmed":
			tokenSpent.Add(tokenSpent, t)
			snap.ClaimCountConfirmed++
		case "failed", "rejected":
		default:
			tokenPending.Add(tokenPending, t)
			snap.ClaimCountPending++
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return snap, err
	}
	rows.Close()
	var last sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT MAX(credited_at) FROM owner_campaign_funding_deposits_6562 WHERE campaign_id=?`, id).Scan(&last); err != nil {
		return snap, err
	}
	if last.Valid {
		when, e := parseTime(last.String)
		if e != nil {
			return snap, e
		}
		snap.LatestDepositAt = &when
	}
	snap.TokenCreditedWei = credits.String()
	snap.GasCreditedWei = gasCredits.String()
	snap.TokenSpentWei = tokenSpent.String()
	snap.TokenPendingWei = tokenPending.String()
	snap.GasSpentWei = gasSpent.String()
	snap.GasPendingWei = gasPending.String()
	snap.TokenAvailableWei = minusClamp6562(credits, plus6562(tokenSpent, tokenPending)).String()
	snap.GasAvailableWei = minusClamp6562(gasCredits, plus6562(gasSpent, gasPending)).String()
	if credits.Cmp(plus6562(tokenSpent, tokenPending)) < 0 || gasCredits.Cmp(plus6562(gasSpent, gasPending)) < 0 {
		snap.Status = "underfunded"
	} else if credits.Sign() > 0 && gasCredits.Sign() > 0 {
		snap.Status = "credited_unverified_balance"
	}
	return snap, nil
}

// CreditVerifiedFunding consumes the owner's challenge in the SAME transaction
// that records an independently verified canonical receipt.
func (s *Store) CreditVerifiedFunding(ctx context.Context, owner common.Address, challengeID, signature string, e funding.Evidence) error {
	if e.Owner != owner || e.CampaignID == "" || e.TokenID == "" || e.TxHash == (common.Hash{}) || e.BlockHash == (common.Hash{}) || e.Amount == nil || e.Amount.Sign() <= 0 || e.Amount.BitLen() > 256 || (e.Asset != "erc20" && e.Asset != "scv") || e.ChainID <= 0 {
		return funding.ErrInvalidDeposit
	}
	return s.RunOwnerCampaignWalletMutation(ctx, owner, challengeID, signature, func(inner context.Context) error {
		tx, own, err := s.ownerCampaignTx5801(inner)
		if err != nil {
			return err
		}
		defer ownerCampaignRollback5801(tx, own)
		var persistedOwner, tokenOwner, token, source, kind string
		err = tx.QueryRowContext(inner, `SELECT c.owner_address,t.owner_address,c.token_id,t.source,t.token_type FROM campaigns c JOIN faucet_tokens t ON t.id=c.token_id WHERE c.id=?`, e.CampaignID).Scan(&persistedOwner, &tokenOwner, &token, &source, &kind)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if !common.IsHexAddress(persistedOwner) || common.HexToAddress(persistedOwner) != owner || source == "wallet_registration" && (!common.IsHexAddress(tokenOwner) || common.HexToAddress(tokenOwner) != owner) {
			return funding.ErrNotOwner
		}
		if token != e.TokenID || source != "wallet_registration" || kind != "erc20" {
			return funding.ErrInvalidDeposit
		}
		// A transaction hash has global uniqueness across all owners, assets and
		// campaigns. Neither double credit nor reassignment is possible.
		_, err = tx.ExecContext(inner, `INSERT INTO owner_campaign_funding_deposits_6562 (tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`, strings.ToLower(e.TxHash.Hex()), e.CampaignID, e.TokenID, e.Asset, e.Amount.String(), strings.ToLower(e.Owner.Hex()), strings.ToLower(e.Distributor.Hex()), e.ChainID, e.BlockNumber, strings.ToLower(e.BlockHash.Hex()), formatTime(time.Now().UTC()))
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "unique") {
				return funding.ErrAlreadyCredited
			}
			return err
		}
		return ownerCampaignCommit5801(inner, tx, own)
	})
}

// FundingOutstandingTotals is the minimum native balance protected for all
// owners, including unspent credits for claims not yet admitted.
func (s *Store) FundingOutstandingTotals(ctx context.Context) (*big.Int, error) {
	return s.fundingOutstanding6562(ctx, "", false)
}
func (s *Store) FundingTokenOutstanding(ctx context.Context, tokenID string) (*big.Int, error) {
	return s.fundingOutstanding6562(ctx, tokenID, true)
}
func (s *Store) fundingOutstanding6562(ctx context.Context, tokenID string, tokens bool) (*big.Int, error) {
	if s == nil || s.db == nil || ctx == nil {
		return nil, fmt.Errorf("missing funding store")
	}
	return fundingOutstandingQuery6572(ctx, s.db, tokenID, tokens)
}

type fundingQuery6572 interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func fundingOutstandingQuery6572(ctx context.Context, q fundingQuery6572, tokenID string, tokens bool) (*big.Int, error) {
	asset := "scv"
	if tokens {
		asset = "erc20"
	}
	rows, err := q.QueryContext(ctx, `SELECT amount_wei FROM owner_campaign_funding_deposits_6562 WHERE asset=? AND (?=0 OR token_id=?)`, asset, func() int {
		if tokens {
			return 1
		}
		return 0
	}(), tokenID)
	if err != nil {
		return nil, err
	}
	credited := new(big.Int)
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			break
		}
		var n *big.Int
		n, err = positiveDecimal6562(raw)
		if err != nil {
			break
		}
		credited.Add(credited, n)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return nil, err
	}
	// Gas spent is never returned even if the corresponding request failed on-chain.
	spendQ := `SELECT f.gas_spent_wei FROM owner_campaign_funding_claims_6562 f WHERE f.gas_settled=1`
	if tokens {
		spendQ = `SELECT f.reserved_token_wei FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id WHERE r.status='confirmed' AND f.token_id=?`
	}
	var spent *sql.Rows
	if tokens {
		spent, err = q.QueryContext(ctx, spendQ, tokenID)
	} else {
		spent, err = q.QueryContext(ctx, spendQ)
	}
	if err != nil {
		return nil, err
	}
	for spent.Next() {
		var raw string
		if err = spent.Scan(&raw); err != nil {
			break
		}
		var n *big.Int
		n, err = positiveDecimal6562(raw)
		if err != nil {
			break
		}
		credited.Sub(credited, n)
	}
	if err == nil {
		err = spent.Err()
	}
	spent.Close()
	if err != nil {
		return nil, err
	}
	if credited.Sign() < 0 {
		return nil, fmt.Errorf("campaign funding ledger insolvent")
	}
	return credited, nil
}

// reserveOwnerClaim6562 runs under the existing pinned BEGIN IMMEDIATE that
// persists proof, invitation, budget and claim. It never trusts a caller-supplied
// balance or creates a reservation outside the claim's SQL transaction.
func (s *Store) reserveOwnerClaim6562(ctx context.Context, conn *sql.Conn, claim domain.Claim) (bool, error) {
	var source, kind string
	err := conn.QueryRowContext(ctx, `SELECT source,token_type FROM faucet_tokens WHERE id=?`, claim.TokenID).Scan(&source, &kind)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if source != "wallet_registration" || kind != "erc20" {
		return false, nil
	}
	if claim.CampaignID == "" {
		return true, funding.ErrInsufficient
	}
	gasQuote := funding.GasQuote(ctx)
	if gasQuote == nil || gasQuote.Sign() <= 0 || gasQuote.BitLen() > 256 {
		return true, funding.ErrInsufficient
	}
	if claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 || claim.AmountWei.BitLen() > 256 {
		return true, funding.ErrInsufficient
	}
	var campOwner, campToken string
	var enabled int
	err = conn.QueryRowContext(ctx, `SELECT owner_address,token_id,enabled FROM campaigns WHERE id=?`, claim.CampaignID).Scan(&campOwner, &campToken, &enabled)
	if err != nil {
		return true, err
	}
	if enabled != 1 || campToken != claim.TokenID || !common.IsHexAddress(campOwner) || common.HexToAddress(campOwner) == (common.Address{}) {
		return true, funding.ErrInsufficient
	}
	credits, err := fundAssetSum6562(ctx, conn, claim.CampaignID, "erc20")
	if err != nil {
		return true, err
	}
	gasCredits, err := fundAssetSum6562(ctx, conn, claim.CampaignID, "scv")
	if err != nil {
		return true, err
	}
	used, gasUsed := new(big.Int), new(big.Int)
	rows, err := conn.QueryContext(ctx, `SELECT r.status,f.reserved_token_wei,f.reserved_gas_wei,f.gas_spent_wei,f.gas_settled FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id WHERE f.campaign_id=?`, claim.CampaignID)
	if err != nil {
		return true, err
	}
	for rows.Next() {
		var status, tRaw, gRaw, sRaw string
		var settled int
		if err = rows.Scan(&status, &tRaw, &gRaw, &sRaw, &settled); err != nil {
			break
		}
		t, e := positiveDecimal6562(tRaw)
		if e != nil {
			err = e
			break
		}
		g, e := positiveDecimal6562(gRaw)
		if e != nil {
			err = e
			break
		}
		spent, e := positiveDecimal6562(sRaw)
		if e != nil {
			err = e
			break
		}
		if settled == 1 {
			gasUsed.Add(gasUsed, spent)
		} else if status != "failed" && status != "rejected" {
			gasUsed.Add(gasUsed, g)
		}
		if status != "failed" && status != "rejected" {
			used.Add(used, t)
		}
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return true, err
	}
	if plus6562(plus6562(used, claim.AmountWei), new(big.Int)).Cmp(credits) > 0 || plus6562(gasUsed, gasQuote).Cmp(gasCredits) > 0 {
		return true, funding.ErrInsufficient
	}
	return true, nil
}

func (s *Store) insertOwnerClaimFunding6562(ctx context.Context, conn *sql.Conn, claim domain.Claim, managed bool) error {
	if !managed {
		return nil
	}
	quote := funding.GasQuote(ctx)
	if quote == nil {
		return funding.ErrInsufficient
	}
	_, err := conn.ExecContext(ctx, `INSERT INTO owner_campaign_funding_claims_6562(claim_id,campaign_id,token_id,reserved_token_wei,reserved_gas_wei,created_at) VALUES (?,?,?,?,?,?)`, claim.ID, claim.CampaignID, claim.TokenID, claim.AmountWei.String(), quote.String(), formatTime(time.Now().UTC()))
	return err
}

// FundingClaimReserved6562 identifies claims that require strict ERC20 proof.
// Historic configured tokens retain their prior reconciliation behavior.
func (s *Store) FundingClaimReserved6562(ctx context.Context, claimID string) (bool, error) {
	if s == nil || s.db == nil || ctx == nil || claimID == "" {
		return false, fmt.Errorf("invalid funded claim lookup")
	}
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, claimID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count == 1, nil
}

// AuthorizePayoutFunding6562 is called by the serialized sender BEFORE nonce,
// signing or journal persistence. A legacy/native payout must preserve all
// SCV earmarked for campaigns. A managed claim can consume only its own gas
// reservation, and must not spend any other campaign's ERC20 balance.
func (s *Store) AuthorizePayoutFunding6562(ctx context.Context, claim domain.Claim, actualGasCost, nativeBalance, tokenBalance *big.Int) error {
	if err := requireLifecycleClaimGate6572(ctx, s.db, claim.ID); err != nil {
		return err
	}
	if actualGasCost == nil || actualGasCost.Sign() < 0 || nativeBalance == nil || nativeBalance.Sign() < 0 {
		return funding.ErrInsufficient
	}
	allGas, err := s.FundingOutstandingTotals(ctx)
	if err != nil {
		return err
	}
	var reservedRaw, tokenRaw string
	err = s.db.QueryRowContext(ctx, `SELECT reserved_gas_wei,reserved_token_wei FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, claim.ID).Scan(&reservedRaw, &tokenRaw)
	managed := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	protected := new(big.Int).Set(allGas)
	if managed {
		reserved, e := positiveDecimal6562(reservedRaw)
		if e != nil {
			return e
		}
		if actualGasCost.Cmp(reserved) > 0 {
			return funding.ErrInsufficient
		}
		protected.Sub(protected, reserved)
		if protected.Sign() < 0 {
			protected.SetInt64(0)
		}
	}
	nativeRequired := new(big.Int).Set(actualGasCost)
	if claim.TokenType == domain.TokenTypeNative || claim.TokenType == "" {
		nativeRequired.Add(nativeRequired, claim.AmountWei)
	}
	if new(big.Int).Sub(nativeBalance, nativeRequired).Cmp(protected) < 0 {
		return funding.ErrInsufficient
	}
	if claim.TokenType == domain.TokenTypeERC20 {
		outstanding, err := s.FundingContractOutstanding6562(ctx, claim.TokenAddress)
		if err != nil {
			return err
		}
		if outstanding.Sign() > 0 {
			if tokenBalance == nil || tokenBalance.Cmp(outstanding) < 0 {
				return funding.ErrInsufficient
			}
			// An unreserved ERC20 claim to the same contract cannot draw down
			// balances already attributed to a different owner campaign.
			// A managed claim draws down its own contribution to outstanding.
			if !managed && (claim.AmountWei == nil || new(big.Int).Sub(tokenBalance, claim.AmountWei).Cmp(outstanding) < 0) {
				return funding.ErrInsufficient
			}
		}
		if managed {
			if claim.AmountWei == nil || claim.AmountWei.Sign() <= 0 {
				return funding.ErrInsufficient
			}
			if _, e := positiveDecimal6562(tokenRaw); e != nil {
				return e
			}
		}
	}
	// An owner-registered token must never send a legacy/unfunded claim, even
	// if an obsolete worker or direct SQL writer introduced it before migration.
	var walletCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM faucet_tokens WHERE id=? AND source='wallet_registration' AND token_type='erc20'`, claim.TokenID).Scan(&walletCount); err != nil {
		return err
	}
	if walletCount > 0 && !managed {
		return funding.ErrInsufficient
	}
	return nil
}

func (s *Store) FundingContractOutstanding6562(ctx context.Context, contract common.Address) (*big.Int, error) {
	return fundingContractOutstandingQuery6572(ctx, s.db, contract)
}
func fundingContractOutstandingQuery6572(ctx context.Context, q fundingQuery6572, contract common.Address) (*big.Int, error) {
	if contract == (common.Address{}) {
		return new(big.Int), nil
	}
	rows, err := q.QueryContext(ctx, `SELECT d.amount_wei FROM owner_campaign_funding_deposits_6562 d JOIN faucet_tokens t ON t.id=d.token_id WHERE d.asset='erc20' AND lower(t.token_address)=lower(?)`, contract.Hex())
	if err != nil {
		return nil, err
	}
	total := new(big.Int)
	for rows.Next() {
		var raw string
		if err = rows.Scan(&raw); err != nil {
			break
		}
		var n *big.Int
		n, err = positiveDecimal6562(raw)
		if err != nil {
			break
		}
		total.Add(total, n)
	}
	if err == nil {
		err = rows.Err()
	}
	rows.Close()
	if err != nil {
		return nil, err
	}
	spent, err := q.QueryContext(ctx, `SELECT f.reserved_token_wei FROM owner_campaign_funding_claims_6562 f JOIN requests r ON r.id=f.claim_id JOIN faucet_tokens t ON t.id=f.token_id WHERE r.status='confirmed' AND lower(t.token_address)=lower(?)`, contract.Hex())
	if err != nil {
		return nil, err
	}
	for spent.Next() {
		var raw string
		if err = spent.Scan(&raw); err != nil {
			break
		}
		var n *big.Int
		n, err = positiveDecimal6562(raw)
		if err != nil {
			break
		}
		total.Sub(total, n)
	}
	if err == nil {
		err = spent.Err()
	}
	spent.Close()
	if err != nil {
		return nil, err
	}
	if total.Sign() < 0 {
		return nil, fmt.Errorf("invalid funded token balance")
	}
	return total, nil
}

// settleOwnerGas6562 is called inside the receipt-bound terminal transaction.
// A crash can never mark a claim confirmed without also recording paid gas.
func (s *Store) settleOwnerGas6562(ctx context.Context, tx terminalSQL6488_20, claimID string) error {
	return settleOwnerGas6568(ctx, tx, claimID)
}
