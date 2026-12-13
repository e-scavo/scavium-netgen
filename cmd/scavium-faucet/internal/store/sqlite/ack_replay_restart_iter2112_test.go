package sqlite

import (
	"context"
	"database/sql"
	"testing"

	"github.com/ethereum/go-ethereum/common"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2112: a committed signed acknowledgement survives closing its writer.
// A stale worker reopening the same database must not acknowledge the payout
// again or create a second transaction row. The signed journal remains resolved.
func TestAck2112CommittedReplayAcrossReopenedSQLiteHandles(t *testing.T) {
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	var path, hash string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	evidence := domain.Transaction{Hash: common.HexToHash(hash)}
	if err := s.Ack(ctx, id, evidence); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	stale, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer stale.Close()
	if err := stale.Ack(ctx, id, evidence); err == nil {
		t.Fatal("stale Ack replay accepted after committed payout")
	}
	var status string
	var resolved sql.NullString
	var count int
	if err := stale.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := stale.db.QueryRowContext(ctx, `SELECT resolved_at FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&resolved); err != nil {
		t.Fatal(err)
	}
	if err := stale.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM transactions WHERE request_id=?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if status != "sent" || !resolved.Valid || count != 1 {
		t.Fatalf("replay changed committed evidence: status=%q resolved=%v transactions=%d", status, resolved, count)
	}
}
