package sqlite

import (
	"context"
	"math/big"
	"testing"
)

// Closing every connection and reopening the database must preserve the
// idempotency reservation. A new worker must replay the durable claim rather
// than creating a second payout after restart.
func TestIter1658IdempotencySurvivesCloseAndReopen(t *testing.T) {
	first := openTempStore(t)
	var filename string
	if err := first.db.QueryRow("PRAGMA database_list").Scan(new(int), new(string), &filename); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("iter1658-original")
	claim.AmountWei = big.NewInt(9)
	original, err := first.CreateClaimWithIdempotency(context.Background(), claim, "iter1658-restart-key")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	replay := testClaim("iter1658-replay")
	replay.AmountWei = big.NewInt(9)
	got, err := reopened.CreateClaimWithIdempotency(context.Background(), replay, "iter1658-restart-key")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != original.ID {
		t.Fatalf("replay after restart created a second claim: %q != %q", got.ID, original.ID)
	}
}
