package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter6562OwnerFundingAtomicDepositAndIsolation(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "owner-funding.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	owner, challenge, campaign := ownerPilotFixture6561(t, s)
	id, sig := challenge("fnd-create-campaign-6562")
	if err = s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(c context.Context) error {
		_, e := s.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	identity, err := s.FundingCampaign(ctx, owner, campaign.ID)
	if err != nil || identity.TokenContract == (common.Address{}) || identity.PerClaimWei.Cmp(big.NewInt(1_000_000_000_000_000_000)) != 0 {
		t.Fatalf("identity=%+v err=%v", identity, err)
	}
	other := common.HexToAddress("0x3333333333333333333333333333333333333333")
	if _, err = s.FundingCampaign(ctx, other, campaign.ID); !errors.Is(err, funding.ErrNotOwner) {
		t.Fatalf("cross-owner identity: %v", err)
	}
	snap, err := s.FundingSnapshot(ctx, owner, campaign.ID)
	if err != nil || snap.TokenAvailableWei != "0" || snap.GasAvailableWei != "0" {
		t.Fatalf("unfunded=%+v %v", snap, err)
	}
	e := funding.Evidence{TxHash: common.HexToHash("0x111"), CampaignID: campaign.ID, TokenID: campaign.TokenID, Asset: "erc20", Amount: big.NewInt(2_000_000_000_000_000_000), Owner: owner, Distributor: common.HexToAddress("0x5555555555555555555555555555555555555555"), ChainID: 1987374788, BlockNumber: 30, BlockHash: common.HexToHash("0xabc")}
	id, sig = challenge("fnd-token-deposit-6562")
	if err = s.CreditVerifiedFunding(ctx, owner, id, sig, e); err != nil {
		t.Fatal(err)
	}
	if _, err = s.GetWalletChallenge(ctx, id, owner, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
		t.Fatalf("reusable challenge: %v", err)
	}
	id, sig = challenge("fnd-duplicate-deposit-6562")
	if err = s.CreditVerifiedFunding(ctx, owner, id, sig, e); !errors.Is(err, funding.ErrAlreadyCredited) {
		t.Fatalf("double credit: %v", err)
	}
	if _, err = s.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
		t.Fatalf("rejected duplicate consumed challenge: %v", err)
	}
	gas := e
	gas.TxHash = common.HexToHash("0x222")
	gas.Asset = "scv"
	gas.Amount = big.NewInt(600_000_000)
	id, sig = challenge("fnd-gas-deposit-6562")
	if err = s.CreditVerifiedFunding(ctx, owner, id, sig, gas); err != nil {
		t.Fatal(err)
	}
	snap, err = s.FundingSnapshot(ctx, owner, campaign.ID)
	if err != nil || snap.TokenAvailableWei != "2000000000000000000" || snap.GasAvailableWei != "600000000" || snap.Status != "credited_unverified_balance" {
		t.Fatalf("snapshot=%+v err=%v", snap, err)
	}
	total, err := s.FundingOutstandingTotals(ctx)
	if err != nil || total.Cmp(gas.Amount) != 0 {
		t.Fatalf("gas escrow=%v %v", total, err)
	}
	token, err := s.FundingContractOutstanding6562(ctx, identity.TokenContract)
	if err != nil || token.Cmp(e.Amount) != 0 {
		t.Fatalf("token escrow=%v %v", token, err)
	}
	// The claim reservation is evaluated under BEGIN IMMEDIATE; without a
	// real positive campaign and bound gas quote it refuses wallet tokens.
	if _, err := s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id=?`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, `BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	fundedClaim := domain.Claim{ID: "funded-claim-6562", TokenID: "sctest1", CampaignID: campaign.ID, AmountWei: big.NewInt(1000000000000000000)}
	managed, err := s.reserveOwnerClaim6562(ctx, conn, fundedClaim)
	if !managed || !errors.Is(err, funding.ErrInsufficient) {
		t.Fatalf("missing gas quote accepted: managed=%v err=%v", managed, err)
	}
	fundedCtx := funding.WithGasQuote(ctx, big.NewInt(300000000))
	managed, err = s.reserveOwnerClaim6562(fundedCtx, conn, fundedClaim)
	if !managed || err != nil {
		t.Fatalf("funded reservation: managed=%v err=%v", managed, err)
	}
	fundedClaim.CampaignID = ""
	_, err = s.reserveOwnerClaim6562(fundedCtx, conn, fundedClaim)
	if !errors.Is(err, funding.ErrInsufficient) {
		t.Fatalf("unscoped claim accepted: %v", err)
	}
	if _, err = conn.ExecContext(ctx, `ROLLBACK`); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	// A native payout cannot consume the campaign's prepaid gas, independently
	// of the request intake path.
	native := domain.Claim{ID: "other-native", TokenType: domain.TokenTypeNative, AmountWei: big.NewInt(1)}
	if err = s.AuthorizePayoutFunding6562(ctx, native, big.NewInt(1), new(big.Int).Add(gas.Amount, big.NewInt(1)), nil); !errors.Is(err, funding.ErrInsufficient) {
		t.Fatalf("native spent reserved gas: %v", err)
	}
	if err = s.AuthorizePayoutFunding6562(ctx, native, big.NewInt(1), new(big.Int).Add(gas.Amount, big.NewInt(2)), nil); err != nil {
		t.Fatalf("native cannot use unreserved gas: %v", err)
	}
	// On the same contract, a legacy payout must not spend any owner credit.
	legacy := domain.Claim{ID: "legacy-token", TokenID: "other-token", TokenType: domain.TokenTypeERC20, TokenAddress: identity.TokenContract, AmountWei: big.NewInt(1)}
	if err = s.AuthorizePayoutFunding6562(ctx, legacy, big.NewInt(1), new(big.Int).Add(gas.Amount, big.NewInt(10)), e.Amount); !errors.Is(err, funding.ErrInsufficient) {
		t.Fatalf("legacy spent reserved ERC20: %v", err)
	}
}

func TestIter6562InvalidMoneyAndSharedLedger(t *testing.T) {
	for _, x := range []string{"", "-1", "1.5", "1e8", "00", "01", " 1", "1844674407370955161618446744073709551616184467440737095516161844674407370955161618446744073709551616"} {
		if _, err := positiveDecimal6562(x); err == nil {
			t.Fatalf("accepted nonexact money %q", x)
		}
	}
	if n, e := positiveDecimal6562("2000000000000000000"); e != nil || n.String() != "2000000000000000000" {
		t.Fatalf("exact integer %v %v", n, e)
	}
}
