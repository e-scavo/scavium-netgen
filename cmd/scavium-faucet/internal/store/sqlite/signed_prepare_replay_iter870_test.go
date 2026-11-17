package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestPrepareSigned870RejectsResolvedClaimReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES ('replay870', ?, '1', 'sending', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex())
	if err != nil {
		t.Fatal(err)
	}
	hash, payload, signer := signedFixture93(t, 7)
	if err := s.PrepareSignedTransaction(ctx, "replay870", hash, payload, 7, signer, 31337); err != nil {
		t.Fatal(err)
	}
	if err := s.Ack(ctx, "replay870", domain.Transaction{Hash: hash}); err != nil {
		t.Fatal(err)
	}
	// Simulate an externally corrupted state: a previously paid claim is sending again.
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id='replay870'`); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "replay870", hash, payload, 7, signer, 31337); err == nil || !strings.Contains(err.Error(), "signed payout history") {
		t.Fatalf("replay must be rejected: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='replay870'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("journal modified: count=%d err=%v", count, err)
	}
}

func TestPrepareSigned870RejectsInvalidCaller(t *testing.T) {
	var nilStore *Store
	if err := nilStore.PrepareSignedTransaction(context.Background(), "x", common.Hash{}, nil, 0, common.Address{}, 1); err == nil {
		t.Fatal("nil store accepted")
	}
	s := openTempStore(t)
	defer s.Close()
	if err := s.PrepareSignedTransaction(nil, "x", common.Hash{}, nil, 0, common.Address{}, 1); err == nil {
		t.Fatal("nil context accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.PrepareSignedTransaction(ctx, "x", common.Hash{}, nil, 0, common.Address{}, 1); err != context.Canceled {
		t.Fatalf("cancelled context: %v", err)
	}
}
