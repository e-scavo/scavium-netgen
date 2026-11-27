package sqlite

import (
	"context"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// This combines the production sender's physical crash boundary (944) with
// independent SQLite successors (946), rather than creating a synthetic journal.
func TestSender947PhysicalCrashCompetingSuccessors(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	claim := "sender-crash-successors-947"
	c := testClaim(claim)
	c.TokenType = "native"
	c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim); err != nil {
		t.Fatal(err)
	}
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestSender944ChildSQLiteCrash$")
	child.Env = append(os.Environ(), "SCAVIUM_944_CHILD=yes", "SCAVIUM_944_DB="+path, "SCAVIUM_944_CLAIM="+claim)
	output, err := child.CombinedOutput()
	if err == nil || !strings.Contains(err.Error(), "exit status 79") {
		t.Fatalf("sender did not crash inside RPC: %v %s", err, output)
	}
	const successors = 6
	stores := make([]*Store, successors)
	for i := range stores {
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	var hash string
	var raw []byte
	if err := stores[0].db.QueryRowContext(ctx, `SELECT tx_hash,signed_tx FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, claim).Scan(&hash, &raw); err != nil {
		t.Fatal(err)
	}
	signed := new(types.Transaction)
	if err := signed.UnmarshalBinary(raw); err != nil || signed.Hash().Hex() != hash {
		t.Fatalf("durable signed journal invalid: %v", err)
	}
	run := func(canonical bool) {
		t.Helper()
		var wg sync.WaitGroup
		for i, store := range stores {
			wg.Add(1)
			go func(i int, store *Store) {
				defer wg.Done()
				rpc := recovery913Canonical(hash)
				if !canonical {
					rpc.receipt = nil
					rpc.receiptErr = errors.New("receipt unavailable")
				}
				_ = recovery914RunWithStableLease(store, rpc, "crash-947-"+string(rune('a'+i)))
				if rpc.sends != 0 {
					t.Errorf("successor %d rebroadcast %d times", i, rpc.sends)
				}
			}(i, store)
		}
		wg.Wait()
	}
	// The process died inside RPC: durable broadcast barrier must be
	// released only after canonical on-chain evidence, before reconciliation.
	header := &types.Header{Number: big.NewInt(10)}
	receipt := &types.Receipt{TxHash: common.HexToHash(hash), BlockNumber: big.NewInt(10), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful}
	reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 12}, chainID: 31337}
	// Iter3239: exercise the post-DELETE authority fence against a real
	// sender process crash and independent successor connections. A malicious
	// SQLite trigger must not transfer RPC authority, and its rollback must
	// survive a second connection before a clean, single release.
	if _, err := stores[0].db.ExecContext(ctx, `CREATE TRIGGER crash_release_3239 AFTER DELETE ON broadcast_inflight BEGIN UPDATE requests SET amount_wei='999' WHERE id=OLD.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := stores[0].ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("post-crash handoff accepted mutated payout")
	}
	var barrierCount int
	if err := stores[1].db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&barrierCount); err != nil || barrierCount != 1 {
		t.Fatalf("independent successor lost RPC marker: count=%d err=%v", barrierCount, err)
	}
	var preservedAmount string
	if err := stores[1].db.QueryRowContext(ctx, `SELECT amount_wei FROM requests WHERE id=?`, claim).Scan(&preservedAmount); err != nil || preservedAmount == "999" {
		t.Fatalf("independent successor observed modified payout: amount=%q err=%v", preservedAmount, err)
	}
	// Iter3240: even with six independent successors racing after a rejected
	// handoff, the durable marker must forbid duplicate sends and premature
	// confirmations. The next release must remain possible without repair.
	run(false)
	recovery913Counts(t, stores[0], claim, 0, 1)
	if err := stores[1].db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&barrierCount); err != nil || barrierCount != 1 {
		t.Fatalf("competing successors removed rejected RPC marker: count=%d err=%v", barrierCount, err)
	}
	if _, err := stores[0].db.ExecContext(ctx, `DROP TRIGGER crash_release_3239`); err != nil {
		t.Fatal(err)
	}
	// Iter3246: after a real sender crash, an asset switch during the
	// recovery handoff must also fail closed across independent successors.
	if _, err := stores[0].db.ExecContext(ctx, `CREATE TRIGGER crash_asset_3246 AFTER DELETE ON broadcast_inflight BEGIN UPDATE requests SET token_type='erc20' WHERE id=OLD.claim_id; END`); err != nil {
		t.Fatal(err)
	}
	if err := stores[0].ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("post-crash handoff accepted changed payout asset")
	}
	var asset string
	if err := stores[1].db.QueryRowContext(ctx, `SELECT token_type FROM requests WHERE id=?`, claim).Scan(&asset); err != nil || asset != "native" {
		t.Fatalf("asset mutation survived rollback: %q %v", asset, err)
	}
	if err := stores[1].db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight WHERE claim_id=?`, claim).Scan(&barrierCount); err != nil || barrierCount != 1 {
		t.Fatalf("asset mutation lost RPC barrier: %d %v", barrierCount, err)
	}
	if _, err := stores[0].db.ExecContext(ctx, `DROP TRIGGER crash_asset_3246`); err != nil {
		t.Fatal(err)
	}
	if err := stores[0].ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
		t.Fatal(err)
	}
	// Iter3241: successful authority transfer is one-shot. A second
	// release cannot reuse the same receipt to transfer authority again.
	if err := stores[1].ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
		t.Fatal("repeated handoff accepted already-released RPC marker")
	}
	run(false)
	recovery913Counts(t, stores[0], claim, 0, 1)
	run(true)
	if err := recovery914RunWithStableLease(stores[0], recovery913Canonical(hash), "final-947"); err != nil {
		t.Fatal(err)
	}
	recovery913Counts(t, stores[0], claim, 1, 0)
	run(true)
	recovery913Counts(t, stores[0], claim, 1, 0)
	var confirmations int
	if err := stores[0].db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if confirmations != 1 {
		t.Fatalf("expected one durable confirmation, got %d", confirmations)
	}
}

// A damaged signed payload must never become payable just because a successor
// observes an apparently canonical receipt for the recorded hash.
func TestSender948CorruptSignedJournalCompetingSuccessorsFailClosed(t *testing.T) {
	path, claim, hash := recovery913Fixture(t)
	stores := make([]*Store, 4)
	for i := range stores {
		var err error
		stores[i], err = Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer stores[i].Close()
	}
	// Signed payload is immutable: corrupting it must be rejected at the
	// storage boundary, before concurrent successors inspect the journal.
	if _, err := stores[0].db.ExecContext(context.Background(), `UPDATE signed_transaction_attempts SET signed_tx=x'01020304' WHERE claim_id=? AND resolved_at IS NULL`, claim); err == nil {
		t.Fatal("signed payload corruption bypassed immutable journal fence")
	}
	var wg sync.WaitGroup
	for i, store := range stores {
		wg.Add(1)
		go func(i int, store *Store) {
			defer wg.Done()
			rpc := recovery913Canonical(hash)
			_ = recovery914RunWithStableLease(store, rpc, "corrupt-948-"+string(rune('a'+i)))
			if rpc.sends != 0 {
				t.Errorf("successor %d broadcast with corrupt journal", i)
			}
		}(i, store)
	}
	wg.Wait()
	recovery913Counts(t, stores[0], claim, 1, 0)
	var confirmations int
	if err := stores[0].db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=?`, claim).Scan(&confirmations); err != nil {
		t.Fatal(err)
	}
	if confirmations != 1 {
		t.Fatalf("immutable signed journal expected one confirmation, got %d", confirmations)
	}
}
