package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

// AccountingRPC6568 deliberately has no send, sign, balance-transfer or nonce
// allocation capability. Maintenance observes an already-confirmed payment.
type AccountingRPC6568 interface {
	canonicalrpc.Reader
	ChainID(context.Context) (*big.Int, error)
	TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error)
	TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
	BlockNumber(context.Context) (uint64, error)
}

type AccountingRepairOptions6568 struct {
	ClaimID              string
	TransactionHash      common.Hash
	ChainID              int64
	MinimumConfirmations uint64
}

// AccountingAsset6568 describes the economic payout, not the EVM envelope's
// destination/value. For ERC20, those envelope fields identify the contract/0.
type AccountingAsset6568 struct {
	TokenID       string `json:"token_id"`
	TokenSymbol   string `json:"token_symbol"`
	TokenType     string `json:"token_type"`
	TokenAddress  string `json:"token_address"`
	TokenDecimals int    `json:"token_decimals"`
	Recipient     string `json:"recipient"`
	AmountWei     string `json:"amount_wei"`
}

// The plan exposes no idempotency keys, signed bytes, private keys or RPC URLs.
// Its database digest still binds those stored request/journal bytes. Current
// head is intentionally omitted: advancing depth does not stale the plan.
type AccountingRepairPlan6568 struct {
	Version                int                 `json:"version"`
	PlanSHA256             string              `json:"plan_sha256"`
	ClaimID                string              `json:"claim_id"`
	CampaignID             string              `json:"campaign_id"`
	TransactionHash        string              `json:"tx_hash"`
	ChainID                int64               `json:"chain_id"`
	Nonce                  uint64              `json:"nonce"`
	MinimumConfirmations   uint64              `json:"minimum_confirmations"`
	BlockNumber            uint64              `json:"block_number"`
	BlockHash              string              `json:"block_hash"`
	ReceiptEvidenceHash    string              `json:"receipt_evidence_hash"`
	GasUsed                uint64              `json:"gas_used"`
	EffectiveGasPriceWei   string              `json:"effective_gas_price_wei"`
	ReservedGasWei         string              `json:"reserved_gas_wei"`
	PreviousGasSpentWei    string              `json:"previous_gas_spent_wei"`
	PreviousGasSettled     bool                `json:"previous_gas_settled"`
	GasSpentWei            string              `json:"gas_spent_wei"`
	GasReleasedWei         string              `json:"gas_released_wei"`
	Before                 AccountingAsset6568 `json:"before"`
	After                  AccountingAsset6568 `json:"after"`
	DatabaseEvidenceSHA256 string              `json:"database_evidence_sha256"`
	NeedsRepair            bool                `json:"needs_repair"`
	Applied                bool                `json:"applied"`
	AlreadyApplied         bool                `json:"already_applied"`
}

type accountingSnapshot6568 struct {
	ClaimID, CampaignID, Address, Amount, Status, CreatedAt, UpdatedAt                  string
	IdempotencyKey                                                                      sql.NullString
	Token                                                                               AccountingAsset6568
	TransactionID                                                                       int64
	TxHash, From, TxStatus, TxCreated, TxUpdated                                        string
	TxToken                                                                             AccountingAsset6568
	BlockNumber, GasUsed                                                                int64
	Signed                                                                              []byte
	Nonce, ChainID                                                                      int64
	JournalHash, Sender, Prepared, Resolved                                             string
	FundingCampaign, FundingToken, ReservedToken, ReservedGas, SpentGas, FundingCreated string
	GasSettled                                                                          int
	ReservationVersion                                                                  int
	ImmutableEvidenceSHA256                                                             string
}

func validAccountingOptions6568(o AccountingRepairOptions6568) bool {
	return validReconciliationClaimIdentity3386(o.ClaimID) && o.TransactionHash != (common.Hash{}) && o.ChainID > 0 && o.MinimumConfirmations > 0 && o.MinimumConfirmations <= math.MaxInt64
}

// OpenAccountingRepair6568 never creates a database, runs migrations, changes
// journal mode or starts workers. The write mode is selected only after the
// operator supplies a reviewed plan digest. Deployment must have migrated 114.
func OpenAccountingRepair6568(ctx context.Context, path string, apply bool) (*Store, error) {
	if !apply {
		return OpenBroadcastRecoveryReadOnly6410(ctx, path)
	}
	if ctx == nil || path == "" {
		return nil, errors.New("accounting repair requires context and existing database")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	st, err := os.Stat(abs)
	if err != nil || !st.Mode().IsRegular() {
		return nil, errors.New("accounting repair requires an existing regular database file")
	}
	escaped := (&url.URL{Path: abs}).EscapedPath()
	db, err := sql.Open("sqlite", "file:"+escaped+"?mode=rw&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if err = db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return New(db), nil
}

// PlanHistoricalClaimAccounting6568 is read-only and refuses anything outside
// the identified confirmed ERC20 defect. It never interprets missing evidence
// as permission to retry a payout or as evidence that gas was free.
func (s *Store) PlanHistoricalClaimAccounting6568(ctx context.Context, o AccountingRepairOptions6568, primary, secondary AccountingRPC6568) (AccountingRepairPlan6568, error) {
	if s == nil || s.db == nil || ctx == nil || !validAccountingOptions6568(o) || nilAccountingRPC6568(primary) || nilAccountingRPC6568(secondary) {
		return AccountingRepairPlan6568{}, errors.New("accounting plan requires store, exact claim/transaction, chain, depth and two RPC readers")
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return AccountingRepairPlan6568{}, err
	}
	defer tx.Rollback()
	plan, _, err := planAccountingInTx6568(ctx, tx, o, primary, secondary)
	return plan, err
}

func loadAccountingSnapshot6568(ctx context.Context, tx *sql.Tx, o AccountingRepairOptions6568) (accountingSnapshot6568, *types.Transaction, error) {
	var a accountingSnapshot6568
	if err := accountingStorageAndSafety6568(ctx, tx, o); err != nil {
		return a, nil, err
	}
	err := tx.QueryRowContext(ctx, `SELECT r.id,r.campaign_id,r.address,r.amount_wei,r.status,r.created_at,r.updated_at,r.idempotency_key,
 r.token_id,r.token_symbol,r.token_type,r.token_address,r.token_decimals,
 t.id,t.tx_hash,t.from_address,t.status,t.created_at,t.updated_at,t.block_number,t.gas_used,
 t.token_id,t.token_symbol,t.token_type,t.token_address,t.token_decimals,t.to_address,t.value_wei,
 j.signed_tx,j.nonce,j.chain_id,j.tx_hash,j.sender_address,j.prepared_at,j.resolved_at,
 f.campaign_id,f.token_id,f.reserved_token_wei,f.reserved_gas_wei,f.gas_spent_wei,f.gas_settled,f.created_at,r.signed_payout_reservation_version
 FROM requests r JOIN transactions t ON t.request_id=r.id JOIN signed_transaction_attempts j ON j.claim_id=r.id
 JOIN owner_campaign_funding_claims_6562 f ON f.claim_id=r.id WHERE r.id=?`, o.ClaimID).Scan(
		&a.ClaimID, &a.CampaignID, &a.Address, &a.Amount, &a.Status, &a.CreatedAt, &a.UpdatedAt, &a.IdempotencyKey,
		&a.Token.TokenID, &a.Token.TokenSymbol, &a.Token.TokenType, &a.Token.TokenAddress, &a.Token.TokenDecimals,
		&a.TransactionID, &a.TxHash, &a.From, &a.TxStatus, &a.TxCreated, &a.TxUpdated, &a.BlockNumber, &a.GasUsed,
		&a.TxToken.TokenID, &a.TxToken.TokenSymbol, &a.TxToken.TokenType, &a.TxToken.TokenAddress, &a.TxToken.TokenDecimals, &a.TxToken.Recipient, &a.TxToken.AmountWei,
		&a.Signed, &a.Nonce, &a.ChainID, &a.JournalHash, &a.Sender, &a.Prepared, &a.Resolved,
		&a.FundingCampaign, &a.FundingToken, &a.ReservedToken, &a.ReservedGas, &a.SpentGas, &a.GasSettled, &a.FundingCreated, &a.ReservationVersion)
	if err != nil {
		return a, nil, fmt.Errorf("read confirmed accounting evidence: %w", err)
	}
	a.Token.Recipient, a.Token.AmountWei = a.Address, a.Amount
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE request_id=?`, o.ClaimID).Scan(&count); err != nil || count != 1 {
		return a, nil, errors.New("accounting repair requires exactly one transaction")
	}
	if a.ReservationVersion != 1 || a.Status != "confirmed" || a.TxStatus != "confirmed" || a.Token.TokenType != "erc20" || a.CampaignID == "" || a.TransactionID <= 0 || a.BlockNumber <= 0 || a.GasUsed < 21000 ||
		a.ChainID != o.ChainID || !strings.EqualFold(a.TxHash, o.TransactionHash.Hex()) || !strings.EqualFold(a.JournalHash, a.TxHash) || a.Resolved == "" ||
		a.FundingCampaign != a.CampaignID || a.FundingToken != a.Token.TokenID || a.ReservedToken != a.Amount || a.Token.TokenID == "" || a.Token.TokenID == "native" || a.Token.TokenDecimals < 0 || a.Token.TokenDecimals > 255 {
		return a, nil, errors.New("claim, journal, transaction and funding identity are inconsistent")
	}
	if err = verifyAckClaimStorage6311(ctx, tx, o.ClaimID); err != nil {
		return a, nil, err
	}
	if err = verifyAckClaimChronology6288(ctx, tx, o.ClaimID); err != nil {
		return a, nil, err
	}
	if err = verifyAckJournalShape6253(ctx, tx, o.ClaimID); err != nil {
		return a, nil, err
	}
	if _, err = inspectAckTxWitness6262(ctx, tx, o.ClaimID, o.TransactionHash, false); err != nil {
		return a, nil, err
	}
	prepared, pe := time.Parse(time.RFC3339Nano, a.Prepared)
	resolved, re := time.Parse(time.RFC3339Nano, a.Resolved)
	if pe != nil || re != nil || resolved.Before(prepared) || resolved.After(time.Now()) {
		return a, nil, errors.New("resolved journal chronology is invalid")
	}
	if err = validateAckSignedPayload2009(ctx, tx, o.ClaimID, a.TxHash, domain.Transaction{Hash: o.TransactionHash}); err != nil {
		return a, nil, err
	}
	var signed types.Transaction
	if err = signed.UnmarshalBinary(a.Signed); err != nil {
		return a, nil, err
	}
	if err = validateReservedSignedPayout2580(&signed, a.Token.TokenType, a.Address, a.Amount, a.Token.TokenAddress); err != nil {
		return a, nil, err
	}
	if !common.IsHexAddress(a.From) || !common.IsHexAddress(a.Sender) || common.HexToAddress(a.From) != common.HexToAddress(a.Sender) {
		return a, nil, errors.New("transaction signer metadata conflicts with journal")
	}
	// This narrowly recognizes the proven pre-6568 recovery defect. Arbitrary
	// token/recipient corruption must be reviewed, never normalized silently.
	correct := a.TxToken == a.Token
	legacy := a.TxToken.TokenID == "native" && a.TxToken.TokenSymbol == "SCAV" && a.TxToken.TokenType == "native" && a.TxToken.TokenAddress == "" && a.TxToken.TokenDecimals == 18 && common.IsHexAddress(a.TxToken.Recipient) && signed.To() != nil && common.HexToAddress(a.TxToken.Recipient) == *signed.To() && a.TxToken.AmountWei == "0"
	if !correct && !legacy {
		return a, nil, errors.New("transaction is neither canonical economic metadata nor the known legacy recovery shape")
	}
	if (a.GasSettled != 0 && a.GasSettled != 1) || (a.GasSettled == 0 && a.SpentGas != "0") {
		return a, nil, errors.New("invalid preexisting gas settlement")
	}
	a.ImmutableEvidenceSHA256, err = accountingRowsDigest6568(ctx, tx, []accountingDigestQuery6568{
		{`SELECT * FROM requests WHERE id=?`, []any{o.ClaimID}},
		{`SELECT * FROM signed_transaction_attempts WHERE claim_id=?`, []any{o.ClaimID}},
	})
	if err != nil {
		return a, nil, err
	}
	return a, &signed, nil
}

func nilAccountingRPC6568(r AccountingRPC6568) bool {
	if r == nil {
		return true
	}
	v := reflect.ValueOf(r)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

func shaAccounting6568(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

func planDigest6568(p AccountingRepairPlan6568) (string, error) {
	p.PlanSHA256 = ""
	p.Applied = false
	p.AlreadyApplied = false
	return shaAccounting6568(p)
}

func planAccountingInTx6568(ctx context.Context, tx *sql.Tx, o AccountingRepairOptions6568, primary, secondary AccountingRPC6568) (AccountingRepairPlan6568, accountingSnapshot6568, error) {
	p := AccountingRepairPlan6568{Version: 6568}
	a, signed, err := loadAccountingSnapshot6568(ctx, tx, o)
	if err != nil {
		return p, a, err
	}
	r, digest, err := corroborateAccountingReceipt6568(ctx, o, a, signed, primary, secondary)
	if err != nil {
		return p, a, err
	}
	reserved, err := positiveDecimal6562(a.ReservedGas)
	if err != nil {
		return p, a, err
	}
	actual := new(big.Int).Mul(r.EffectiveGasPrice, new(big.Int).SetUint64(r.GasUsed))
	if actual.Cmp(reserved) > 0 || (a.GasSettled == 1 && a.SpentGas != actual.String()) {
		return p, a, errors.New("actual gas exceeds reservation or conflicts with settled amount")
	}
	stateHash, err := shaAccounting6568(a)
	if err != nil {
		return p, a, err
	}
	p.ClaimID, p.CampaignID, p.TransactionHash, p.ChainID, p.Nonce = o.ClaimID, a.CampaignID, o.TransactionHash.Hex(), o.ChainID, signed.Nonce()
	p.MinimumConfirmations, p.BlockNumber, p.BlockHash = o.MinimumConfirmations, r.BlockNumber.Uint64(), r.BlockHash.Hex()
	p.ReceiptEvidenceHash, p.GasUsed, p.EffectiveGasPriceWei = digest.Hex(), r.GasUsed, r.EffectiveGasPrice.String()
	p.ReservedGasWei, p.PreviousGasSpentWei, p.PreviousGasSettled = a.ReservedGas, a.SpentGas, a.GasSettled == 1
	p.GasSpentWei, p.GasReleasedWei = actual.String(), new(big.Int).Sub(reserved, actual).String()
	p.Before, p.After, p.DatabaseEvidenceSHA256 = a.TxToken, a.Token, stateHash
	p.NeedsRepair = a.TxToken != a.Token || a.GasSettled != 1
	p.PlanSHA256, err = planDigest6568(p)
	return p, a, err
}

// ApplyHistoricalClaimAccounting6568 owns one SQLite writer snapshot through
// dual-RPC revalidation, accounting writes and append-only audit. It never
// changes claim status, journals, nonce, idempotency key or reservation amount.
// Lost responses can be retried with the SAME digest: the audit and resulting
// state must still match, then the operation returns already_applied=true.
func (s *Store) ApplyHistoricalClaimAccounting6568(ctx context.Context, o AccountingRepairOptions6568, primary, secondary AccountingRPC6568, expectedDigest, operator string) (AccountingRepairPlan6568, error) {
	if s == nil || s.db == nil || ctx == nil || !validAccountingOptions6568(o) || nilAccountingRPC6568(primary) || nilAccountingRPC6568(secondary) || len(expectedDigest) != 64 || strings.TrimSpace(operator) != operator || len(operator) < 1 || len(operator) > 128 || strings.ContainsAny(operator, "\x00\r\n\t") {
		return AccountingRepairPlan6568{}, errors.New("apply requires exact plan SHA256, operator, claim identity and two RPC readers")
	}
	if _, err := hex.DecodeString(expectedDigest); err != nil {
		return AccountingRepairPlan6568{}, errors.New("invalid plan SHA256")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return AccountingRepairPlan6568{}, err
	}
	defer tx.Rollback()
	// A zero-row write reserves the writer without changing any stored value.
	// It also refuses unmigrated databases rather than creating schema here.
	if _, err = tx.ExecContext(ctx, `UPDATE claim_accounting_audit_6568 SET plan_sha256=plan_sha256 WHERE 0`); err != nil {
		return AccountingRepairPlan6568{}, fmt.Errorf("accounting audit schema 114 required: %w", err)
	}
	p, a, err := planAccountingInTx6568(ctx, tx, o, primary, secondary)
	if err != nil {
		return p, err
	}
	var auditDigest, auditJSON, auditAfter string
	err = tx.QueryRowContext(ctx, `SELECT plan_sha256,plan_json,after_sha256 FROM claim_accounting_audit_6568 WHERE claim_id=?`, o.ClaimID).Scan(&auditDigest, &auditJSON, &auditAfter)
	if err == nil {
		var original AccountingRepairPlan6568
		if e := json.Unmarshal([]byte(auditJSON), &original); e != nil {
			return p, errors.New("stored accounting audit is invalid")
		}
		h, e := planDigest6568(original)
		if e != nil || h != auditDigest || expectedDigest != auditDigest || original.PlanSHA256 != auditDigest || original.ChainID != p.ChainID || original.MinimumConfirmations != p.MinimumConfirmations || auditAfter != p.DatabaseEvidenceSHA256 || original.TransactionHash != p.TransactionHash || original.ReceiptEvidenceHash != p.ReceiptEvidenceHash || original.After != p.After || original.GasSpentWei != p.GasSpentWei || p.NeedsRepair {
			return p, errors.New("accounting replay differs from audited evidence or resulting state")
		}
		original.Applied, original.AlreadyApplied = true, true
		if e = accountingAuditShape6568(ctx, tx, o.ClaimID); e != nil {
			return p, e
		}
		return original, ctx.Err()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if p.PlanSHA256 != expectedDigest {
		return p, errors.New("stale accounting plan: review a new read-only plan")
	}
	if !p.NeedsRepair {
		return p, nil
	}
	protectedBefore, err := accountingProtectedDigest6568(ctx, tx, o.ClaimID)
	if err != nil {
		return p, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE transactions SET token_id=?,token_symbol=?,token_type=?,token_address=?,token_decimals=?,to_address=?,value_wei=? WHERE id=? AND request_id=? AND tx_hash=? AND status='confirmed'`, a.Token.TokenID, a.Token.TokenSymbol, a.Token.TokenType, a.Token.TokenAddress, a.Token.TokenDecimals, a.Address, a.Amount, a.TransactionID, o.ClaimID, a.TxHash)
	if err != nil {
		return p, err
	}
	if n, e := res.RowsAffected(); e != nil || n != 1 {
		return p, errors.New("accounting transaction target changed")
	}
	price, _ := new(big.Int).SetString(p.EffectiveGasPriceWei, 10)
	if err = settleOwnerGas6568(funding.WithReceiptGas(ctx, price, p.GasUsed), tx, o.ClaimID); err != nil {
		return p, err
	}
	after, _, err := loadAccountingSnapshot6568(ctx, tx, o)
	if err != nil {
		return p, err
	}
	expected := a
	expected.TxToken, expected.SpentGas, expected.GasSettled = a.Token, p.GasSpentWei, 1
	afterHash, err := shaAccounting6568(after)
	if err != nil {
		return p, err
	}
	expectedHash, err := shaAccounting6568(expected)
	if err != nil || afterHash != expectedHash {
		return p, errors.New("accounting postcondition changed historical evidence")
	}
	planJSON, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	stamp := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err = tx.ExecContext(ctx, `INSERT INTO claim_accounting_audit_6568(plan_sha256,claim_id,tx_hash,operator,plan_json,before_sha256,after_sha256,created_at) VALUES(?,?,?,?,?,?,?,?)`, p.PlanSHA256, o.ClaimID, p.TransactionHash, operator, string(planJSON), p.DatabaseEvidenceSHA256, afterHash, stamp); err != nil {
		return p, err
	}
	protectedAfter, err := accountingProtectedDigest6568(ctx, tx, o.ClaimID)
	if err != nil || protectedBefore != protectedAfter {
		return p, errors.New("accounting repair altered protected historical evidence")
	}
	var storedPlan, storedBefore, storedAfter, storedOperator, storedTime, storedTx string
	if err = tx.QueryRowContext(ctx, `SELECT plan_json,before_sha256,after_sha256,operator,created_at,tx_hash FROM claim_accounting_audit_6568 WHERE plan_sha256=? AND claim_id=?`, p.PlanSHA256, o.ClaimID).Scan(&storedPlan, &storedBefore, &storedAfter, &storedOperator, &storedTime, &storedTx); err != nil || storedPlan != string(planJSON) || storedBefore != p.DatabaseEvidenceSHA256 || storedAfter != afterHash || storedOperator != operator || storedTime != stamp || storedTx != p.TransactionHash {
		return p, errors.New("accounting audit postcondition failed")
	}
	if err = accountingAuditShape6568(ctx, tx, o.ClaimID); err != nil {
		return p, err
	}
	// The audit INSERT itself may have triggers. Recheck the target after all
	// writes; never commit a matching audit beside altered economic evidence.
	last, _, err := loadAccountingSnapshot6568(ctx, tx, o)
	if err != nil {
		return p, err
	}
	lastHash, err := shaAccounting6568(last)
	if err != nil || lastHash != afterHash {
		return p, errors.New("accounting target changed after audit")
	}
	// An RPC reorg while SQLite work/audit executes must roll the entire
	// operation back. Recheck both readers immediately before committing.
	var signed types.Transaction
	if err = signed.UnmarshalBinary(a.Signed); err != nil {
		return p, err
	}
	_, lastEvidence, err := corroborateAccountingReceipt6568(ctx, o, last, &signed, primary, secondary)
	if err != nil || lastEvidence.Hex() != p.ReceiptEvidenceHash {
		return p, errors.New("canonical receipt changed before accounting commit")
	}
	if err = ctx.Err(); err != nil {
		return p, err
	}
	if err = tx.Commit(); err != nil {
		return p, err
	}
	p.Applied = true
	return p, nil
}

// This lossless typed snapshot protects every request/idempotency key and
// signed journal, all deposits, and unrelated transaction/reservation rows
// against trigger side effects. No sensitive bytes leave the SHA256 stream.
func accountingProtectedDigest6568(ctx context.Context, tx *sql.Tx, claimID string) (string, error) {
	queries := []accountingDigestQuery6568{
		{`SELECT * FROM requests ORDER BY id`, nil},
		{`SELECT * FROM signed_transaction_attempts ORDER BY claim_id`, nil},
		{`SELECT * FROM owner_campaign_funding_deposits_6562 ORDER BY tx_hash`, nil},
		{`SELECT * FROM transactions WHERE request_id<>? ORDER BY id`, []any{claimID}},
		{`SELECT * FROM owner_campaign_funding_claims_6562 WHERE claim_id<>? ORDER BY claim_id`, []any{claimID}},
		{`SELECT * FROM claim_accounting_audit_6568 WHERE claim_id<>? ORDER BY claim_id`, []any{claimID}},
		{`SELECT * FROM broadcast_inflight ORDER BY id`, nil},
		{`SELECT * FROM reconciliation_fence ORDER BY id`, nil},
		{`SELECT * FROM reconciliation_observations ORDER BY id`, nil},
		{`SELECT * FROM reconciliation_confirmations ORDER BY claim_id`, nil},
		{`SELECT * FROM reconciliation_reviews ORDER BY id`, nil},
		{`SELECT * FROM reconciliation_review_actions ORDER BY id`, nil},
	}
	return accountingRowsDigest6568(ctx, tx, queries)
}

type accountingDigestQuery6568 struct {
	query string
	args  []any
}

func accountingRowsDigest6568(ctx context.Context, tx *sql.Tx, queries []accountingDigestQuery6568) (string, error) {
	h := sha256.New()
	for _, q := range queries {
		rows, err := tx.QueryContext(ctx, q.query, q.args...)
		if err != nil {
			return "", err
		}
		columns, err := rows.Columns()
		if err != nil {
			rows.Close()
			return "", err
		}
		_, _ = fmt.Fprintln(h, q.query)
		for rows.Next() {
			values := make([]any, len(columns))
			targets := make([]any, len(values))
			for k := range values {
				targets[k] = &values[k]
			}
			if err = rows.Scan(targets...); err != nil {
				rows.Close()
				return "", err
			}
			for k, v := range values {
				b, e := json.Marshal(v)
				if e != nil {
					rows.Close()
					return "", e
				}
				_, _ = fmt.Fprintf(h, "%s:%T:%d:", columns[k], v, len(b))
				_, _ = h.Write(b)
			}
			_, _ = h.Write([]byte{'\n'})
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// database/sql accepts BLOB-to-string and TEXT-to-integer conversions. Repair
// must not bless those physical contradictions, especially when comparing a
// reviewed plan against a later writer snapshot.
func accountingStorageAndSafety6568(ctx context.Context, tx *sql.Tx, o AccountingRepairOptions6568) error {
	// SQLite permits distinct TEXT/BLOB primary keys whose decoded contents
	// look identical. They cannot represent multiple economic owners of the
	// same claim. Check the physical identity before permissive Go scans.
	for _, query := range []string{
		`SELECT count(*),coalesce(sum(CASE WHEN typeof(id)<>'text' THEN 1 ELSE 0 END),0) FROM requests WHERE CAST(id AS TEXT)=?`,
		`SELECT count(*),coalesce(sum(CASE WHEN typeof(claim_id)<>'text' THEN 1 ELSE 0 END),0) FROM signed_transaction_attempts WHERE CAST(claim_id AS TEXT)=?`,
		`SELECT count(*),coalesce(sum(CASE WHEN typeof(request_id)<>'text' THEN 1 ELSE 0 END),0) FROM transactions WHERE CAST(request_id AS TEXT)=?`,
		`SELECT count(*),coalesce(sum(CASE WHEN typeof(claim_id)<>'text' THEN 1 ELSE 0 END),0) FROM owner_campaign_funding_claims_6562 WHERE CAST(claim_id AS TEXT)=?`,
	} {
		var count, invalid int
		if err := tx.QueryRowContext(ctx, query, o.ClaimID).Scan(&count, &invalid); err != nil || count != 1 || invalid != 0 {
			return errors.New("accounting claim identity has ambiguous physical ownership")
		}
	}
	checks := []struct {
		query    string
		expected []string
	}{
		{`SELECT typeof(id),typeof(campaign_id),typeof(address),typeof(amount_wei),typeof(status),typeof(created_at),typeof(updated_at),typeof(idempotency_key),typeof(token_id),typeof(token_symbol),typeof(token_type),typeof(token_address),typeof(token_decimals),typeof(signed_payout_reservation_version) FROM requests WHERE id=?`, []string{"text", "text", "text", "text", "text", "text", "text", "nullable-text", "text", "text", "text", "text", "integer", "integer"}},
		{`SELECT typeof(id),typeof(request_id),typeof(tx_hash),typeof(from_address),typeof(to_address),typeof(value_wei),typeof(status),typeof(block_number),typeof(gas_used),typeof(created_at),typeof(updated_at),typeof(token_id),typeof(token_symbol),typeof(token_type),typeof(token_address),typeof(token_decimals) FROM transactions WHERE request_id=?`, []string{"integer", "text", "text", "text", "text", "text", "text", "integer", "integer", "text", "text", "text", "text", "text", "text", "integer"}},
		{`SELECT typeof(claim_id),typeof(tx_hash),typeof(signed_tx),typeof(nonce),typeof(sender_address),typeof(chain_id),typeof(prepared_at),typeof(resolved_at) FROM signed_transaction_attempts WHERE claim_id=?`, []string{"text", "text", "blob", "integer", "text", "integer", "text", "text"}},
		{`SELECT typeof(claim_id),typeof(campaign_id),typeof(token_id),typeof(reserved_token_wei),typeof(reserved_gas_wei),typeof(gas_spent_wei),typeof(gas_settled),typeof(created_at) FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, []string{"text", "text", "text", "text", "text", "text", "integer", "text"}},
	}
	for _, check := range checks {
		actual := make([]string, len(check.expected))
		targets := make([]any, len(actual))
		for i := range actual {
			targets[i] = &actual[i]
		}
		if err := tx.QueryRowContext(ctx, check.query, o.ClaimID).Scan(targets...); err != nil {
			return err
		}
		for i, expected := range check.expected {
			if expected == "nullable-text" && (actual[i] == "text" || actual[i] == "null") {
				continue
			}
			if actual[i] != expected {
				return errors.New("accounting evidence has invalid physical SQLite types")
			}
		}
	}
	var matches int
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM transactions WHERE lower(tx_hash)=lower(?)`, o.TransactionHash.Hex()).Scan(&matches); err != nil || matches != 1 {
		return errors.New("transaction hash has ambiguous ownership")
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE lower(tx_hash)=lower(?)`, o.TransactionHash.Hex()).Scan(&matches); err != nil || matches != 1 {
		return errors.New("signed hash has ambiguous ownership")
	}
	if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&matches); err != nil || matches != 0 {
		return errors.New("historical accounting blocked by unresolved RPC broadcast marker")
	}
	if err := rejectActiveReconciliationFence2925(ctx, tx); err != nil {
		return err
	}
	return nil
}

func accountingAuditShape6568(ctx context.Context, tx *sql.Tx, claimID string) error {
	var invalid int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM claim_accounting_audit_6568 WHERE claim_id=? AND (typeof(plan_sha256)<>'text' OR typeof(claim_id)<>'text' OR typeof(tx_hash)<>'text' OR typeof(operator)<>'text' OR typeof(plan_json)<>'text' OR typeof(before_sha256)<>'text' OR typeof(after_sha256)<>'text' OR typeof(created_at)<>'text')`, claimID).Scan(&invalid)
	if err != nil || invalid != 0 {
		return errors.New("accounting audit has invalid physical storage")
	}
	return nil
}
