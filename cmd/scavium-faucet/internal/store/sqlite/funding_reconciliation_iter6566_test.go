package sqlite

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"

	"github.com/ethereum/go-ethereum/common"
)

const observedHash6566 = "0x98280213961bda90705b8d9083940413265bb46e639770b6fd8faef7be984122"

func reconciliationStore6566(t *testing.T) (*Store, common.Address, func(string) (string, string), domain.Campaign) {
	t.Helper()
	s, _, err := openDurableTestFixture6568_1(t, "reconcile6566.sqlite")
	if err != nil {
		t.Fatal(err)
	}
	owner, challenge, campaign := ownerPilotFixture6561(t, s)
	campaign.ID = "sctest1-pilot-1"
	id, sig := challenge("reconcile-campaign-6566")
	if err := s.RunOwnerCampaignWalletMutation(context.Background(), owner, id, sig, func(ctx context.Context) error {
		_, e := s.CreateOwnerCampaignWithAudit(ctx, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	return s, owner, challenge, campaign
}

func evidence6566(owner common.Address, campaign domain.Campaign, asset string, hash common.Hash) funding.Evidence {
	amount := big.NewInt(2000000000000000000)
	if asset == "scv" {
		amount = big.NewInt(600000000)
	}
	return funding.Evidence{
		TxHash: hash, CampaignID: campaign.ID, TokenID: campaign.TokenID, Asset: asset,
		Amount: amount, Owner: owner, ChainID: 1987374788, BlockNumber: 9195186,
		BlockHash:   common.HexToHash("0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8"),
		Distributor: common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4"),
	}
}

func TestIter6566SQLiteReconcileERC20SCVAndGlobalConflicts(t *testing.T) {
	for _, asset := range []string{"erc20", "scv"} {
		t.Run(asset, func(t *testing.T) {
			ctx := context.Background()
			s, owner, challenge, campaign := reconciliationStore6566(t)
			hash := common.HexToHash(observedHash6566)
			uncredited, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, asset, hash, 1987374788)
			if err != nil || uncredited.Status != "not_credited" || uncredited.CreditedAmountWei != "0" || uncredited.TxHash != observedHash6566 || uncredited.ChainID != "1987374788" || uncredited.TokenID != "sctest1" || uncredited.OwnerAddress != owner.Hex() {
				t.Fatalf("initial authority: %+v %v", uncredited, err)
			}
			foreign := common.HexToAddress("0x3333333333333333333333333333333333333333")
			if _, err := s.ReconcileFundingDeposit6566(ctx, foreign, campaign.ID, asset, hash, 1987374788); !errors.Is(err, funding.ErrNotOwner) {
				t.Fatalf("foreign owner: %v", err)
			}
			if _, err := s.ReconcileFundingDeposit6566(ctx, owner, "unknown-6566", asset, hash, 1987374788); !errors.Is(err, domain.ErrNotFound) {
				t.Fatalf("missing campaign: %v", err)
			}
			id, sig := challenge("reconcile-credit-" + asset)
			e := evidence6566(owner, campaign, asset, hash)
			if err := s.CreditVerifiedFunding(ctx, owner, id, sig, e); err != nil {
				t.Fatal(err)
			}
			before, err := s.FundingSnapshot(ctx, owner, campaign.ID)
			if err != nil {
				t.Fatal(err)
			}
			for k := 0; k < 2; k++ {
				credited, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, asset, hash, 1987374788)
				if err != nil || credited.Status != "credited" || credited.CreditedAmountWei != e.Amount.String() {
					t.Fatalf("durable credit: %+v %v", credited, err)
				}
			}
			wrongAsset := "scv"
			if asset == "scv" {
				wrongAsset = "erc20"
			}
			if _, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, wrongAsset, hash, 1987374788); !errors.Is(err, funding.ErrDepositAttributionConflict6566) {
				t.Fatalf("cross asset: %v", err)
			}
			if _, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, asset, hash, 1987374789); !errors.Is(err, funding.ErrDepositAttributionConflict6566) {
				t.Fatalf("cross chain: %v", err)
			}
			otherCampaign := campaign
			otherCampaign.ID = "sctest1-pilot-2"
			id, sig = challenge("reconcile-other-campaign-" + asset)
			if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(c context.Context) error {
				_, e := s.CreateOwnerCampaignWithAudit(c, owner, otherCampaign, owner.Hex())
				return e
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := s.ReconcileFundingDeposit6566(ctx, owner, otherCampaign.ID, asset, hash, 1987374788); !errors.Is(err, funding.ErrDepositAttributionConflict6566) {
				t.Fatalf("cross campaign: %v", err)
			}
			id, sig = challenge("reconcile-replay-" + asset)
			if err := s.CreditVerifiedFunding(ctx, owner, id, sig, e); !errors.Is(err, funding.ErrAlreadyCredited) {
				t.Fatalf("replay allowed: %v", err)
			}
			after, err := s.FundingSnapshot(ctx, owner, campaign.ID)
			if err != nil || before.TokenCreditedWei != after.TokenCreditedWei || before.GasCreditedWei != after.GasCreditedWei || after.Enabled {
				t.Fatalf("reconciliation mutated finance: %+v %+v %v", before, after, err)
			}
		})
	}
}

func TestIter6566SQLiteReconcileBadLedgerAndUnavailableFailClosed(t *testing.T) {
	ctx := context.Background()
	s, owner, challenge, campaign := reconciliationStore6566(t)
	hash := common.HexToHash(observedHash6566)
	id, sig := challenge("reconcile-corrupt-6566")
	if err := s.CreditVerifiedFunding(ctx, owner, id, sig, evidence6566(owner, campaign, "erc20", hash)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE owner_campaign_funding_deposits_6562 SET block_hash=? WHERE tx_hash=?`, "corrupt", observedHash6566); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, "erc20", hash, 1987374788); !errors.Is(err, funding.ErrDepositLedgerInconsistent6566) {
		t.Fatalf("corruption reported as credit/absence: %v", err)
	}
	// A global query failure must never turn into not_credited.
	if _, err := s.db.ExecContext(ctx, `DROP TABLE owner_campaign_funding_deposits_6562`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, "erc20", hash, 1987374788); err == nil {
		t.Fatalf("missing table reported as %+v", got)
	}
}

func TestIter6566SQLiteReconcileCaseVariantGlobalUniqueness(t *testing.T) {
	ctx := context.Background()
	s, owner, challenge, campaign := reconciliationStore6566(t)
	hash := common.HexToHash(observedHash6566)
	id, sig := challenge("case-credit-6566")
	if err := s.CreditVerifiedFunding(ctx, owner, id, sig, evidence6566(owner, campaign, "erc20", hash)); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO owner_campaign_funding_deposits_6562 (tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at) SELECT ?,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=?`, "0x"+strings.ToUpper(observedHash6566[2:]), observedHash6566)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, "erc20", hash, 1987374788); !errors.Is(err, funding.ErrDepositLedgerInconsistent6566) {
		t.Fatalf("ambiguous global hash accepted: %v", err)
	}
}

func TestIter6566SQLiteReconcileConcurrentCreditSnapshot(t *testing.T) {
	s, owner, challenge, campaign := reconciliationStore6566(t)
	hash := common.HexToHash(observedHash6566)
	id, sig := challenge("concurrent-credit-6566")
	// The concurrency budget starts only after durable fixture and proof preparation.
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	start := make(chan struct{})
	errCh := make(chan error, 4)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			result, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, "erc20", hash, 1987374788)
			if err != nil {
				errCh <- err
				return
			}
			if result.Status == "credited" && result.CreditedAmountWei == "2000000000000000000" {
				return
			}
			if result.Status == "not_credited" && result.CreditedAmountWei == "0" {
				return
			}
			errCh <- errors.New("torn read of credit and amount")
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		if err := s.CreditVerifiedFunding(ctx, owner, id, sig, evidence6566(owner, campaign, "erc20", hash)); err != nil {
			errCh <- err
		}
	}()
	close(start)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent read/write: %v", err)
	}
	// Final verification has its own bounded read budget, independent of the race.
	finalCtx, finalCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer finalCancel()
	got, err := s.ReconcileFundingDeposit6566(finalCtx, owner, campaign.ID, "erc20", hash, 1987374788)
	if err != nil || got.Status != "credited" || got.CreditedAmountWei != "2000000000000000000" {
		t.Fatalf("final credit: %+v %v", got, err)
	}
}

func TestIter6566SQLiteReconcileMissingGlobalPrimaryKeyCannotClaimAbsence(t *testing.T) {
	ctx := context.Background()
	s, owner, _, campaign := reconciliationStore6566(t)
	hash := common.HexToHash(observedHash6566)
	if _, err := s.db.ExecContext(ctx, `DROP TABLE owner_campaign_funding_deposits_6562`); err != nil {
		t.Fatal(err)
	}
	// Deliberate corrupted replacement: no PRIMARY KEY / global uniqueness.
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE owner_campaign_funding_deposits_6562(tx_hash TEXT, campaign_id TEXT)`); err != nil {
		t.Fatal(err)
	}
	result, err := s.ReconcileFundingDeposit6566(ctx, owner, campaign.ID, "erc20", hash, 1987374788)
	if !errors.Is(err, funding.ErrDepositLedgerInconsistent6566) {
		t.Fatalf("no PK incorrectly reported %+v err=%v", result, err)
	}
}
