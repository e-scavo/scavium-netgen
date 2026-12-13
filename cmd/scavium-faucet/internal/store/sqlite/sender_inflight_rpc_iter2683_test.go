package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2683: keep the first sender inside its actual RPC submission call while
// a second independent SQLite connection attempts to prepare another payout.
// A journal check performed only after the first RPC returns would be unsafe.
// This test intentionally does not assert an atomic RPC/reconciliation fence:
// it proves only the unresolved-journal barrier during an in-flight broadcast.
type inflightRPC2683 struct {
	*guardedRPC2674
	entered chan struct{}
	release chan struct{}
}

func (r *inflightRPC2683) SendTransaction(ctx context.Context, _ *types.Transaction) error {
	close(r.entered)
	select {
	case <-r.release:
		r.broadcasts++
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func TestSender2683UnresolvedJournalBlocksDuringInflightRPC(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "inflight.db")
	admin, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ids := []string{"inflight-2683-first", "inflight-2683-second"}
	for _, id := range ids {
		c := testClaim(id)
		c.TokenType = domain.TokenTypeNative
		c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
		if _, err := admin.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.db.ExecContext(ctx, "UPDATE requests SET status='sending' WHERE id=?", id); err != nil {
			t.Fatal(err)
		}
	}
	signer, err := chain.NewPrivateKeySigner("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80")
	if err != nil {
		t.Fatal(err)
	}
	firstDB, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer firstDB.Close()
	secondDB, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer secondDB.Close()
	firstRPC := &inflightRPC2683{guardedRPC2674: &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: firstDB, claim: ids[0]}, nextNonce: 47}, entered: make(chan struct{}), release: make(chan struct{})}
	first := chain.NewEthSender(firstRPC, signer, 31337, chain.GasPolicy{})
	first.SetJournal(firstDB)
	first.RequireDurableLiveSafety()
	firstClaim := testClaim(ids[0])
	firstClaim.TokenType = domain.TokenTypeNative
	firstClaim.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	result := make(chan error, 1)
	go func() { _, e := first.Send(ctx, firstClaim); result <- e }()
	select {
	case <-firstRPC.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("first sender never entered RPC")
	}

	var unresolved int
	if err := secondDB.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL").Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if unresolved != 1 {
		t.Fatalf("in-flight RPC must already have one durable signed attempt, got %d", unresolved)
	}
	// Iter2696: a reconciler using a separate SQLite connection must not
	// acquire its global fence while SendTransaction is still in progress.
	if _, fenceErr := secondDB.AcquireReconciliationFence(ctx, "operator-inflight-2696", time.Minute); fenceErr == nil {
		t.Fatal("reconciler acquired fence during in-flight RPC")
	}
	secondRPC := &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: secondDB, claim: ids[1]}, nextNonce: 48}
	second := chain.NewEthSender(secondRPC, signer, 31337, chain.GasPolicy{})
	second.SetJournal(secondDB)
	second.RequireDurableLiveSafety()
	secondClaim := testClaim(ids[1])
	secondClaim.TokenType = domain.TokenTypeNative
	secondClaim.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err = second.Send(ctx, secondClaim)
	if !errors.Is(err, ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(err) {
		t.Fatalf("second sender must be blocked while first RPC is in-flight: %v", err)
	}
	if secondRPC.broadcasts != 0 {
		t.Fatalf("second sender broadcast %d times", secondRPC.broadcasts)
	}
	close(firstRPC.release)

	select {
	case e := <-result:
		if e != nil {
			t.Fatalf("first RPC failed: %v", e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("first sender did not return")
	}
	if firstRPC.broadcasts != 1 {
		t.Fatalf("first sender broadcasts: %d", firstRPC.broadcasts)
	}
	// Iter2684: a successful RPC return is not an ACK. A third connection
	// opened after the broadcast must still reject another signed payout.
	thirdDB, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer thirdDB.Close()
	thirdRPC := &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: thirdDB, claim: ids[1]}, nextNonce: 49}
	third := chain.NewEthSender(thirdRPC, signer, 31337, chain.GasPolicy{})
	third.SetJournal(thirdDB)
	third.RequireDurableLiveSafety()
	_, err = third.Send(ctx, secondClaim)
	if !errors.Is(err, ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(err) {
		t.Fatalf("third sender must remain blocked until durable ACK: %v", err)
	}
	if thirdRPC.broadcasts != 0 {
		t.Fatalf("third sender broadcast %d times", thirdRPC.broadcasts)
	}
	var transactions int
	if err := thirdDB.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id IN (?,?)", ids[0], ids[1]).Scan(&transactions); err != nil {
		t.Fatal(err)
	}
	if transactions != 0 {
		t.Fatalf("RPC success cannot manufacture ACK: %d", transactions)
	}
}
