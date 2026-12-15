package sqlite

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func intentFixture6572(t *testing.T, name string) ownerintent.Intent {
	t.Helper()
	raw, e := os.ReadFile("../../ownerintent/testdata/contract6572.json")
	if e != nil {
		t.Fatal(e)
	}
	var fixture struct {
		Vectors map[string]struct {
			Challenge ownerintent.Challenge `json:"challenge"`
		} `json:"intent_vectors"`
	}
	if e = json.Unmarshal(raw, &fixture); e != nil {
		t.Fatal(e)
	}
	i := fixture.Vectors[name].Challenge.Intent
	if e = i.Validate(); e != nil {
		t.Fatal(e)
	}
	return i.Clone()
}

// All fixtures use the explicitly public synthetic scalar from the frozen
// package. No production key, RPC, wallet or funds are touched.
func signIntent6572(t *testing.T, message string) string {
	t.Helper()
	key, e := crypto.HexToECDSA(strings.Repeat("0", 63) + "1")
	if e != nil {
		t.Fatal(e)
	}
	sig, e := crypto.Sign(accounts.TextHash([]byte(message)), key)
	if e != nil {
		t.Fatal(e)
	}
	return "0x" + hex.EncodeToString(sig)
}
func genericIntentProof6572(t *testing.T, s *Store, i ownerintent.Intent, id string) (string, string) {
	t.Helper()
	now := time.Now().UTC()
	ch := domain.WalletChallenge{ID: id, Address: common.HexToAddress(i["owner_address"]), Nonce: "fixture-nonce-" + id, Message: "generic fixture identity " + id, CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	if _, e := s.CreateWalletChallenge(context.Background(), ch); e != nil {
		t.Fatal(e)
	}
	return id, signIntent6572(t, ch.Message)
}
func issueIntentFixture6572(t *testing.T, s *Store, i ownerintent.Intent, id string, check intentStateCheck6572) (ownerintent.Challenge, error) {
	t.Helper()
	id, sig := genericIntentProof6572(t, s, i, id)
	return s.issueOwnerIntent6572(context.Background(), common.HexToAddress(i["owner_address"]), id, sig, i["audience"], i["chain_id"], i, check)
}
func syntheticIntentCheck6572(_ context.Context, _ *sql.Tx, _ ownerintent.Intent) error { return nil }
func admitFixture6572(t *testing.T, s *Store, c ownerintent.Challenge) (attempt6572, error) {
	t.Helper()
	i := c.Intent
	return s.admitOwnerIntent6572(context.Background(), common.HexToAddress(i["owner_address"]), c.ID, signIntent6572(t, c.Message), i["audience"], i["chain_id"], i, syntheticIntentCheck6572)
}
func assertIntentState6572(t *testing.T, s *Store, i ownerintent.Intent, state string, retry bool) {
	t.Helper()
	got, e := s.readOwnerAttempt6572(context.Background(), common.HexToAddress(i["owner_address"]), i["request_key"])
	if e != nil || got["execution_state"] != state || got["retry_eligible"] != retry {
		t.Fatalf("state=%v err=%v", got, e)
	}
}

func TestIter6572IntentJournalExclusiveAdmissionAndRecovery(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "intent.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	other, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	i := intentFixture6572(t, "token_enable_verified")
	owner := common.HexToAddress(i["owner_address"])
	assertIntentState6572(t, s, i, "never_issued", true)
	c, e := issueIntentFixture6572(t, s, i, "gen-1", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	assertIntentState6572(t, other, i, "issued", false)
	if c.Generation != "1" || c.PreviousFenced {
		t.Fatal(c.Generation)
	}
	if _, e = issueIntentFixture6572(t, other, i, "duplicate", syntheticIntentCheck6572); !errors.Is(e, errIntentInFlight6572) {
		t.Fatal("same-key issue", e)
	}
	// A failed issuance does not consume the fresh generic proof.
	if _, e = s.GetWalletChallenge(ctx, "duplicate", owner, time.Now()); e != nil {
		t.Fatal(e)
	}
	changed := i.Clone()
	changed["request_key"] = "different-key"
	if _, e = issueIntentFixture6572(t, other, changed, "parallel", syntheticIntentCheck6572); !errors.Is(e, errIntentInFlight6572) {
		t.Fatal("scope bypass", e)
	}
	changed = i.Clone()
	changed["expected_version"] = "sha256:" + strings.Repeat("a", 64)
	if _, e = issueIntentFixture6572(t, other, changed, "changed", syntheticIntentCheck6572); !errors.Is(e, errIntentKeyConflict6572) {
		t.Fatal("key conflict", e)
	}
	sig := signIntent6572(t, c.Message)
	if _, e = other.admitOwnerIntent6572(ctx, owner, c.ID, sig, i["audience"], i["chain_id"], changed, syntheticIntentCheck6572); !errors.Is(e, ownerintent.ErrInvalidProof) {
		t.Fatal("changed body", e)
	}
	if _, e = s.GetWalletChallenge(ctx, c.ID, owner, time.Now()); !errors.Is(e, domain.ErrWalletChallengeInvalid) {
		t.Fatal("specific proof leaked into generic registry", e)
	}
	// Two independent handles, one durable admission.
	var wg sync.WaitGroup
	type answer struct {
		a attempt6572
		e error
	}
	ch := make(chan answer, 2)
	for _, store := range []*Store{s, other} {
		wg.Add(1)
		go func(store *Store) {
			defer wg.Done()
			a, e := store.admitOwnerIntent6572(ctx, owner, c.ID, sig, i["audience"], i["chain_id"], i, syntheticIntentCheck6572)
			ch <- answer{a, e}
		}(store)
	}
	wg.Wait()
	close(ch)
	var a attempt6572
	n := 0
	for ans := range ch {
		if ans.e == nil {
			n++
			a = ans.a
		} else if !errors.Is(ans.e, ownerintent.ErrInvalidProof) {
			t.Fatal(ans.e)
		}
	}
	if n != 1 {
		t.Fatal("admitted", n)
	}
	assertIntentState6572(t, s, i, "in_flight", false)
	// Reopen the real file, not a fresh fixture. State is not in memory.
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	reopened, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer reopened.Close()
	assertIntentState6572(t, reopened, i, "in_flight", false)
	if e = reopened.abortOwnerIntent6572(ctx, a); e != nil {
		t.Fatal(e)
	}
	assertIntentState6572(t, other, i, "aborted", true)
	c2, e := issueIntentFixture6572(t, reopened, i, "gen-2", syntheticIntentCheck6572)
	if e != nil || c2.Generation != "2" || !c2.PreviousFenced || c2.ID == c.ID || c2.Nonce == c.Nonce {
		t.Fatal(c2.Generation, e)
	}
	if _, e = reopened.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, func(context.Context, *sql.Tx, ownerintent.Intent) (intentResult6572, error) {
		t.Fatal("fenced generation reached business write")
		return intentResult6572{}, nil
	}); !errors.Is(e, ownerintent.ErrInvalidProof) {
		t.Fatal("fenced commit", e)
	}
	var state string
	if e = reopened.db.QueryRow(`SELECT state FROM owner_intent_attempts_6572 WHERE challenge_id=?`, c.ID).Scan(&state); e != nil || state != "fenced" {
		t.Fatal(state, e)
	}
}

func TestIter6572IntentJournalAtomicBusinessRollback(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "intent-rollback.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "token_disable")
	c, e := issueIntentFixture6572(t, s, i, "rollback-issue", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	a, e := admitFixture6572(t, s, c)
	if e != nil {
		t.Fatal(e)
	}
	failure := errors.New("synthetic writer failure")
	write := func(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) (intentResult6572, error) {
		_, e := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('owner_token_disable_6572',?,?,?,?)`, i["owner_address"], i["resource_id"], "fixture only", formatTime(time.Now()))
		if e != nil {
			return intentResult6572{}, e
		}
		return intentResult6572{}, failure
	}
	if _, e = s.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, write); !errors.Is(e, failure) {
		t.Fatal(e)
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM admin_audit_logs WHERE action='owner_token_disable_6572'`).Scan(&n); e != nil || n != 0 {
		t.Fatal("partial write", n, e)
	}
	assertIntentState6572(t, s, i, "in_flight", false)
	if e = s.abortOwnerIntent6572(ctx, a); e != nil {
		t.Fatal(e)
	}
	assertIntentState6572(t, s, i, "aborted", true)
}

func TestIter6572IntentJournalWriterDeadlineFence(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "deadline.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	other, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer other.Close()
	i := intentFixture6572(t, "deposit_erc20_original")
	i["policy_expires_at"] = formatTime(time.Now().UTC().Add(1500 * time.Millisecond))
	c, e := issueIntentFixture6572(t, s, i, "short-policy", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	a, e := admitFixture6572(t, s, c)
	if e != nil {
		t.Fatal(e)
	}
	renewal := i.Clone()
	renewal["policy_expires_at"] = formatTime(time.Now().UTC().Add(time.Minute))
	renewal["policy_id"] = "pol_" + strings.Repeat("b", 32)
	genericID, genericSig := genericIntentProof6572(t, other, renewal, "short-policy-renewed")
	// Hold a real writer past the old deadline. A concurrent issue may not
	// return a new authorization until the old writer releases SQLite.
	tx, e := s.beginIntentWriter6572(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	<-time.After(time.Until(a.deadline) + 20*time.Millisecond)
	assertIntentState6572(t, other, i, "expired", true)
	type issueAnswer struct {
		c ownerintent.Challenge
		e error
	}
	issued := make(chan issueAnswer, 1)
	started := make(chan struct{})
	go func() {
		close(started)
		next, err := other.issueOwnerIntent6572(ctx, common.HexToAddress(renewal["owner_address"]), genericID, genericSig, renewal["audience"], renewal["chain_id"], renewal, syntheticIntentCheck6572)
		issued <- issueAnswer{next, err}
	}()
	<-started
	select {
	case got := <-issued:
		t.Fatalf("issue returned while writer held: %v", got.e)
	case <-time.After(100 * time.Millisecond):
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	got := <-issued
	c2, e := got.c, got.e
	if e != nil || c2.Generation != "2" || c2.RequestSHA256 != c.RequestSHA256 || c2.IntentSHA256 == c.IntentSHA256 {
		t.Fatal(c2.Generation, e)
	}
	if _, e = s.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, func(context.Context, *sql.Tx, ownerintent.Intent) (intentResult6572, error) {
		t.Fatal("expired attempt reached writer")
		return intentResult6572{}, nil
	}); e == nil {
		t.Fatal("expired commit")
	}
}

func TestIter6572IntentReceiptDurableProjection(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "receipt.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "token_disable")
	c, e := issueIntentFixture6572(t, s, i, "receipt-proof", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	a, e := admitFixture6572(t, s, c)
	if e != nil {
		t.Fatal(e)
	}
	ver := "sha256:" + strings.Repeat("a", 64)
	write := func(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) (intentResult6572, error) {
		res, e := tx.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('owner_token_disable_6572',?,?,?,?)`, i["owner_address"], i["resource_id"], "synthetic writer", formatTime(time.Now().UTC()))
		if e != nil {
			return intentResult6572{}, e
		}
		id, e := res.LastInsertId()
		return intentResult6572{auditID: id, resultVersion: ver}, e
	}
	if _, e = s.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, write); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	owner := common.HexToAddress(i["owner_address"])
	if _, e = s.readOwnerAttempt6572(ctx, owner, i["request_key"]); !errors.Is(e, errIntentIntegrity6572) {
		t.Fatal("missing resolver accepted", e)
	}
	resolve := func(context.Context, *sql.Tx, ownerintent.Intent) (string, error) { return ver, nil }
	got, e := s.readOwnerAttempt6572(ctx, owner, i["request_key"], resolve)
	if e != nil || got["status"] != "committed" || got["current_matches"] != true || got["request_sha256"] != c.RequestSHA256 || got["attempt_generation"] != "1" {
		t.Fatal(got, e)
	}
	resolve = func(context.Context, *sql.Tx, ownerintent.Intent) (string, error) {
		return "sha256:" + strings.Repeat("b", 64), nil
	}
	got, e = s.readOwnerAttempt6572(ctx, owner, i["request_key"], resolve)
	if e != nil || got["status"] != "superseded" || got["current_matches"] != false || got["result_version"] != ver {
		t.Fatal(got, e)
	}
	if _, e = issueIntentFixture6572(t, s, i, "after-commit", syntheticIntentCheck6572); !errors.Is(e, errIntentCommitted6572) {
		t.Fatal(e)
	}
	if _, e = admitFixture6572(t, s, c); !errors.Is(e, ownerintent.ErrInvalidProof) {
		t.Fatal(e)
	}
	foreign := common.HexToAddress("0x1111111111111111111111111111111111111111")
	got, e = s.readOwnerAttempt6572(ctx, foreign, i["request_key"])
	if e != nil || got["execution_state"] != "never_issued" || len(got) != 4 {
		t.Fatal(got, e)
	}
}

func TestIter6572IntentImmutableReplacement(t *testing.T) {
	s, _, e := openDurableTestFixture6568_1(t, "immutable.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "token_disable")
	c, e := issueIntentFixture6572(t, s, i, "replace-proof", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	// Recursive triggers are deliberately off: REPLACE must not erase the old
	// active row through the partial unique indexes.
	conn, e := s.db.Conn(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	if _, e = conn.ExecContext(context.Background(), `PRAGMA recursive_triggers=OFF`); e != nil {
		t.Fatal(e)
	}
	_, e = conn.ExecContext(context.Background(), `INSERT OR REPLACE INTO owner_intent_attempts_6572(owner_address,request_key,generation,token_id,operation,resource_id,request_sha256,intent_sha256,challenge_id,nonce,challenge_json,state,issued_at,expires_at,deadline_at) SELECT owner_address,'different-key',1,token_id,operation,resource_id,request_sha256,intent_sha256,?, ?,challenge_json,'issued',issued_at,expires_at,deadline_at FROM owner_intent_attempts_6572 WHERE challenge_id=?`, "wch_int_"+strings.Repeat("e", 32), strings.Repeat("d", 64), c.ID)
	if e == nil {
		t.Fatal("replace bypass")
	}
	assertIntentState6572(t, s, i, "issued", false)
}

func TestIter6572DepositReceiptReferencesHistoricalLedger(t *testing.T) {
	// This exercises actual SQLite atomicity and 6566 readback with synthetic
	// evidence only. It does NOT certify VerifyDeposit/RPC wiring for 6572.
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "ledger-receipt.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "deposit_erc20_original")
	i["policy_expires_at"] = formatTime(time.Now().UTC().Add(time.Minute))
	owner := common.HexToAddress(i["owner_address"])
	amount, _ := positiveDecimal6562(i["amount_wei"])
	daily, _ := positiveDecimal6562(i["daily_budget_wei"])
	if _, e = s.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{ID: i["token_id"], Symbol: "FIX", Name: "Fixture token", Type: domain.TokenTypeERC20, Address: common.HexToAddress(i["token_contract"]), OwnerAddress: owner, Source: "wallet_registration", AmountWei: amount, DailyBudgetWei: daily, Decimals: 18}); e != nil {
		t.Fatal(e)
	}
	if _, e = s.CreateCampaign(ctx, domain.Campaign{ID: i["resource_id"], Name: "Fixture campaign", TokenID: i["token_id"], Scope: domain.CampaignScope("public"), OwnerAddress: owner, BudgetWei: amount}); e != nil {
		t.Fatal(e)
	}
	c, e := issueIntentFixture6572(t, s, i, "credit-proof", syntheticIntentCheck6572)
	if e != nil {
		t.Fatal(e)
	}
	a, e := admitFixture6572(t, s, c)
	if e != nil {
		t.Fatal(e)
	}
	const credit = "9007199254740993000000000000"
	write := func(recipient string) intentBusinessWrite6572 {
		return func(ctx context.Context, tx *sql.Tx, i ownerintent.Intent) (intentResult6572, error) {
			_, e := tx.ExecContext(ctx, `INSERT INTO owner_campaign_funding_deposits_6562(tx_hash,campaign_id,token_id,asset,amount_wei,source_address,distributor_address,chain_id,block_number,block_hash,credited_at) VALUES(?,?,?,?,?,?,?,?,?,?,?)`, i["tx_hash"], i["resource_id"], i["token_id"], i["asset"], credit, i["owner_address"], recipient, i["chain_id"], 30, "0x"+strings.Repeat("1", 64), formatTime(time.Now().UTC()))
			return intentResult6572{depositHash: i["tx_hash"]}, e
		}
	}
	if _, e = s.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, write("0x1111111111111111111111111111111111111111")); !errors.Is(e, errIntentIntegrity6572) {
		t.Fatal("wrong recipient commit", e)
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=?`, i["tx_hash"]).Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
	if _, e = s.commitOwnerIntent6572(ctx, a, syntheticIntentCheck6572, write(i["erc20_recipient"])); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	got, e := s.readOwnerAttempt6572(ctx, owner, i["request_key"])
	if e != nil || got["status"] != "committed" || got["credited_amount_wei"] != credit || got["reconciliation_required"] != true || got["result_version"] != nil {
		t.Fatal(got, e)
	}
	chainID, e := strconv.ParseInt(i["chain_id"], 10, 64)
	if e != nil {
		t.Fatal(e)
	}
	rec, e := s.ReconcileFundingDeposit6566(ctx, owner, i["resource_id"], i["asset"], common.HexToHash(i["tx_hash"]), chainID)
	if e != nil || rec.Status != "credited" || rec.CreditedAmountWei != credit {
		t.Fatal(rec, e)
	}
	if _, e = issueIntentFixture6572(t, s, i, "duplicate-credit", syntheticIntentCheck6572); !errors.Is(e, errIntentLedgerCredited6572) {
		t.Fatal(e)
	}
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_campaign_funding_deposits_6562 WHERE tx_hash=?`, i["tx_hash"]).Scan(&n); e != nil || n != 1 {
		t.Fatal(n, e)
	}
}

func TestIter6572IntentSchemaDriftFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, _, e := openDurableTestFixture6568_1(t, "schema-drift.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	i := intentFixture6572(t, "token_disable")
	if _, e = s.db.Exec(`DROP TRIGGER owner_intent_attempt_no_replace_6572; CREATE TRIGGER owner_intent_attempt_no_replace_6572 BEFORE INSERT ON owner_intent_attempts_6572 BEGIN SELECT 1; END;`); e != nil {
		t.Fatal(e)
	}
	if _, e = s.readOwnerAttempt6572(ctx, common.HexToAddress(i["owner_address"]), i["request_key"]); e == nil {
		t.Fatal("claimed absence under guard drift")
	}
	if _, e = issueIntentFixture6572(t, s, i, "guard-drift-proof", syntheticIntentCheck6572); e == nil {
		t.Fatal("issued under guard drift")
	}
	var n int
	if e = s.db.QueryRow(`SELECT COUNT(*) FROM owner_intent_attempts_6572`).Scan(&n); e != nil || n != 0 {
		t.Fatal(n, e)
	}
}
