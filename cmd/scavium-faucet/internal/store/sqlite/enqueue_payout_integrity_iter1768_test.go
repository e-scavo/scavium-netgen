package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestEnqueue1768RejectsTransactionHistoryInReceivedAndQueued(t *testing.T) {
	for _, status := range []domain.ClaimStatus{domain.ClaimStatusReceived, domain.ClaimStatusQueued} {
		t.Run(string(status), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("enqueue-history-1768")
			c.Status = status
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO transactions (request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, c.ID, "0x1768", "0x01", "0x02", "1", "sent", "2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z")
			if err != nil {
				t.Fatal(err)
			}
			if err := s.Enqueue(ctx, c.ID); err == nil || !strings.Contains(err.Error(), "transaction history") {
				t.Fatalf("expected transaction history rejection: %v", err)
			}
			got, err := s.GetClaim(ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != status {
				t.Fatalf("status changed %s -> %s", status, got.Status)
			}
		})
	}
}

func TestEnqueue1769RejectsInvalidEVMEvidence(t *testing.T) {
	over := new(big.Int).Lsh(big.NewInt(1), 256).String()
	cases := []struct {
		name, col string
		value     any
	}{
		{"oversized_amount", "amount_wei", over},
		{"negative_decimals", "token_decimals", -1},
		{"large_decimals", "token_decimals", 256},
		{"blob_amount", "amount_wei", []byte("1")},
		{"blob_decimals", "token_decimals", []byte("18")},
		{"blob_retries", "retry_count", []byte("0")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("enqueue-evm-1769")
			c.Status = domain.ClaimStatusReceived
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.col+"=? WHERE id=?", tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			if err := s.Enqueue(ctx, c.ID); err == nil {
				t.Fatal("accepted corrupt received evidence")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, "SELECT status FROM requests WHERE id=?", c.ID).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "received" {
				t.Fatalf("unexpected status %s", status)
			}
		})
	}
}

func TestEnqueue1770AcceptsMaximumUint256(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("enqueue-max-1770")
	c.Status = domain.ClaimStatusReceived
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	maximum := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1)).String()
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei=?,token_decimals=255 WHERE id=?`, maximum, c.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Enqueue(ctx, c.ID); err != nil {
		t.Fatalf("maximum valid EVM evidence rejected: %v", err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.ClaimStatusQueued {
		t.Fatalf("status=%s", got.Status)
	}
}
