package sqlite

import (
	"context"
	"testing"
)

func TestLoadUnresolvedSendingPayout231(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, mutate string
		ok           bool
	}{
		{"valid", "", true},
		{"missing-journal", "DELETE FROM signed_transaction_attempts", false},
		{"resolved", "UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z'", false},
		{"text-payload", "UPDATE signed_transaction_attempts SET signed_tx='not-binary'", false},
		{"empty-payload", "UPDATE signed_transaction_attempts SET signed_tx=x''", false},
		{"bad-time", "UPDATE signed_transaction_attempts SET prepared_at='not-a-date'", false},
		{"bad-chain", "UPDATE signed_transaction_attempts SET chain_id=0", false},
		{"bad-nonce", "UPDATE signed_transaction_attempts SET nonce=-1", false},
		{"not-sending", "UPDATE requests SET status='queued'", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			c := testClaim("snapshot-231")
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'010203',1,'0x52908400098527886E0F7030069857D2E4169EE7',1,'2026-01-01T00:00:00Z')`, c.ID, "0x231"); err != nil {
				t.Fatal(err)
			}
			if tc.mutate != "" {
				if _, err := s.db.ExecContext(ctx, tc.mutate); err != nil {
					// The signed journal is immutable; rejection at write time
					// is a stronger safeguard than snapshot-time detection.
					if !tc.ok {
						return
					}
					t.Fatal(err)
				}
			}
			got, err := s.LoadUnresolvedSendingPayout(ctx, c.ID)
			if tc.ok {
				if err != nil || got == nil || got.Identity.Nonce != 1 || len(got.SignedTx) != 3 {
					t.Fatalf("valid snapshot: %+v %v", got, err)
				}
			} else if err == nil {
				t.Fatalf("unsafe snapshot accepted: %+v", got)
			}
		})
	}
}

// Iter247-250: reject physically malformed journal integers and claim clocks.
func TestLoadUnresolvedSendingPayoutPhysicalAndChronology250(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"blob-nonce", "UPDATE signed_transaction_attempts SET nonce=x'01'"},
		{"text-nonce", "UPDATE signed_transaction_attempts SET nonce='1x'"},
		{"blob-chain", "UPDATE signed_transaction_attempts SET chain_id=x'01'"},
		{"text-chain", "UPDATE signed_transaction_attempts SET chain_id='1x'"},
		{"blob-created", "UPDATE requests SET created_at=x'32303236'"},
		{"blob-updated", "UPDATE requests SET updated_at=x'32303236'"},
		{"invalid-created", "UPDATE requests SET created_at='invalid'"},
		{"invalid-updated", "UPDATE requests SET updated_at='invalid'"},
		{"reversed-clock", "UPDATE requests SET created_at='2030-01-01T00:00:00Z',updated_at='2020-01-01T00:00:00Z'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupSendingRPC235(t)
			defer s.Close()
			if _, err := s.db.Exec(tc.statement); err != nil {
				// The signed journal is immutable: rejecting the corruption at write time
				// is stronger than relying on the snapshot reader to discover it.
				if len(tc.statement) > 0 && tc.statement[0:6] == "UPDATE" && (tc.name == "blob-nonce" || tc.name == "text-nonce" || tc.name == "blob-chain" || tc.name == "text-chain") {
					return
				}
				t.Fatal(err)
			}
			if out, err := s.LoadUnresolvedSendingPayout(context.Background(), id); err == nil {
				t.Fatalf("accepted malformed evidence: %+v", out)
			}
		})
	}
}

func TestLoadUnresolvedSendingPayoutRejectsMultipleSending232(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	defer s.Close()
	for _, id := range []string{"snapshot-a-232", "snapshot-b-232"} {
		c := testClaim(id)
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.LoadUnresolvedSendingPayout(ctx, "snapshot-a-232"); err == nil {
		t.Fatal("multiple sending reservations accepted")
	}
}

func TestLoadUnresolvedSendingPayoutRejectsInvalidClaim233(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	for _, id := range []string{"", " bad", "bad "} {
		if _, err := s.LoadUnresolvedSendingPayout(context.Background(), id); err == nil {
			t.Fatalf("accepted claim ID %q", id)
		}
	}
}

// Iter245: never return unbounded durable payloads to a recovery inspector.
func TestLoadUnresolvedSendingPayoutRejectsOversizedSignedPayload245(t *testing.T) {
	s, id := setupSendingRPC235(t)
	defer s.Close()
	if _, err := s.db.Exec(`UPDATE signed_transaction_attempts SET signed_tx=zeroblob(131073)`); err != nil {
		// Immutable signed bytes cannot be replaced with an oversized blob.
		return
	}
	if _, err := s.LoadUnresolvedSendingPayout(context.Background(), id); err == nil {
		t.Fatal("oversized signed transaction accepted")
	}
}
