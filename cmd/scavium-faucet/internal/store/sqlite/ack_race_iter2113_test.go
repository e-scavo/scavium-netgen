package sqlite

import (
	"context"
	"database/sql"
	"sync"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2113: two independent SQLite connections racing to acknowledge the
// same signed payout must never both commit. Check the durable transaction
// cardinality rather than relying solely on returned errors.
func TestAck2113ConcurrentSignedAcknowledgementsCommitOnce(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	ctx := context.Background()
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	other, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	start := make(chan struct{})
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for _, store := range []*Store{s, other} {
		wg.Add(1)
		go func(store *Store) { defer wg.Done(); <-start; results <- store.Ack(ctx, id, evidence) }(store)
	}
	close(start)
	wg.Wait()
	close(results)
	successes := 0
	for err := range results {
		if err == nil {
			successes++
		}
	}
	if successes != 1 {
		t.Fatalf("expected one committed Ack, got %d", successes)
	}
	var status string
	var resolved sql.NullString
	var count int
	if err := other.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := other.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := other.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid || count != 1 {
		t.Fatalf("concurrent Ack corrupted evidence: status=%q resolved=%v rows=%d", status, resolved, count)
	}
}
