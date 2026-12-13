package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

const publicHash6488_24 = "0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497"

func seedPublicClaim6488_24(t *testing.T, s *Store, id string, status domain.ClaimStatus, hash string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, string(status), id); err != nil {
		t.Fatal(err)
	}
	if hash != "" {
		_, err := s.db.ExecContext(ctx, `INSERT INTO transactions
            (request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at)
            VALUES (?,?,?,?,?,?,?,?)`, id, hash,
			"0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4",
			"0xC59cb44013B6671fe4d11A4257053d944Caa5aBB",
			"1000000000000000000", string(status),
			"2026-12-05T19:41:57Z", "2026-12-05T19:42:09Z")
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestPublicPayment6488_24ConfirmedSentAndUnsended(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusSent, domain.ClaimStatusConfirmed} {
		t.Run(string(status), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			seedPublicClaim6488_24(t, s, "payment-6488-24", status, publicHash6488_24)
			c, err := s.GetClaimWithPublicPayment(context.Background(), "payment-6488-24")
			if err != nil {
				t.Fatal(err)
			}
			if c.Transaction == nil || c.Transaction.Hash.Hex() != publicHash6488_24 || c.Transaction.Status != status {
				t.Fatalf("public payment=%+v", c.Transaction)
			}
			internal, err := s.GetClaim(context.Background(), c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if internal.Transaction != nil {
				t.Fatal("internal GetClaim must remain unchanged")
			}
		})
	}
	s := openTempStore(t)
	defer s.Close()
	seedPublicClaim6488_24(t, s, "queued-6488-24", domain.ClaimStatusQueued, "")
	queued, err := s.GetClaimWithPublicPayment(context.Background(), "queued-6488-24")
	if err != nil || queued.Transaction != nil {
		t.Fatalf("queued payment=%+v err=%v", queued.Transaction, err)
	}
}

func TestPublicPayment6488_24RejectsInconsistentEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status domain.ClaimStatus
		hash   string
		change func(*testing.T, *Store)
	}{
		{name: "missing_transaction", status: domain.ClaimStatusConfirmed},
		{name: "malformed_hash", status: domain.ClaimStatusConfirmed, hash: "0x1234"},
		{name: "zero_hash", status: domain.ClaimStatusConfirmed, hash: "0x" + strings.Repeat("0", 64)},
		{name: "wrong_transaction_status", status: domain.ClaimStatusConfirmed, hash: publicHash6488_24, change: func(t *testing.T, s *Store) {
			t.Helper()
			if _, err := s.db.Exec(`UPDATE transactions SET status='sent'`); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "duplicate_transaction", status: domain.ClaimStatusConfirmed, hash: publicHash6488_24, change: func(t *testing.T, s *Store) {
			t.Helper()
			if _, err := s.db.Exec(`INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at)
                SELECT request_id,'0x8ddc764d25e4b7f5ad7f08f98e188cd4e0186e426f260f8d98fbe966da18d320',from_address,to_address,value_wei,status,created_at,updated_at FROM transactions`); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "blob_hash", status: domain.ClaimStatusConfirmed, hash: publicHash6488_24, change: func(t *testing.T, s *Store) {
			t.Helper()
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=CAST(tx_hash AS BLOB)`); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			seedPublicClaim6488_24(t, s, "inconsistent-6488-24", tc.status, tc.hash)
			if tc.change != nil {
				tc.change(t, s)
			}
			got, err := s.GetClaimWithPublicPayment(context.Background(), "inconsistent-6488-24")
			if err == nil || got.Transaction != nil {
				t.Fatalf("expected fail closed, got %+v err=%v", got.Transaction, err)
			}
		})
	}
}

func TestPublicPayment6488_24NotFoundAndCanceled(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	_, err := s.GetClaimWithPublicPayment(context.Background(), "nonexistent-6488-24")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("missing err=%v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = s.GetClaimWithPublicPayment(ctx, "nonexistent-6488-24")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel err=%v", err)
	}
}

// A real service restart reopens the SQLite file. The public hash must be
// reconstructed from durable evidence, not from an in-memory cache.
func TestPublicPayment6488_24AfterStoreReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "restart-public-6488-24.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	seedPublicClaim6488_24(t, first, "reopened-6488-24", domain.ClaimStatusConfirmed, publicHash6488_24)
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	claim, err := second.GetClaimWithPublicPayment(context.Background(), "reopened-6488-24")
	if err != nil {
		t.Fatal(err)
	}
	if claim.Transaction == nil || claim.Transaction.Hash.Hex() != publicHash6488_24 {
		t.Fatalf("reopened payment=%+v", claim.Transaction)
	}
}
