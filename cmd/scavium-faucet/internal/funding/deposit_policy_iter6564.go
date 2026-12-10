package funding

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// DepositPolicy6564 is an authenticated, short-lived transfer *instruction*.
// It never confers spending authority, reserves funds or guarantees gas prices.
type DepositPolicy6564 struct {
	ChainID                   string `json:"chain_id"`
	CampaignID                string `json:"campaign_id"`
	TokenID                   string `json:"token_id"`
	TokenContract             string `json:"token_contract"`
	ERC20Recipient            string `json:"erc20_recipient"`
	SCVRecipient              string `json:"scv_recipient"`
	MinCanonicalConfirmations uint64 `json:"min_canonical_confirmations"`
	CanCreditERC20            bool   `json:"can_credit_erc20"`
	CanCreditSCV              bool   `json:"can_credit_scv"`
	DirectTransfersOnly       bool   `json:"direct_transfers_only"`
	Revision                  string `json:"revision"`
	ExpiresAt                 string `json:"expires_at"`
}

var ErrPolicyStale = errors.New("funding deposit policy stale")

const policyTTL6564 = 2 * time.Minute

func (p *Processor) policyFor6564(ctx context.Context, c CampaignIdentity) (*DepositPolicy6564, error) {
	if err := p.require(); err != nil {
		return nil, err
	}
	chain, err := p.RPC.ChainID(ctx)
	if err != nil {
		return nil, err
	}
	if chain == nil || !chain.IsInt64() || chain.Int64() != p.ChainID {
		return nil, fmt.Errorf("deposit policy chain mismatch")
	}
	if c.TokenType != "erc20" || c.TokenSource != "wallet_registration" ||
		c.TokenContract == (common.Address{}) || c.Owner == (common.Address{}) {
		return nil, ErrInvalidDeposit
	}
	// Revision binds every transfer-critical field, including a future signer
	// or token contract rotation, as well as the token's operational status.
	material := strings.Join([]string{
		"SCAVIUM-FAUCET-OWNER-FUNDING-6564-v1",
		strconv.FormatInt(p.ChainID, 10), c.CampaignID, c.TokenID,
		c.Owner.Hex(), c.TokenContract.Hex(), p.Distributor.Hex(),
		strconv.FormatUint(p.Confirmations, 10),
		strconv.FormatBool(c.TokenEnabled),
	}, "|")
	digest := sha256.Sum256([]byte(material))
	return &DepositPolicy6564{
		ChainID:                   strconv.FormatInt(p.ChainID, 10),
		CampaignID:                c.CampaignID,
		TokenID:                   c.TokenID,
		TokenContract:             c.TokenContract.Hex(),
		ERC20Recipient:            p.Distributor.Hex(),
		SCVRecipient:              p.Distributor.Hex(),
		MinCanonicalConfirmations: p.Confirmations,
		CanCreditERC20:            c.TokenEnabled,
		CanCreditSCV:              c.TokenEnabled,
		DirectTransfersOnly:       true,
		Revision:                  "sha256:" + hex.EncodeToString(digest[:]),
		ExpiresAt:                 time.Now().UTC().Add(policyTTL6564).Format(time.RFC3339Nano),
	}, nil
}

func (p *Processor) ValidateFundingPolicy6564(ctx context.Context, c CampaignIdentity, revision, expiry string) error {
	// No revision: older Wallet clients remain compatible, but the server
	// still validates the actual recipient/contract/chain on every receipt.
	if revision == "" && expiry == "" {
		return nil
	}
	if revision == "" || expiry == "" {
		return ErrPolicyStale
	}
	until, err := time.Parse(time.RFC3339Nano, expiry)
	if err != nil || !time.Now().UTC().Before(until) || until.After(time.Now().UTC().Add(policyTTL6564+time.Second*5)) {
		return ErrPolicyStale
	}
	current, err := p.policyFor6564(ctx, c)
	if err != nil {
		return err
	}
	if !current.CanCreditERC20 || !current.CanCreditSCV || current.Revision != revision {
		return ErrPolicyStale
	}
	return nil
}
