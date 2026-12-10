package funding

import (
	"context"
	"errors"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

var ErrNotOwner = errors.New("campaign funding owner not authorized")
var ErrAlreadyCredited = errors.New("funding deposit already credited")
var ErrInsufficient = errors.New("campaign funding insufficient")

// Snapshot contains only owner-scoped values. No shared balances are ever
// described as owner credit. All amounts are base-10 integer strings (wei).
type Snapshot struct {
	DepositPolicy       *DepositPolicy6564 `json:"deposit_policy,omitempty"`
	CampaignID          string             `json:"campaign_id"`
	TokenID             string             `json:"token_id"`
	Enabled             bool               `json:"enabled"`
	BudgetWei           string             `json:"budget_wei"`
	PerClaimWei         string             `json:"per_claim_wei"`
	TokenCreditedWei    string             `json:"token_credited_wei"`
	TokenSpentWei       string             `json:"token_spent_wei"`
	TokenPendingWei     string             `json:"token_pending_wei"`
	TokenAvailableWei   string             `json:"token_available_wei"`
	GasCreditedWei      string             `json:"gas_credited_wei"`
	GasSpentWei         string             `json:"gas_spent_wei"`
	GasPendingWei       string             `json:"gas_pending_wei"`
	GasAvailableWei     string             `json:"gas_available_wei"`
	ClaimCountConfirmed int64              `json:"claims_confirmed"`
	ClaimCountPending   int64              `json:"claims_pending"`
	LatestDepositAt     *time.Time         `json:"latest_deposit_at,omitempty"`
	// Live solvency is checked separately. Credited funds do not imply that
	// their shared on-chain account still holds those funds.
	Solvent                     bool   `json:"solvent"`
	DistributorTokenBalanceWei  string `json:"distributor_token_balance_wei,omitempty"`
	DistributorNativeBalanceWei string `json:"distributor_native_balance_wei,omitempty"`
	CurrentGasPriceWei          string `json:"current_gas_price_wei,omitempty"`
	NextClaimGasCeilingWei      string `json:"next_claim_gas_ceiling_wei,omitempty"`
	AffordableClaims            string `json:"affordable_claims"`
	Status                      string `json:"status"`
}

// Repository is an actual sqlite-owned credit and reservation ledger.
// A deposit must never be accepted from an unsigned client-reported amount.
type Repository interface {
	FundingCampaign(context.Context, common.Address, string) (CampaignIdentity, error)
	FundingSnapshot(context.Context, common.Address, string) (Snapshot, error)
	CreditVerifiedFunding(context.Context, common.Address, string, string, Evidence) error
	FundingOutstandingTotals(context.Context) (*big.Int, error)
	FundingContractOutstanding6562(context.Context, common.Address) (*big.Int, error)
}

type CampaignIdentity struct {
	TokenEnabled  bool
	CampaignID    string
	TokenID       string
	Owner         common.Address
	TokenContract common.Address
	TokenType     string
	TokenSource   string
	PerClaimWei   *big.Int
	BudgetWei     *big.Int
	Enabled       bool
}

// GasQuote is attached by the application *before* acquiring the SQLite
// writer. A zero/missing quote never authorizes a funded token claim.
type gasQuoteKey struct{}

func WithGasQuote(ctx context.Context, ceiling *big.Int) context.Context {
	if ctx == nil || ceiling == nil {
		return ctx
	}
	return context.WithValue(ctx, gasQuoteKey{}, new(big.Int).Set(ceiling))
}
func GasQuote(ctx context.Context) *big.Int {
	if ctx == nil {
		return nil
	}
	n, ok := ctx.Value(gasQuoteKey{}).(*big.Int)
	if !ok || n == nil {
		return nil
	}
	return new(big.Int).Set(n)
}

// Receipt gas costs are attached after canonical rechecks by the watcher.
// This context is consumed atomically with the terminal SQLite transition.
type receiptGasKey struct{}
type receiptGasValue struct {
	price   *big.Int
	gasUsed uint64
}

func WithReceiptGas(ctx context.Context, gasPrice *big.Int, gasUsed uint64) context.Context {
	if ctx == nil || gasPrice == nil {
		return ctx
	}
	return context.WithValue(ctx, receiptGasKey{}, receiptGasValue{new(big.Int).Set(gasPrice), gasUsed})
}
func ReceiptGas(ctx context.Context) (*big.Int, uint64) {
	if ctx == nil {
		return nil, 0
	}
	n, ok := ctx.Value(receiptGasKey{}).(receiptGasValue)
	if !ok || n.price == nil {
		return nil, 0
	}
	return new(big.Int).Set(n.price), n.gasUsed
}
