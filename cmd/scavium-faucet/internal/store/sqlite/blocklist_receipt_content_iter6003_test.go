package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// A corrupted receipt cannot rewrite the original request's reason or
// version, even if its corresponding blocklist row was rewritten in tandem.
func TestBlocklist6003ReplayRejectsCoordinatedReasonAndGenerationDrift(t *testing.T) {
	for _, drift := range []string{"reason", "generation"} {
		t.Run(drift, func(t *testing.T) {
			ctx := context.Background()
			s := openTempStore(t)
			const keyValue = "2001:db8::33"
			call := func() error {
				return s.AdminBlocklistWithAuditKey(ctx, true, abuse.KeyTypeIP, keyValue, "original", "operator", "key6003")
			}
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if err := call(); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_blocklist_receipt_no_update`); err != nil {
				t.Fatal(err)
			}
			switch drift {
			case "reason":
				if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist SET reason='forged' WHERE key_type='ip' AND key_value=?`, keyValue); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist_request_results SET result_reason='forged' WHERE request_key='key6003'`); err != nil {
					t.Fatal(err)
				}
			case "generation":
				earlier := "2020-01-01T00:00:00Z"
				if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist SET blocked_at=? WHERE key_type='ip' AND key_value=?`, earlier, keyValue); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist_request_results SET state_generation=? WHERE request_key='key6003'`, earlier); err != nil {
					t.Fatal(err)
				}
			}
			if err := call(); !errors.Is(err, ErrBlocklistReplayStateConflict) {
				t.Fatalf("coordinated %s drift accepted: %v", drift, err)
			}
		})
	}
}

func TestBlocklist6004RemoveReceiptRejectsForgedGeneration(t *testing.T) {
	ctx := context.Background()
	s := openTempStore(t)
	call := func() error {
		return s.AdminBlocklistWithAuditKey(ctx, false, abuse.KeyTypeIP, "203.0.113.44", "cleanup", "operator", "key6004")
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if err := call(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER admin_blocklist_receipt_no_update`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_blocklist_request_results SET state_generation='2020-01-01T00:00:00Z' WHERE request_key='key6004'`); err != nil {
		t.Fatal(err)
	}
	if err := call(); !errors.Is(err, ErrBlocklistReplayStateConflict) {
		t.Fatalf("forged remove receipt accepted: %v", err)
	}
}
