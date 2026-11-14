package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestWatcherDoesNotReleaseUnresolvedSignedAttempt(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id := "watcher-journal-guard"
	addr := common.HexToAddress("0x1234")
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?, ?, '1', 'sending', '2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, addr.Hex())
	if err != nil {
		t.Fatal(err)
	}
	hash, signed, signer := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, id, hash, signed, 7, signer, 31337); err != nil {
		t.Fatal(err)
	}
	stuck, err := s.ListStuckSending(ctx, time.Minute, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, claim := range stuck {
		if claim.ID == id {
			t.Fatal("unresolved signed attempt exposed for automatic requeue")
		}
	}
	if err := s.FailTransaction(ctx, id, "stuck"); !errors.Is(err, ErrUnresolvedSignedTransaction) {
		t.Fatalf("fail transaction: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, id).Scan(&status); err != nil || status != "sending" {
		t.Fatalf("status=%q err=%v", status, err)
	}
}
