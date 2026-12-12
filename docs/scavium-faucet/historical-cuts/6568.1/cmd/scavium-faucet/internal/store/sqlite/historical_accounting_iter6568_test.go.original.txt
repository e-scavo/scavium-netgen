package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

// There is deliberately no SendTransaction method on this fixture. Every
// successful repair, retry and refusal compiles against read-only RPC methods.
type accountingRPCFixture6568 struct {
	signed          *types.Transaction
	receipt         *types.Receipt
	published       common.Hash
	head            uint64
	err             error
	beforeReceipt   func()
	beforeCanonical func()
}

func (r *accountingRPCFixture6568) ChainID(context.Context) (*big.Int, error) {
	return big.NewInt(1987374788), r.err
}
func (r *accountingRPCFixture6568) TransactionByHash(context.Context, common.Hash) (*types.Transaction, bool, error) {
	return r.signed, false, r.err
}
func (r *accountingRPCFixture6568) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	if r.beforeReceipt != nil {
		r.beforeReceipt()
	}
	return r.receipt, r.err
}
func (r *accountingRPCFixture6568) BlockNumber(context.Context) (uint64, error) { return r.head, r.err }
func (r *accountingRPCFixture6568) CanonicalRPCBlockByNumber6488_18(_ context.Context, n *big.Int) (canonicalrpc.Block, error) {
	if r.beforeCanonical != nil {
		r.beforeCanonical()
	}
	return canonicalrpc.Block{Hash: r.published, Header: &types.Header{Number: new(big.Int).Set(n), Difficulty: new(big.Int), GasLimit: 30000000, GasUsed: 51527}}, r.err
}

type accountingFixture6568 struct {
	s        *Store
	path     string
	owner    common.Address
	campaign string
	options  AccountingRepairOptions6568
	a, b     *accountingRPCFixture6568
}

func newAccountingFixture6568(t *testing.T) accountingFixture6568 {
	t.Helper()
	ctx := context.Background()
	f := accountingFixture6568{path: filepath.Join(t.TempDir(), "accounting.sqlite")}
	var err error
	f.s, err = Open(f.path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.s.Close() })
	owner, challenge, campaign := ownerPilotFixture6561(t, f.s)
	f.owner, f.campaign = owner, campaign.ID
	id, sig := challenge("accounting-campaign-6568")
	if err = f.s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(c context.Context) error {
		_, e := f.s.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.db.Exec(`UPDATE campaigns SET enabled=1 WHERE id=?`, campaign.ID); err != nil {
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
	sender := crypto.PubkeyToAddress(key.PublicKey)
	recipient := common.HexToAddress("0x3333333333333333333333333333333333333333")
	amount := big.NewInt(1_000_000_000_000_000_000)
	data := make([]byte, 68)
	copy(data, []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], recipient.Bytes())
	amount.FillBytes(data[36:68])
	tx, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2310, GasPrice: big.NewInt(1000), Gas: 300000, To: &identity.TokenContract, Value: new(big.Int), Data: data}), types.LatestSignerForChainID(big.NewInt(1987374788)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := tx.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	for i, asset := range []string{"erc20", "scv"} {
		value := big.NewInt(2_000_000_000_000_000_000)
		if asset == "scv" {
			value = big.NewInt(600000000)
		}
		e := funding.Evidence{TxHash: common.BigToHash(big.NewInt(int64(i + 1))), CampaignID: campaign.ID, TokenID: "sctest1", Asset: asset, Amount: value, Owner: owner, Distributor: sender, ChainID: 1987374788, BlockNumber: 30, BlockHash: common.HexToHash("0xabc")}
		ch, signature := challenge("accounting-deposit-6568-" + asset)
		if err = f.s.CreditVerifiedFunding(ctx, owner, ch, signature, e); err != nil {
			t.Fatal(err)
		}
	}
	f.options = AccountingRepairOptions6568{ClaimID: "claim-accounting-6568", TransactionHash: tx.Hash(), ChainID: 1987374788, MinimumConfirmations: 12}
	now := time.Now().UTC()
	created, prepared, resolved := formatTime(now.Add(-2*time.Minute)), formatTime(now.Add(-90*time.Second)), formatTime(now.Add(-time.Minute))
	_, err = f.s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,idempotency_key,created_at,updated_at,token_id,token_symbol,token_type,token_address,token_decimals,campaign_id,signed_payout_reservation_version) VALUES(?,?,?,'sending',?,?,?,'sctest1','SCTEST1','erc20',?,18,?,1)`, f.options.ClaimID, recipient.Hex(), amount.String(), "retained-wallet-key-6568", created, resolved, identity.TokenContract.Hex(), campaign.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.s.db.Exec(`INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES(?,?,?,?,?,1987374788,?)`, f.options.ClaimID, tx.Hash().Hex(), payload, 2310, sender.Hex(), prepared)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.s.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) VALUES(?,?,?,?,'0','confirmed',9244591,51527,?,?)`, f.options.ClaimID, tx.Hash().Hex(), sender.Hex(), identity.TokenContract.Hex(), resolved, resolved)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.s.db.Exec(`INSERT INTO owner_campaign_funding_claims_6562(claim_id,campaign_id,token_id,reserved_token_wei,reserved_gas_wei,created_at) VALUES(?,?,'sctest1',?,'300000000',?)`, f.options.ClaimID, campaign.ID, amount.String(), created)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.db.Exec(`UPDATE requests SET status='confirmed' WHERE id=?`, f.options.ClaimID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, resolved, f.options.ClaimID); err != nil {
		t.Fatal(err)
	}
	published := common.HexToHash("0x6568000011223344556677889900112233445566778899001122334455667788")
	receipt := &types.Receipt{Type: types.LegacyTxType, Status: 1, TxHash: tx.Hash(), BlockHash: published, BlockNumber: big.NewInt(9244591), GasUsed: 51527, CumulativeGasUsed: 51527, EffectiveGasPrice: big.NewInt(1000)}
	receipt.Logs = []*types.Log{{Address: identity.TokenContract, Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(sender.Bytes()), common.BytesToHash(recipient.Bytes())}, Data: common.LeftPadBytes(amount.Bytes(), 32), BlockNumber: 9244591, BlockHash: published, TxHash: tx.Hash()}}
	f.a = &accountingRPCFixture6568{signed: tx, receipt: receipt, published: published, head: 9244925}
	copyRPC := *f.a
	f.b = &copyRPC
	return f
}

func TestIter6568HistoricalAccountingPlanApplyReplayExactFinancialResult(t *testing.T) {
	f := newAccountingFixture6568(t)
	ctx := context.Background()
	p, err := f.s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b)
	if err != nil {
		t.Fatal(err)
	}
	if !p.NeedsRepair || p.Applied || p.Before.TokenID != "native" || p.After.TokenID != "sctest1" || p.GasSpentWei != "51527000" || p.GasReleasedWei != "248473000" {
		t.Fatalf("unexpected plan %+v", p)
	}
	var spent string
	var settled int
	if err = f.s.db.QueryRow(`SELECT gas_spent_wei,gas_settled FROM owner_campaign_funding_claims_6562 WHERE claim_id=?`, f.options.ClaimID).Scan(&spent, &settled); err != nil || spent != "0" || settled != 0 {
		t.Fatalf("plan mutated accounting: %s %d %v", spent, settled, err)
	}
	f.a.head += 10
	f.b.head += 20
	newPlan, err := f.s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b)
	if err != nil || newPlan.PlanSHA256 != p.PlanSHA256 {
		t.Fatalf("irrelevant head advance invalidated digest: %v", err)
	}
	result, err := f.s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test")
	if err != nil || !result.Applied || result.AlreadyApplied {
		t.Fatalf("apply=%+v err=%v", result, err)
	}
	replay, err := f.s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test")
	if err != nil || !replay.Applied || !replay.AlreadyApplied {
		t.Fatalf("replay=%+v err=%v", replay, err)
	}
	snap, err := f.s.FundingSnapshot(ctx, f.owner, f.campaign)
	if err != nil || snap.TokenCreditedWei != "2000000000000000000" || snap.TokenSpentWei != "1000000000000000000" || snap.TokenAvailableWei != "1000000000000000000" || snap.GasCreditedWei != "600000000" || snap.GasSpentWei != "51527000" || snap.GasAvailableWei != "548473000" || snap.GasPendingWei != "0" || snap.ClaimCountConfirmed != 1 || snap.ClaimCountPending != 0 {
		t.Fatalf("financial result=%+v err=%v", snap, err)
	}
	var audits int
	if err = f.s.db.QueryRow(`SELECT count(*) FROM claim_accounting_audit_6568`).Scan(&audits); err != nil || audits != 1 {
		t.Fatalf("audit count=%d %v", audits, err)
	}
	var retainedKey string
	if err = f.s.db.QueryRow(`SELECT idempotency_key FROM requests WHERE id=?`, f.options.ClaimID).Scan(&retainedKey); err != nil || retainedKey != "retained-wallet-key-6568" {
		t.Fatal("idempotency history changed", err)
	}
	if _, err = f.s.db.Exec(`DELETE FROM claim_accounting_audit_6568`); err == nil {
		t.Fatal("audit deletion allowed")
	}
}

func TestIter6568HistoricalAccountingRefusesUnsafeEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*accountingFixture6568)
	}{
		{"orphan", func(f *accountingFixture6568) { f.b.published = common.HexToHash("0x1234") }},
		{"node-failure", func(f *accountingFixture6568) { f.b.err = errors.New("offline") }},
		{"insufficient-depth", func(f *accountingFixture6568) { f.b.head = 9244592 }},
		{"wrong-event", func(f *accountingFixture6568) {
			f.a.receipt.Logs[0].Data = common.LeftPadBytes(big.NewInt(1).Bytes(), 32)
		}},
		{"removed-event", func(f *accountingFixture6568) { f.a.receipt.Logs[0].Removed = true }},
		{"missing-fee", func(f *accountingFixture6568) { f.a.receipt.EffectiveGasPrice = nil }},
		{"wrong-fixed-fee", func(f *accountingFixture6568) { f.a.receipt.EffectiveGasPrice = big.NewInt(999) }},
		{"wrong-log-identity", func(f *accountingFixture6568) { f.a.receipt.Logs[0].TxHash = common.HexToHash("0x999") }},
		{"other-legacy-shape", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`UPDATE transactions SET token_symbol='OTHER'`); e != nil {
				t.Fatal(e)
			}
		}},
		{"partial-gas", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`UPDATE owner_campaign_funding_claims_6562 SET gas_spent_wei='1'`); e != nil {
				t.Fatal(e)
			}
		}},
		{"blob-token", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`UPDATE transactions SET token_id=CAST(token_id AS BLOB)`); e != nil {
				t.Fatal(e)
			}
		}},
		{"blob-reservation", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`UPDATE owner_campaign_funding_claims_6562 SET reserved_gas_wei=CAST(reserved_gas_wei AS BLOB)`); e != nil {
				t.Fatal(e)
			}
		}},
		{"live-broadcast-marker", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`INSERT INTO broadcast_inflight(id,claim_id,tx_hash) VALUES(1,?,?)`, f.options.ClaimID, f.options.TransactionHash.Hex()); e != nil {
				t.Fatal(e)
			}
		}},
		{"live-reconciliation-lease", func(f *accountingFixture6568) {
			if _, e := f.s.db.Exec(`UPDATE reconciliation_fence SET generation=1,owner='active-operator',expires_at=? WHERE id=1`, formatTime(time.Now().UTC().Add(time.Minute))); e != nil {
				t.Fatal(e)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAccountingFixture6568(t)
			tc.mutate(&f)
			if _, err := f.s.PlanHistoricalClaimAccounting6568(context.Background(), f.options, f.a, f.b); err == nil {
				t.Fatal("unsafe evidence accepted")
			}
			var count int
			if err := f.s.db.QueryRow(`SELECT count(*) FROM claim_accounting_audit_6568`).Scan(&count); err != nil || count != 0 {
				t.Fatal("audit unexpectedly changed", err)
			}
		})
	}
}

func TestIter6568HistoricalAccountingStalePlanAndAtomicRollback(t *testing.T) {
	for _, test := range []string{"stale-reservation", "audit-insert-fails", "gas-trigger-undo", "audit-trigger-key", "reorg-before-commit"} {
		t.Run(test, func(t *testing.T) {
			f := newAccountingFixture6568(t)
			ctx := context.Background()
			p, err := f.s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b)
			if err != nil {
				t.Fatal(err)
			}
			switch test {
			case "stale-reservation":
				_, err = f.s.db.Exec(`UPDATE owner_campaign_funding_claims_6562 SET reserved_gas_wei='300000001'`)
			case "audit-insert-fails":
				_, err = f.s.db.Exec(`CREATE TRIGGER reject_audit BEFORE INSERT ON claim_accounting_audit_6568 BEGIN SELECT RAISE(ABORT,'injected audit failure'); END`)
			case "gas-trigger-undo":
				_, err = f.s.db.Exec(`CREATE TRIGGER undo_gas AFTER UPDATE ON owner_campaign_funding_claims_6562 BEGIN UPDATE owner_campaign_funding_claims_6562 SET gas_settled=0,gas_spent_wei='0' WHERE claim_id=NEW.claim_id; END`)
			case "audit-trigger-key":
				_, err = f.s.db.Exec(`CREATE TRIGGER corrupt_key AFTER INSERT ON claim_accounting_audit_6568 BEGIN UPDATE requests SET idempotency_key='corrupt'; END`)
			case "reorg-before-commit":
				calls := 0
				f.b.beforeReceipt = func() {
					calls++
					if calls == 5 {
						f.b.published = common.HexToHash("0x1234")
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = f.s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test"); err == nil {
				t.Fatal("unsafe apply succeeded")
			}
			var token, spent, key string
			var settled, count int
			if err = f.s.db.QueryRow(`SELECT t.token_id,f.gas_spent_wei,f.gas_settled,r.idempotency_key FROM transactions t JOIN requests r ON r.id=t.request_id JOIN owner_campaign_funding_claims_6562 f ON f.claim_id=r.id`).Scan(&token, &spent, &settled, &key); err != nil || token != "native" || spent != "0" || settled != 0 || key != "retained-wallet-key-6568" {
				t.Fatalf("partial apply escaped rollback %s %s %d %s %v", token, spent, settled, key, err)
			}
			if err = f.s.db.QueryRow(`SELECT count(*) FROM claim_accounting_audit_6568`).Scan(&count); err != nil || count != 0 {
				t.Fatal("failed apply left audit", err)
			}
		})
	}
}

func TestIter6568HistoricalAccountingConcurrentSameDigest(t *testing.T) {
	f := newAccountingFixture6568(t)
	ctx := context.Background()
	p, err := f.s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b)
	if err != nil {
		t.Fatal(err)
	}
	other, err := OpenAccountingRepair6568(ctx, f.path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, s := range []*Store{f.s, other} {
		wg.Add(1)
		go func(s *Store) {
			defer wg.Done()
			_, e := s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test")
			results <- e
		}(s)
	}
	wg.Wait()
	close(results)
	for e := range results {
		if e != nil {
			t.Fatal(e)
		}
	}
	var n int
	if err = f.s.db.QueryRow(`SELECT count(*) FROM claim_accounting_audit_6568`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("concurrent audit count %d %v", n, err)
	}
}

func TestIter6568HistoricalAccountingReplayBindsOriginalDepthAndImmutableRequest(t *testing.T) {
	f := newAccountingFixture6568(t)
	ctx := context.Background()
	p, err := f.s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test"); err != nil {
		t.Fatal(err)
	}
	changed := f.options
	changed.MinimumConfirmations = 1
	if _, err = f.s.ApplyHistoricalClaimAccounting6568(ctx, changed, f.a, f.b, p.PlanSHA256, "operator-test"); err == nil {
		t.Fatal("replay weakened reviewed finality depth")
	}
	if _, err = f.s.db.Exec(`UPDATE requests SET idempotency_key='changed-after-plan' WHERE id=?`, f.options.ClaimID); err == nil {
		t.Fatal("existing journal identity fence was weakened")
	}
	// Other request metadata can legitimately be updated by maintenance;
	// the audit still binds the exact full request snapshot used in the plan.
	if _, err = f.s.db.Exec(`UPDATE requests SET reason='changed-after-plan' WHERE id=?`, f.options.ClaimID); err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.ApplyHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b, p.PlanSHA256, "operator-test"); err == nil {
		t.Fatal("replay accepted changed historical request")
	}
}

func TestIter6568HistoricalAccountingFinalHeaderReceiptDrift(t *testing.T) {
	f := newAccountingFixture6568(t)
	calls := 0
	f.a.beforeCanonical = func() {
		calls++
		if calls == 2 {
			f.a.receipt.EffectiveGasPrice = big.NewInt(999)
		}
	}
	if _, err := f.s.PlanHistoricalClaimAccounting6568(context.Background(), f.options, f.a, f.b); err == nil {
		t.Fatal("receipt change during final header was accepted")
	}
}

func TestIter6568HistoricalAccountingRejectsPhysicalClaimAliases(t *testing.T) {
	f := newAccountingFixture6568(t)
	_, err := f.s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) SELECT CAST(id AS BLOB),address,amount_wei,status,created_at,updated_at FROM requests WHERE id=?`, f.options.ClaimID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.s.PlanHistoricalClaimAccounting6568(context.Background(), f.options, f.a, f.b); err == nil {
		t.Fatal("BLOB/TEXT claim aliases were accepted")
	}
}

func TestIter6568HistoricalAccountingReadOnlyOpenAndCanceledPlan(t *testing.T) {
	f := newAccountingFixture6568(t)
	s, err := OpenAccountingRepair6568(context.Background(), f.path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.Exec(`UPDATE requests SET status='failed'`); err == nil {
		t.Fatal("plan connection writable")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = s.PlanHistoricalClaimAccounting6568(ctx, f.options, f.a, f.b); err == nil {
		t.Fatal("canceled plan accepted")
	}
	if _, err = OpenAccountingRepair6568(context.Background(), filepath.Join(t.TempDir(), "missing.sqlite"), true); err == nil {
		t.Fatal("apply created missing database")
	}
}
