package funding

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// BalanceReader contains only read-only chain capabilities. A Processor does
// not hold a signer or any capability to broadcast or move funds.
type BalanceReader interface {
	BalanceAt(context.Context, common.Address, *big.Int) (*big.Int, error)
	SuggestGasPrice(context.Context) (*big.Int, error)
	CallContract(context.Context, ethereum.CallMsg, *big.Int) ([]byte, error)
}

type Processor struct {
	Repo          Repository
	RPC           ChainReader
	Balances      BalanceReader
	Distributor   common.Address
	ChainID       int64
	Confirmations uint64
	MinGasPrice   *big.Int
}

func NewProcessor(repo Repository, rpc ChainReader, balances BalanceReader, distributor common.Address, chainID int64, confirmations uint64, minGasPrice *big.Int) *Processor {
	p := &Processor{Repo: repo, RPC: rpc, Balances: balances, Distributor: distributor, ChainID: chainID, Confirmations: confirmations}
	if minGasPrice != nil {
		p.MinGasPrice = new(big.Int).Set(minGasPrice)
	}
	return p
}
func (p *Processor) require() error {
	if p == nil || p.Repo == nil || p.RPC == nil || p.Balances == nil || p.Distributor == (common.Address{}) || p.ChainID <= 0 {
		return errors.New("funding verifier unavailable")
	}
	return nil
}

// PriceQuote returns a conservative per-claim reservation at current legacy
// price. The sender must recheck the *actual* suggested price before signing.
func (p *Processor) PriceQuote(ctx context.Context) (*big.Int, error) {
	if err := p.require(); err != nil {
		return nil, err
	}
	n, err := p.Balances.SuggestGasPrice(ctx)
	if err != nil {
		return nil, err
	}
	if n == nil || n.Sign() <= 0 || n.BitLen() > 256 {
		return nil, fmt.Errorf("invalid gas price")
	}
	if p.MinGasPrice != nil && n.Cmp(p.MinGasPrice) < 0 {
		n = new(big.Int).Set(p.MinGasPrice)
	}
	price := new(big.Int).Set(n)
	return price.Mul(price, big.NewInt(300000)), nil // 3x 100000 gas units
}
func (p *Processor) Read(ctx context.Context, owner common.Address, id string) (Snapshot, error) {
	if err := p.require(); err != nil {
		return Snapshot{}, err
	}
	identity, err := p.Repo.FundingCampaign(ctx, owner, id)
	if err != nil {
		return Snapshot{}, err
	}
	if identity.TokenType != "erc20" || identity.TokenSource != "wallet_registration" {
		return Snapshot{}, ErrInvalidDeposit
	}
	policy, err := p.policyFor6564(ctx, identity)
	if err != nil {
		return Snapshot{}, err
	}
	snap, err := p.Repo.FundingSnapshot(ctx, owner, id)
	if err != nil {
		return snap, err
	}
	quote, err := p.PriceQuote(ctx)
	if err != nil {
		return snap, err
	}
	native, err := p.Balances.BalanceAt(ctx, p.Distributor, nil)
	if err != nil {
		return snap, err
	}
	token, err := balanceOf(ctx, p.Balances, identity.TokenContract, p.Distributor)
	if err != nil {
		return snap, err
	}
	if native == nil || native.Sign() < 0 || token == nil || token.Sign() < 0 {
		return snap, fmt.Errorf("invalid on-chain balance")
	}
	allGas, err := p.Repo.FundingOutstandingTotals(ctx)
	if err != nil {
		return snap, err
	}
	allToken, err := p.Repo.FundingContractOutstanding6562(ctx, identity.TokenContract)
	if err != nil {
		return snap, err
	}
	snap.DepositPolicy = policy
	snap.DistributorTokenBalanceWei = token.String()
	snap.DistributorNativeBalanceWei = native.String()
	snap.NextClaimGasCeilingWei = quote.String()
	// CurrentGasPriceWei is the actual suggested price for a single 100k tx;
	// Quote is buffered by 3. If floor is in use, the quotient reflects it.
	snap.CurrentGasPriceWei = new(big.Int).Div(new(big.Int).Set(quote), big.NewInt(300000)).String()
	snap.Solvent = token.Cmp(allToken) >= 0 && native.Cmp(allGas) >= 0
	tokAvail, _ := positiveInteger(snap.TokenAvailableWei)
	gasAvail, _ := positiveInteger(snap.GasAvailableWei)
	max := new(big.Int)
	if identity.PerClaimWei.Sign() > 0 {
		max.Div(tokAvail, identity.PerClaimWei)
	}
	gasCount := new(big.Int).Div(gasAvail, quote)
	if max.Cmp(gasCount) > 0 {
		max = gasCount
	}
	// Logical campaign budget is an independent cap, not credited token.
	spent, _ := positiveInteger(snap.TokenSpentWei)
	pending, _ := positiveInteger(snap.TokenPendingWei)
	logicalRemain := new(big.Int).Sub(identity.BudgetWei, new(big.Int).Add(spent, pending))
	if logicalRemain.Sign() < 0 {
		logicalRemain.SetInt64(0)
	}
	budgetCount := new(big.Int).Div(logicalRemain, identity.PerClaimWei)
	if max.Cmp(budgetCount) > 0 {
		max = budgetCount
	}
	if !snap.Solvent {
		max.SetInt64(0)
		snap.Status = "shared_balance_insolvent"
	} else if max.Sign() > 0 {
		snap.Status = "funded"
	} else if snap.Status == "credited_unverified_balance" {
		snap.Status = "insufficient_for_next_claim"
	}
	snap.AffordableClaims = max.String()
	return snap, nil
}

func positiveInteger(text string) (*big.Int, error) {
	if text == "" {
		return nil, fmt.Errorf("empty")
	}
	n, ok := new(big.Int).SetString(text, 10)
	if !ok || n.Sign() < 0 {
		return nil, fmt.Errorf("invalid")
	}
	return n, nil
}

func (p *Processor) Register(ctx context.Context, owner common.Address, id, challengeID, signature string, txHash common.Hash, asset string) (Snapshot, error) {
	return p.RegisterWithPolicy6564(ctx, owner, id, challengeID, signature, txHash, asset, "", "")
}

// RegisterWithPolicy6564 optionally rejects stale, rotated transfer instructions.
// A missing revision is accepted for legacy Wallet compatibility, while actual
// chain evidence is always checked against the currently active distributor.
func (p *Processor) RegisterWithPolicy6564(ctx context.Context, owner common.Address, id, challengeID, signature string, txHash common.Hash, asset, revision, expiry string) (Snapshot, error) {
	if err := p.require(); err != nil {
		return Snapshot{}, depositFailure("deposit.input", "invalid_input", err)
	}
	if asset != "erc20" && asset != "scv" || txHash == (common.Hash{}) || strings.TrimSpace(challengeID) == "" || strings.TrimSpace(signature) == "" {
		return Snapshot{}, depositFailure("deposit.input", "invalid_input", ErrInvalidDeposit)
	}
	campaign, err := p.Repo.FundingCampaign(ctx, owner, id)
	if err != nil {
		return Snapshot{}, depositFailure("campaign.read", "campaign_unavailable", err)
	}
	if campaign.TokenType != "erc20" || campaign.TokenSource != "wallet_registration" || !campaign.TokenEnabled {
		return Snapshot{}, depositFailure("campaign.read", "token_not_eligible", ErrInvalidDeposit)
	}
	if err := p.ValidateFundingPolicy6564(ctx, campaign, revision, expiry); err != nil {
		return Snapshot{}, depositFailure("policy.validate", "policy_unavailable", err)
	}
	evidence, err := VerifyDeposit(ctx, p.RPC, txHash, p.ChainID, p.Confirmations, owner, p.Distributor, campaign.TokenContract, id, campaign.TokenID, asset)
	if err != nil {
		return Snapshot{}, err
	}
	if err := p.Repo.CreditVerifiedFunding(ctx, owner, challengeID, signature, evidence); err != nil {
		return Snapshot{}, depositFailure("credit.commit", "credit_failed", err)
	}
	// Credit has committed at this point. A subsequent RPC outage must not
	// turn the response into an ambiguous 503 that prompts a second deposit.
	if live, err := p.Read(ctx, owner, id); err == nil {
		return live, nil
	}
	snapshot, err := p.Repo.FundingSnapshot(ctx, owner, id)
	if err != nil {
		return Snapshot{CampaignID: id, TokenID: campaign.TokenID, Status: "credited_chain_snapshot_pending", Solvent: false, AffordableClaims: "0"}, nil
	}
	snapshot.Status = "credited_chain_snapshot_pending"
	snapshot.Solvent = false
	snapshot.AffordableClaims = "0"
	return snapshot, nil
}

// Static interface witnesses, keeping verifier read-only by construction.
var _ = types.ReceiptStatusSuccessful

func balanceOf(ctx context.Context, rpc BalanceReader, token, holder common.Address) (*big.Int, error) {
	if token == (common.Address{}) {
		return nil, ErrInvalidDeposit
	}
	data := make([]byte, 36)
	copy(data, []byte{0x70, 0xa0, 0x82, 0x31})
	copy(data[16:], holder.Bytes())
	raw, err := rpc.CallContract(ctx, ethereum.CallMsg{To: &token, Data: data}, nil)
	if err != nil {
		return nil, err
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if len(raw) != 32 {
		return nil, fmt.Errorf("invalid balanceOf response")
	}
	return new(big.Int).SetBytes(raw), nil
}
