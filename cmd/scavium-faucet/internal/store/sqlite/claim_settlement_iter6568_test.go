package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

type fundedFixture6568 struct {
	s        *Store
	path     string
	owner    common.Address
	campaign string
	claim    domain.Claim
	signed   *types.Transaction
	rpc      *reconciliationRPC86
}

func fundedClaimFixture6568(t *testing.T, sent bool) fundedFixture6568 {
	t.Helper()
	return fundedClaimFixturePrepared6568(t, sent, true)
}

// The integrated worker test starts queued and lets its synthetic signed
// sender create the journal; component recovery fixtures start prepared.
func fundedClaimFixturePrepared6568(t *testing.T, sent, prepared bool) fundedFixture6568 {
	t.Helper()
	ctx := context.Background()
	f := fundedFixture6568{path: filepath.Join(t.TempDir(), "accounting-6568.sqlite")}
	var err error
	f.s, err = Open(f.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.s.Close() })
	owner, challenge, campaign := ownerPilotFixture6561(t, f.s)
	f.owner, f.campaign = owner, campaign.ID
	id, sig := challenge("fnd-create-campaign-6568")
	if err = f.s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(c context.Context) error {
		_, e := f.s.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	identity, err := f.s.FundingCampaign(ctx, owner, campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	from := crypto.PubkeyToAddress(key.PublicKey)
	for i, asset := range []string{"erc20", "scv"} {
		value := big.NewInt(2_000_000_000_000_000_000)
		if asset == "scv" {
			value = big.NewInt(600_000_000)
		}
		id, sig = challenge("deposit-6568-" + asset)
		e := funding.Evidence{TxHash: common.BigToHash(big.NewInt(int64(i + 1))), CampaignID: campaign.ID, TokenID: campaign.TokenID, Asset: asset, Amount: value, Owner: owner, Distributor: from, ChainID: 1987374788, BlockNumber: 30, BlockHash: common.HexToHash("0xabc")}
		if err = f.s.CreditVerifiedFunding(ctx, owner, id, sig, e); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = f.s.db.ExecContext(ctx, `UPDATE campaigns SET enabled=1 WHERE id=?`, campaign.ID); err != nil {
		t.Fatal(err)
	}
	f.claim = domain.Claim{ID: "funded-6568", Address: common.HexToAddress("0x3333333333333333333333333333333333333333"), TokenID: campaign.TokenID, TokenSymbol: "SCTEST1", TokenType: domain.TokenTypeERC20, TokenAddress: identity.TokenContract, TokenDecimals: 18, AmountWei: big.NewInt(1_000_000_000_000_000_000), CampaignID: campaign.ID}
	now := formatTime(time.Now().UTC().Add(-time.Second))
	initialStatus := "sending"
	if !prepared {
		initialStatus = "queued"
	}
	_, err = f.s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,token_id,token_symbol,token_type,token_address,token_decimals,campaign_id,signed_payout_reservation_version,idempotency_key,created_at,updated_at)
VALUES(?,?,?,?,?,?,?,?,?,?,1,'wallet-idempotency-6568',?,?)`, f.claim.ID, f.claim.Address.Hex(), f.claim.AmountWei.String(), initialStatus, f.claim.TokenID, f.claim.TokenSymbol, string(f.claim.TokenType), f.claim.TokenAddress.Hex(), 18, campaign.ID, now, now)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.s.db.ExecContext(ctx, `INSERT INTO owner_campaign_funding_claims_6562(claim_id,campaign_id,token_id,reserved_token_wei,reserved_gas_wei,created_at) VALUES(?,?,?,?,'300000000',?)`, f.claim.ID, campaign.ID, campaign.TokenID, f.claim.AmountWei.String(), now)
	if err != nil {
		t.Fatal(err)
	}
	data := make([]byte, 68)
	copy(data, []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], f.claim.Address.Bytes())
	f.claim.AmountWei.FillBytes(data[36:68])
	f.signed, err = types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2310, GasPrice: big.NewInt(1000), Gas: 300000, To: &f.claim.TokenAddress, Value: new(big.Int), Data: data}), types.NewEIP155Signer(big.NewInt(1987374788)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := f.signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if prepared {
		if err = f.s.PrepareSignedTransaction(ctx, f.claim.ID, f.signed.Hash(), raw, f.signed.Nonce(), from, 1987374788); err != nil {
			t.Fatal(err)
		}
	}
	header := &types.Header{Number: big.NewInt(9244591)}
	receipt := &types.Receipt{Type: types.LegacyTxType, Status: types.ReceiptStatusSuccessful, TxHash: f.signed.Hash(), BlockHash: header.Hash(), BlockNumber: big.NewInt(9244591), GasUsed: 51527, CumulativeGasUsed: 51527, EffectiveGasPrice: big.NewInt(1000)}
	receipt.Logs = []*types.Log{{Address: f.claim.TokenAddress, Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(from.Bytes()), common.BytesToHash(f.claim.Address.Bytes())}, Data: common.LeftPadBytes(f.claim.AmountWei.Bytes(), 32), TxHash: f.signed.Hash(), BlockHash: header.Hash(), BlockNumber: 9244591}}
	f.rpc = &reconciliationRPC86{chainID: 1987374788, height: 9244925, header: header, receipt: receipt}
	if sent {
		now := time.Now().UTC()
		payment := domain.Transaction{Hash: f.signed.Hash(), From: from, To: f.claim.Address, TokenID: f.claim.TokenID, TokenSymbol: f.claim.TokenSymbol, TokenType: f.claim.TokenType, TokenAddress: f.claim.TokenAddress, TokenDecimals: f.claim.TokenDecimals, ValueWei: f.claim.AmountWei, Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
		if err = f.s.Ack(ctx, f.claim.ID, payment); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func assertFundedSettlement6568(t *testing.T, f fundedFixture6568, confirmed bool) {
	t.Helper()
	snap, err := f.s.FundingSnapshot(context.Background(), f.owner, f.campaign)
	if err != nil {
		t.Fatal(err)
	}
	if snap.GasSpentWei != "51527000" || snap.GasAvailableWei != "548473000" || snap.GasPendingWei != "0" || snap.ClaimCountPending != 0 {
		t.Fatalf("gas accounting: %+v", snap)
	}
	if confirmed && (snap.TokenSpentWei != "1000000000000000000" || snap.TokenAvailableWei != "1000000000000000000" || snap.ClaimCountConfirmed != 1) {
		t.Fatalf("token accounting: %+v", snap)
	}
	var spent, token, to, value, key string
	var settled int
	if err = f.s.db.QueryRow(`SELECT gas_spent_wei,gas_settled FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, f.claim.ID).Scan(&spent, &settled); err != nil || spent != "51527000" || settled != 1 {
		t.Fatalf("gas=%s settled=%d %v", spent, settled, err)
	}
	if err = f.s.db.QueryRow(`SELECT token_id,to_address,value_wei FROM transactions WHERE request_id=?`, f.claim.ID).Scan(&token, &to, &value); err != nil || token != f.claim.TokenID || to != f.claim.Address.Hex() || value != f.claim.AmountWei.String() {
		t.Fatalf("payment %s/%s/%s %v", token, to, value, err)
	}
	if err = f.s.db.QueryRow(`SELECT idempotency_key FROM requests WHERE id=?`, f.claim.ID).Scan(&key); err != nil || key != "wallet-idempotency-6568" {
		t.Fatal("idempotency changed", err)
	}
	if f.rpc.sends != 0 {
		t.Fatal("settlement retransmitted")
	}
}

func TestIter6568FundedConfirmationAndFailurePaths(t *testing.T) {
	for _, mode := range []string{"observed-confirm", "legacy-confirm", "observed-fail", "legacy-fail"} {
		t.Run(mode, func(t *testing.T) {
			f := fundedClaimFixture6568(t, true)
			ctx := funding.WithReceiptGas(context.Background(), big.NewInt(1000), 51527)
			var err error
			switch mode {
			case "observed-confirm":
				err = f.s.ConfirmObservedTransaction642(ctx, f.claim.ID, f.signed.Hash(), 9244591, 51527)
			case "legacy-confirm":
				err = f.s.ConfirmTransaction(ctx, f.claim.ID, 9244591, 51527)
			case "observed-fail":
				err = f.s.FailObservedTransaction642(ctx, f.claim.ID, f.signed.Hash(), "reverted")
			case "legacy-fail":
				err = f.s.FailTransaction(ctx, f.claim.ID, "reverted")
			}
			if err != nil {
				t.Fatal(err)
			}
			assertFundedSettlement6568(t, f, mode == "observed-confirm" || mode == "legacy-confirm")
			tx, err := f.s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if err = settleOwnerGas6568(ctx, tx, f.claim.ID); err != nil {
				t.Fatalf("idempotent settlement: %v", err)
			}
			if err = settleOwnerGas6568(funding.WithReceiptGas(ctx, big.NewInt(999), 51527), tx, f.claim.ID); err == nil {
				t.Fatal("conflicting gas accepted")
			}
		})
	}
}

func TestIter6568FundedRestartAndFencedRecovery(t *testing.T) {
	for _, mode := range []string{"restart", "fenced", "batch", "direct"} {
		t.Run(mode, func(t *testing.T) {
			f := fundedClaimFixture6568(t, false)
			ctx := context.Background()
			var err error
			if mode == "restart" {
				if err = f.s.Close(); err != nil {
					t.Fatal(err)
				}
				f.s, err = Open(f.path)
				if err != nil {
					t.Fatal(err)
				}
				defer f.s.Close()
				summary, e := f.s.ReconcileConfirmedSignedTransactions(ctx, f.rpc, 3)
				err = e
				if summary.Resolved != 1 {
					t.Fatalf("restart %+v %v", summary, e)
				}
			} else if mode == "fenced" || mode == "batch" {
				fence, e := f.s.AcquireReconciliationFence(ctx, "funded-recovery-6568", time.Minute)
				if e != nil {
					t.Fatal(e)
				}
				if mode == "batch" {
					summary, e := f.s.ReconcileConfirmedSignedTransactionsFenced(ctx, f.rpc, 3, *fence, 1)
					err = e
					if summary.Resolved != 1 {
						t.Fatalf("funded batch %+v %v", summary, e)
					}
				} else {
					err = f.s.InspectRecordAndResolveConfirmedFenced(ctx, f.rpc, f.claim.ID, 3, *fence)
				}
				if err == nil {
					proof, e := f.s.LoadFencedConfirmationProofAtDepth1385(ctx, f.claim.ID, 3)
					if e != nil || proof.TxHash != f.signed.Hash().Hex() {
						t.Fatalf("funded confirmation proof %+v %v", proof, e)
					}
				}
			} else {
				raw, _ := f.signed.MarshalBinary()
				evidence, e := chain.InspectSignedAttempt(ctx, f.rpc, 1987374788, f.signed.Hash(), raw, 3)
				if e != nil {
					t.Fatal(e)
				}
				err = f.s.ResolveConfirmedSignedAttempt(ctx, f.claim.ID, evidence)
				if err == nil {
					if e := f.s.ResolveConfirmedSignedAttempt(ctx, f.claim.ID, evidence); e == nil {
						t.Fatal("duplicate payout resolution accepted")
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			assertFundedSettlement6568(t, f, true)
		})
	}
}

func TestIter6568RecoveryRejectsMissingTransferAndFee(t *testing.T) {
	for _, bad := range []string{"missing-transfer", "wrong-amount", "missing-price", "price-over-cap", "price-under-fixed", "no-private-receipt"} {
		t.Run(bad, func(t *testing.T) {
			f := fundedClaimFixture6568(t, false)
			switch bad {
			case "missing-transfer":
				f.rpc.receipt.Logs = nil
			case "wrong-amount":
				f.rpc.receipt.Logs[0].Data = common.LeftPadBytes(big.NewInt(2).Bytes(), 32)
			case "missing-price":
				f.rpc.receipt.EffectiveGasPrice = nil
			case "price-over-cap":
				f.rpc.receipt.EffectiveGasPrice = big.NewInt(1001)
			case "price-under-fixed":
				f.rpc.receipt.EffectiveGasPrice = big.NewInt(999)
			}
			raw, _ := f.signed.MarshalBinary()
			evidence, err := chain.InspectSignedAttempt(context.Background(), f.rpc, 1987374788, f.signed.Hash(), raw, 3)
			if err != nil {
				t.Fatal(err)
			}
			if bad == "no-private-receipt" {
				evidence = chain.SignedAttemptInspection{Hash: evidence.Hash, BlockHash: evidence.BlockHash, ReceiptFound: true, Confirmed: true, BlockNumber: evidence.BlockNumber, GasUsed: evidence.GasUsed, ReceiptStatus: 1, ReceiptEvidenceHash: evidence.ReceiptEvidenceHash, Confirmations: evidence.Confirmations, EffectiveGasPrice: big.NewInt(1000)}
			}
			if err = f.s.ResolveConfirmedSignedAttempt(context.Background(), f.claim.ID, evidence); err == nil {
				t.Fatal("invalid funded evidence accepted")
			}
			var status, spent string
			var count, settled int
			if err = f.s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, f.claim.ID).Scan(&status); err != nil || status != "sending" {
				t.Fatal("request mutated", status, err)
			}
			if err = f.s.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE request_id=?`, f.claim.ID).Scan(&count); err != nil || count != 0 {
				t.Fatal("payment persisted", count, err)
			}
			if err = f.s.db.QueryRow(`SELECT gas_spent_wei,gas_settled FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, f.claim.ID).Scan(&spent, &settled); err != nil || spent != "0" || settled != 0 {
				t.Fatal("gas mutated", spent, settled, err)
			}
			if f.rpc.sends != 0 {
				t.Fatal("retransmitted")
			}
		})
	}
}

func TestIter6568SettlementRollbackMissingGasAndTrigger(t *testing.T) {
	for _, mode := range []string{"missing-price", "mismatched-gas", "trigger", "wrong-token", "lost-reservation"} {
		t.Run(mode, func(t *testing.T) {
			f := fundedClaimFixture6568(t, true)
			ctx := context.Background()
			if mode != "missing-price" {
				ctx = funding.WithReceiptGas(ctx, big.NewInt(1000), 51527)
			}
			if mode == "trigger" {
				if _, err := f.s.db.Exec(`CREATE TRIGGER undo_gas_6568 AFTER UPDATE OF gas_settled ON owner_campaign_funding_claims_6562 BEGIN UPDATE owner_campaign_funding_claims_6562 SET gas_settled=0,gas_spent_wei='0' WHERE claim_id=NEW.claim_id; END`); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "wrong-token" {
				if _, err := f.s.db.Exec(`CREATE TRIGGER change_asset_6568 AFTER UPDATE OF status ON transactions WHEN NEW.status='confirmed' BEGIN UPDATE transactions SET token_id='native' WHERE request_id=NEW.request_id; END`); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "lost-reservation" {
				if _, err := f.s.db.Exec(`CREATE TRIGGER delete_reservation_6568 AFTER UPDATE OF status ON requests WHEN NEW.status='confirmed' BEGIN DELETE FROM owner_campaign_funding_claims_6562 WHERE claim_id=NEW.id; END`); err != nil {
					t.Fatal(err)
				}
			}
			gas := uint64(51527)
			if mode == "mismatched-gas" {
				gas++
			}
			if err := f.s.ConfirmObservedTransaction642(ctx, f.claim.ID, f.signed.Hash(), 9244591, gas); err == nil {
				t.Fatal("unsafe gas accepted")
			}
			var status, spent string
			var settled int
			if err := f.s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, f.claim.ID).Scan(&status); err != nil || status != "sent" {
				t.Fatal("terminal claim committed", status, err)
			}
			if err := f.s.db.QueryRow(`SELECT gas_spent_wei,gas_settled FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, f.claim.ID).Scan(&spent, &settled); err != nil || spent != "0" || settled != 0 {
				t.Fatal("partial accounting committed", spent, settled, err)
			}
		})
	}
}

func TestIter6568FundedProofRejectsAssetDrift(t *testing.T) {
	f := fundedClaimFixture6568(t, false)
	ctx := context.Background()
	fence, err := f.s.AcquireReconciliationFence(ctx, "asset-proof-6568", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.s.InspectRecordAndResolveConfirmedFenced(ctx, f.rpc, f.claim.ID, 3, *fence); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.db.Exec(`UPDATE transactions SET token_id='native' WHERE request_id=?`, f.claim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.LoadFencedConfirmationProofAtDepth1385(ctx, f.claim.ID, 3); err == nil {
		t.Fatal("wrong ERC20 audit asset accepted")
	}
}
