package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// The public address page and direct GET must agree on every payout identity;
// the worker's existing address-list read contract must not gain transactions.
func TestPublicHistory6488_27PaymentParityAndPagination(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	addr := testClaim("ignored").Address
	for _, entry := range []struct {
		id     string
		status domain.ClaimStatus
		hash   string
	}{
		{"history-confirmed-6488-27", domain.ClaimStatusConfirmed, publicHash6488_24},
		{"history-sent-6488-27", domain.ClaimStatusSent, "0x" + strings.Repeat("b", 64)},
		{"history-queued-6488-27", domain.ClaimStatusQueued, ""},
		{"history-paused-6488-27", domain.ClaimStatusPaused, ""},
	} {
		seedPublicClaim6488_24(t, s, entry.id, entry.status, entry.hash)
	}
	ctx := context.Background()
	internal, err := s.ListClaimsByAddressPage(ctx, addr, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	page, err := s.ListClaimsByAddressPageWithPublicPayments(ctx, addr, 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 4 || len(internal) != 4 {
		t.Fatalf("history lengths %d %d", len(page), len(internal))
	}
	for i, c := range page {
		if c.ID != internal[i].ID {
			t.Fatalf("pagination order changed %q vs %q", c.ID, internal[i].ID)
		}
		if internal[i].Transaction != nil {
			t.Fatal("internal read unexpectedly includes payment")
		}
		direct, err := s.GetClaimWithPublicPayment(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		if c.Status == domain.ClaimStatusSent || c.Status == domain.ClaimStatusConfirmed {
			if c.Transaction == nil || direct.Transaction == nil || c.Transaction.Hash != direct.Transaction.Hash || c.Transaction.Hash.Hex() == "" {
				t.Fatalf("payout mismatch on %s", c.ID)
			}
		} else if c.Transaction != nil || direct.Transaction != nil {
			t.Fatalf("unpaid history leaked a hash: %s", c.ID)
		}
	}
	for off := 0; off < len(page); off++ {
		small, err := s.ListClaimsByAddressPageWithPublicPayments(ctx, addr, 1, off)
		if err != nil || len(small) != 1 || small[0].ID != page[off].ID {
			t.Fatalf("page at offset %d: %+v %v", off, small, err)
		}
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	again, err := reopened.ListClaimsByAddressPageWithPublicPayments(ctx, addr, 10, 0)
	if err != nil || len(again) != len(page) || again[0].ID != page[0].ID {
		t.Fatalf("SQLite reopen history=%v err=%v", again, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = reopened.ListClaimsByAddressPageWithPublicPayments(canceled, addr, 10, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled history %v", err)
	}
}

func TestPublicHistory6488_27CorruptionFailsClosed(t *testing.T) {
	for _, tc := range []struct {
		name string
		sql  string
	}{
		{"missing_transaction", "DELETE FROM transactions"},
		{"corrupt_hash", "UPDATE transactions SET tx_hash='invalid'"},
		{"contradictory_status", "UPDATE transactions SET status='sent'"},
		{"binary_hash", "UPDATE transactions SET tx_hash=CAST(tx_hash AS BLOB)"},
		{"duplicate_transaction", `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at)
   SELECT request_id,'0x8ddc764d25e4b7f5ad7f08f98e188cd4e0186e426f260f8d98fbe966da18d320',from_address,to_address,value_wei,status,created_at,updated_at FROM transactions`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			seedPublicClaim6488_24(t, s, "corrupt-history-6488-27", domain.ClaimStatusConfirmed, publicHash6488_24)
			if _, err := s.db.Exec(tc.sql); err != nil {
				t.Fatal(err)
			}
			list, err := s.ListClaimsByAddressPageWithPublicPayments(context.Background(), testClaim("ignored").Address, 10, 0)
			if err == nil || len(list) != 0 {
				t.Fatalf("corrupt history should fail, claims=%+v err=%v", list, err)
			}
		})
	}
}
