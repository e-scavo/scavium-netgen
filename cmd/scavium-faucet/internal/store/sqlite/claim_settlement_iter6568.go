package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

// reconciledPayout6568 reconstructs the economic payment from the immutable
// request. ERC20 envelope To/value describe the token contract and zero native
// currency, not the recipient and token amount that belong in transactions.
// The version-0 native compatibility contract remains unchanged; every runtime
// version-1 payout is rebound to its signed bytes inside the resolving write.
func reconciledPayout6568(ctx context.Context, tx terminalSQL6488_20, claimID string, signed *types.Transaction, evidence chain.SignedAttemptInspection) (domain.Transaction, context.Context, error) {
	var out domain.Transaction
	var recipient, amount, kind, contract, campaign string
	var version, funded int
	var kinds [9]string
	err := tx.QueryRowContext(ctx, `SELECT address,amount_wei,token_id,token_symbol,token_type,token_address,token_decimals,campaign_id,signed_payout_reservation_version,
typeof(address),typeof(amount_wei),typeof(token_id),typeof(token_symbol),typeof(token_type),typeof(token_address),typeof(token_decimals),typeof(campaign_id),typeof(signed_payout_reservation_version)
FROM requests WHERE id=?`, claimID).Scan(&recipient, &amount, &out.TokenID, &out.TokenSymbol, &kind, &contract, &out.TokenDecimals, &campaign, &version,
		&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6], &kinds[7], &kinds[8])
	if err != nil {
		return out, ctx, fmt.Errorf("load recovered payout reservation: %w", err)
	}
	if kinds != [9]string{"text", "text", "text", "text", "text", "text", "integer", "text", "integer"} || (version != 0 && version != 1) || out.TokenDecimals < 0 || out.TokenDecimals > 255 {
		return out, ctx, fmt.Errorf("invalid recovered payout reservation storage")
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, claimID).Scan(&funded); err != nil {
		return out, ctx, err
	}
	out.TokenType, out.TokenAddress = domain.TokenType(kind), common.HexToAddress(contract)
	out.Hash, out.Status = signed.Hash(), domain.ClaimStatusConfirmed
	out.From, err = types.Sender(types.LatestSignerForChainID(signed.ChainId()), signed)
	if err != nil {
		return out, ctx, fmt.Errorf("recover payout sender: %w", err)
	}
	if signed.To() != nil {
		out.To = *signed.To()
	}
	out.ValueWei = new(big.Int).Set(signed.Value())
	if (version == 1 && kind != "") || funded != 0 || kind == string(domain.TokenTypeERC20) {
		if err := validateReservedSignedPayout2580(signed, kind, recipient, amount, contract); err != nil {
			return out, ctx, fmt.Errorf("recovered payout contradicts reserved asset: %w", err)
		}
		value, err := positiveDecimal6562(amount)
		if err != nil || value.Sign() <= 0 {
			return out, ctx, fmt.Errorf("invalid recovered payout amount")
		}
		out.To, out.ValueWei = common.HexToAddress(recipient), value
	}
	if funded != 0 {
		if funded != 1 || version != 1 || kind != string(domain.TokenTypeERC20) {
			return out, ctx, fmt.Errorf("funded recovery requires a versioned ERC20 reservation")
		}
		receipt, err := evidence.VerifiedReceipt6568()
		if err != nil {
			return out, ctx, err
		}
		claim := domain.Claim{ID: claimID, Address: out.To, TokenID: out.TokenID, TokenType: out.TokenType, TokenAddress: out.TokenAddress, AmountWei: out.ValueWei, CampaignID: campaign}
		if !chain.VerifiedERC20Transfer6562(claim, receipt, out.From) {
			return out, ctx, fmt.Errorf("funded recovery requires the exact canonical ERC20 Transfer event")
		}
		ctx = funding.WithReceiptGas(ctx, receipt.EffectiveGasPrice, receipt.GasUsed)
	}
	return out, ctx, nil
}

// settleOwnerGas6568 is the single accounting boundary for normal watcher,
// legacy terminal, signed restart/reconciliation, and explicit historical
// repair transactions. It neither contacts an RPC nor transmits anything.
// The caller supplies fee evidence after canonical verification, and owns the
// SQL write transaction. Repeating the same settlement is a read-only success;
// conflicting evidence and an AFTER trigger that undoes the debit roll back.
func settleOwnerGas6568(ctx context.Context, tx terminalSQL6488_20, claimID string) error {
	var reserved, previous, campaign, token, amount string
	var settled int
	var kinds [7]string
	err := tx.QueryRowContext(ctx, `SELECT reserved_gas_wei,gas_spent_wei,gas_settled,campaign_id,token_id,reserved_token_wei,
typeof(reserved_gas_wei),typeof(gas_spent_wei),typeof(gas_settled),typeof(campaign_id),typeof(token_id),typeof(reserved_token_wei),typeof(claim_id)
FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, claimID).Scan(&reserved, &previous, &settled, &campaign, &token, &amount,
		&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6])
	if errors.Is(err, sql.ErrNoRows) {
		// A wallet-funded token must not silently become legacy if its
		// financial reservation is missing. In particular an AFTER trigger
		// deleting the row cannot turn a required settlement into a no-op.
		var managed int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests r JOIN faucet_tokens t ON t.id=r.token_id WHERE r.id=? AND r.token_type='erc20' AND t.source='wallet_registration'`, claimID).Scan(&managed); err != nil {
			return err
		}
		if managed != 0 {
			return fmt.Errorf("wallet-funded claim lost its financial reservation")
		}
		return nil
	}
	if err != nil {
		return err
	}
	if kinds != [7]string{"text", "text", "integer", "text", "text", "text", "text"} || (settled != 0 && settled != 1) {
		return fmt.Errorf("invalid funded gas settlement storage")
	}
	quote, err := positiveDecimal6562(reserved)
	if err != nil || quote.Sign() <= 0 {
		return fmt.Errorf("invalid funded gas reservation")
	}
	spent, err := positiveDecimal6562(previous)
	if err != nil || (settled == 0 && spent.Sign() != 0) {
		return fmt.Errorf("inconsistent previous funded gas settlement")
	}
	var requestCampaign, requestToken, requestAmount, status, tokenType, recipient, contract string
	var version int
	err = tx.QueryRowContext(ctx, `SELECT campaign_id,token_id,amount_wei,status,token_type,address,token_address,signed_payout_reservation_version FROM requests WHERE id=?`, claimID).
		Scan(&requestCampaign, &requestToken, &requestAmount, &status, &tokenType, &recipient, &contract, &version)
	if err != nil || requestCampaign != campaign || requestToken != token || requestAmount != amount || version != 1 || tokenType != "erc20" || (status != "confirmed" && status != "failed") {
		return fmt.Errorf("funded gas reservation contradicts terminal request")
	}
	price, gasUsed := funding.ReceiptGas(ctx)
	if price == nil || price.Sign() <= 0 || price.BitLen() > 256 || gasUsed < 21000 || gasUsed > math.MaxInt64 {
		return fmt.Errorf("funded claim requires effective receipt gas price and gas usage")
	}
	actual := new(big.Int).Mul(price, new(big.Int).SetUint64(gasUsed))
	if actual.BitLen() > 256 || actual.Cmp(quote) > 0 {
		return fmt.Errorf("funded receipt exceeded reserved gas ceiling")
	}
	var signedBytes []byte
	var journalHash, persistedHash, transactionStatus string
	var persistedGas, n int64
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&n); err != nil || n != 1 {
		return fmt.Errorf("funded gas settlement requires exactly one signed journal")
	}
	if err := tx.QueryRowContext(ctx, `SELECT signed_tx,tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, claimID).Scan(&signedBytes, &journalHash); err != nil {
		return err
	}
	var signed types.Transaction
	if err := signed.UnmarshalBinary(signedBytes); err != nil || !strings.EqualFold(signed.Hash().Hex(), journalHash) || gasUsed > signed.Gas() || price.Cmp(signed.GasFeeCap()) > 0 {
		return fmt.Errorf("funded receipt gas contradicts signed transaction")
	}
	if (signed.Type() == types.LegacyTxType || signed.Type() == types.AccessListTxType) && price.Cmp(signed.GasPrice()) != 0 {
		return fmt.Errorf("funded receipt effective price differs from signed fixed gas price")
	}
	if err := validateReservedSignedPayout2580(&signed, tokenType, recipient, requestAmount, contract); err != nil {
		return fmt.Errorf("funded settlement contradicts signed reservation: %w", err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, claimID).Scan(&n); err != nil || n != 1 {
		return fmt.Errorf("funded gas settlement requires exactly one terminal transaction")
	}
	if err := tx.QueryRowContext(ctx, `SELECT tx_hash,status,COALESCE(gas_used,0) FROM transactions WHERE request_id=?`, claimID).Scan(&persistedHash, &transactionStatus, &persistedGas); err != nil {
		return err
	}
	if !strings.EqualFold(persistedHash, signed.Hash().Hex()) || transactionStatus != status || (status == "confirmed" && persistedGas != int64(gasUsed)) {
		return fmt.Errorf("funded settlement contradicts persisted receipt")
	}
	sender, err := types.Sender(types.LatestSignerForChainID(signed.ChainId()), &signed)
	if err != nil || !signed.Protected() {
		return fmt.Errorf("funded settlement requires a protected signed payout")
	}
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions t JOIN requests r ON r.id=t.request_id
      WHERE r.id=? AND t.token_id=r.token_id AND t.token_symbol=r.token_symbol AND t.token_type=r.token_type
      AND lower(t.token_address)=lower(r.token_address) AND t.token_decimals=r.token_decimals
      AND lower(t.to_address)=lower(r.address) AND t.value_wei=r.amount_wei AND lower(t.from_address)=lower(?)
      AND typeof(t.token_id)='text' AND typeof(t.token_symbol)='text' AND typeof(t.token_type)='text'
      AND typeof(t.token_address)='text' AND typeof(t.token_decimals)='integer' AND typeof(t.to_address)='text'
      AND typeof(t.value_wei)='text' AND typeof(t.from_address)='text'`, claimID, sender.Hex()).Scan(&n); err != nil || n != 1 {
		return fmt.Errorf("funded transaction metadata contradicts reserved asset")
	}

	if settled == 1 {
		if spent.Cmp(actual) != 0 {
			return fmt.Errorf("funded gas settlement conflicts with existing debit")
		}
		return nil
	}
	result, err := tx.ExecContext(ctx, `UPDATE owner_campaign_funding_claims_6562 SET gas_spent_wei=?,gas_settled=1 WHERE claim_id=? AND gas_settled=0 AND gas_spent_wei='0'`, actual.String(), claimID)
	if err != nil {
		return err
	}
	n, err = result.RowsAffected()
	if err != nil || n != 1 {
		return fmt.Errorf("funded gas settlement raced or was suppressed")
	}
	var afterReserved, afterSpent, afterCampaign, afterToken, afterAmount string
	var afterSettled int
	err = tx.QueryRowContext(ctx, `SELECT reserved_gas_wei,gas_spent_wei,gas_settled,campaign_id,token_id,reserved_token_wei,
typeof(reserved_gas_wei),typeof(gas_spent_wei),typeof(gas_settled),typeof(campaign_id),typeof(token_id),typeof(reserved_token_wei),typeof(claim_id)
FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, claimID).Scan(&afterReserved, &afterSpent, &afterSettled, &afterCampaign, &afterToken, &afterAmount,
		&kinds[0], &kinds[1], &kinds[2], &kinds[3], &kinds[4], &kinds[5], &kinds[6])
	if err != nil || kinds != [7]string{"text", "text", "integer", "text", "text", "text", "text"} || afterReserved != reserved || afterSpent != actual.String() || afterSettled != 1 || afterCampaign != campaign || afterToken != token || afterAmount != amount {
		return fmt.Errorf("funded gas settlement postcondition changed")
	}
	return nil
}

// Verify the actual persisted economic row and signed journal after all writes
// and trigger execution. A successful INSERT/UPDATE count cannot certify that
// the reservation, payout identity and signed bytes survived unchanged.
func verifyReconciledPayout6568(ctx context.Context, tx terminalSQL6488_20, claimID string, payout domain.Transaction, signed *types.Transaction, evidence chain.SignedAttemptInspection, now string) error {
	var count int
	err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=? AND tx_hash=? AND from_address=? AND to_address=?
      AND token_id=? AND token_symbol=? AND token_type=? AND token_address=? AND token_decimals=? AND value_wei=?
      AND status='confirmed' AND block_number=? AND gas_used=? AND created_at=? AND updated_at=?`,
		claimID, payout.Hash.Hex(), payout.From.Hex(), payout.To.Hex(), payout.TokenID, payout.TokenSymbol, string(payout.TokenType),
		tokenAddressHex(payout.TokenAddress), payout.TokenDecimals, payout.ValueWei.String(), int64(evidence.BlockNumber), int64(evidence.GasUsed), now, now).Scan(&count)
	if err != nil || count != 1 {
		return fmt.Errorf("recovered transaction postcondition changed")
	}
	payload, err := signed.MarshalBinary()
	if err != nil {
		return err
	}
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=? AND lower(tx_hash)=lower(?) AND signed_tx=? AND nonce=? AND chain_id=? AND lower(sender_address)=lower(?) AND resolved_at=?`,
		claimID, payout.Hash.Hex(), payload, int64(signed.Nonce()), signed.ChainId().Int64(), payout.From.Hex(), now).Scan(&count)
	if err != nil || count != 1 {
		return fmt.Errorf("recovered signed journal postcondition changed")
	}
	err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE id=? AND status='confirmed' AND updated_at=?`, claimID, now).Scan(&count)
	if err != nil || count != 1 {
		return fmt.Errorf("recovered claim postcondition changed")
	}
	return nil
}
