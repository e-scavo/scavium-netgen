package sqlite

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A durable administrative receipt must not certify a claim as safely cancelled
// or retried after payout history has appeared without changing updated_at.
func TestClaimControl5945ReplayRejectsLaterPayoutHistory(t *testing.T) {
	for _, retry := range []bool{false, true} {
		for _, history := range []string{"signed", "transaction"} {
			t.Run(fmt.Sprintf("retry=%v/%s", retry, history), func(t *testing.T) {
				s := openTempStore(t)
				ctx := context.Background()
				claim := testClaim("claim5945")
				if retry {
					claim.Status = domain.ClaimStatusFailed
				} else {
					claim.Status = domain.ClaimStatusQueued
				}
				if _, err := s.CreateClaim(ctx, claim); err != nil {
					t.Fatal(err)
				}
				call := func() error { return s.AdminClaimControlWithAuditKey(ctx, retry, claim.ID, "operator", "key5945") }
				if err := call(); err != nil {
					t.Fatal(err)
				}
				if err := call(); err != nil {
					t.Fatalf("valid replay: %v", err)
				}
				var oldUpdated string
				if err := s.db.QueryRowContext(ctx, "SELECT updated_at FROM requests WHERE id=?", claim.ID).Scan(&oldUpdated); err != nil {
					t.Fatal(err)
				}
				switch history {
				case "transaction":
					_, err := s.db.ExecContext(ctx, `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,created_at,updated_at) VALUES (?,?,'0xsender','0xreceiver','1','pending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, claim.ID, "0x"+fmt.Sprint(retry)+"5945")
					if err != nil {
						t.Fatal(err)
					}
				case "signed":
					_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',100,'0xabc',31337,'2026-01-01T00:00:00Z')`, claim.ID, "0x"+fmt.Sprint(retry)+"signed5945")
					if err != nil {
						t.Fatal(err)
					}
				}
				var newUpdated string
				if err := s.db.QueryRowContext(ctx, "SELECT updated_at FROM requests WHERE id=?", claim.ID).Scan(&newUpdated); err != nil {
					t.Fatal(err)
				}
				if newUpdated != oldUpdated {
					t.Fatalf("history affected row timestamp %q != %q", newUpdated, oldUpdated)
				}
				if err := call(); !errors.Is(err, ErrClaimControlReplayStateConflict) {
					t.Fatalf("unsafe replay after %s: %v", history, err)
				}
				var n int
				if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM admin_claim_control_results WHERE request_key='key5945'").Scan(&n); err != nil || n != 1 {
					t.Fatalf("receipt mutated %d %v", n, err)
				}
			})
		}
	}
}
