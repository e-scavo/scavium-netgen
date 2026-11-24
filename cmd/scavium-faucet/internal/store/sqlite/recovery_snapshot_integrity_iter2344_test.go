package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// Iter2344-2347: the schema permits only one unresolved attempt. Bounded
// recovery must still validate resolved history outside the selected page.
func seedRecoverySnapshot2344(t *testing.T, s *Store, id string, nonce uint64) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	hash, signed, signer := signedFixture93(t, nonce)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts (claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, id, hash.Hex(), signed, int64(nonce), signer.Hex(), 31337, time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
}

func TestRecovery2344BoundedPagePreservesSingleUnresolvedEvidence(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedRecoverySnapshot2344(t, s, "page-good", 71)
	all, err := s.ListUnresolvedSignedAttempts(context.Background())
	if err != nil || len(all) != 1 {
		t.Fatalf("all=%d err=%v", len(all), err)
	}
	for _, limit := range []int{0, 1, 2, 1000} {
		got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), limit)
		if err != nil || len(got) != 1 || got[0].Hash != all[0].Hash {
			t.Fatalf("limit=%d got=%v err=%v", limit, got, err)
		}
	}
}

func TestRecovery2345BoundedPageRejectsMalformedResolvedHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedRecoverySnapshot2344(t, s, "page-history", 72)
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET resolved_at='2025-01-01T00:00:00Z' WHERE claim_id='page-history'`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), 1); err == nil {
		t.Fatalf("bounded snapshot hid corrupt resolved chronology: %+v", got)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal changed: %d %v", n, err)
	}
}

func TestRecovery2346BoundedPageRejectsCorruptUnresolvedSignature(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedRecoverySnapshot2344(t, s, "page-signature", 73)
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET signed_tx=x'010203' WHERE claim_id='page-signature'`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.listUnresolvedSignedAttemptsLimited323(context.Background(), 1); err == nil {
		t.Fatalf("bounded snapshot accepted corrupt signature: %+v", got)
	}
}

func TestRecovery2347BoundedPageRejectsCancelledContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	seedRecoverySnapshot2344(t, s, "page-cancel", 74)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := s.listUnresolvedSignedAttemptsLimited323(ctx, 1); err == nil || len(got) != 0 || !strings.Contains(err.Error(), "canceled") {
		t.Fatalf("cancel returned %v %v", got, err)
	}
}
