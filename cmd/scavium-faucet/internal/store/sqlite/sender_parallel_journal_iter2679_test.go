package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2679: two independently constructed production senders, each with its
// own SQLite connection, race to authorize a payout. Only the winner may
// reach the RPC submission boundary; the losing journal preparation must
// fail closed without broadcasting or acknowledging anything.
func TestSender2679ParallelIndependentConnections(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "parallel.db")
	admin, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	ids := []string{"parallel-2679-a", "parallel-2679-b"}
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
	var wg sync.WaitGroup
	start := make(chan struct{})
	results := make([]error, 2)
	broadcasts := make([]int, 2)
	for i := range ids {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			db, e := Open(path)
			if e != nil {
				results[i] = e
				return
			}
			defer db.Close()
			rpc := &guardedRPC2674{sqliteCrashRPC944: &sqliteCrashRPC944{store: db, claim: ids[i]}, nextNonce: 47}
			sender := chain.NewEthSender(rpc, signer, 31337, chain.GasPolicy{})
			sender.SetJournal(db)
			sender.RequireDurableLiveSafety()
			c := testClaim(ids[i])
			c.TokenType = domain.TokenTypeNative
			c.Address = common.HexToAddress("0x1234567890123456789012345678901234567890")
			<-start
			_, results[i] = sender.Send(ctx, c)
			broadcasts[i] = rpc.broadcasts
		}(i)
	}
	close(start)
	wg.Wait()
	total := broadcasts[0] + broadcasts[1]
	if total != 1 {
		t.Fatalf("expected exactly one RPC submission, got %d; errors=%v", total, results)
	}
	for i, e := range results {
		if broadcasts[i] == 0 && e == nil {
			t.Fatalf("sender %d did not broadcast but returned success", i)
		}
		if broadcasts[i] != 0 && e != nil {
			t.Fatalf("sender %d broadcast but failed: %v", i, e)
		}
		if broadcasts[i] == 0 && !errors.Is(e, ErrUnresolvedSignedTransaction) && !chain.IsSenderBlocked(e) {
			t.Fatalf("loser must fail closed, got %v", e)
		}
	}
	var unresolved int
	if err := admin.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE resolved_at IS NULL").Scan(&unresolved); err != nil {
		t.Fatal(err)
	}
	if unresolved != 1 {
		t.Fatalf("expected one durable unresolved attempt, got %d", unresolved)
	}
	// Iter2680: a third, independently reopened process-equivalent connection
	// must still observe the winner's journal, even after both senders exit.
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	var owner string
	if err := reopened.db.QueryRowContext(ctx, "SELECT claim_id FROM signed_transaction_attempts WHERE resolved_at IS NULL").Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != ids[0] && owner != ids[1] {
		t.Fatalf("unexpected durable owner %q", owner)
	}
	loser := ids[0]
	if owner == loser {
		loser = ids[1]
	}
	var loserHistory int
	if err := reopened.db.QueryRowContext(ctx, "SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=?", loser).Scan(&loserHistory); err != nil {
		t.Fatal(err)
	}
	if loserHistory != 0 {
		t.Fatalf("losing sender wrote %d journal attempts", loserHistory)
	}
	var transfers int
	if err := reopened.db.QueryRowContext(ctx, "SELECT count(*) FROM transactions WHERE request_id IN (?,?)", ids[0], ids[1]).Scan(&transfers); err != nil {
		t.Fatal(err)
	}
	if transfers != 0 {
		t.Fatalf("RPC acceptance must not fabricate an ACK; got %d", transfers)
	}
}
