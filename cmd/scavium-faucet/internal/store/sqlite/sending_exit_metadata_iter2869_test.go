package sqlite

import (
	"context"
	"testing"
)

// A direct unsigned exit must not bypass the UTF-8 metadata validation used
// when reserving a queued claim. Rejected exits leave the reservation intact.
func TestSendingExit2869RejectsInvalidUTF8Metadata(t *testing.T) {
	for _, column := range []string{"reason", "token_id", "token_symbol", "campaign_id", "invitation_code"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('metadata-2869','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST(x'ff' AS TEXT) WHERE id='metadata-2869'`); err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseUnsentClaim(ctx, "metadata-2869"); err == nil {
				t.Fatal("release accepted invalid UTF-8 metadata")
			}
			if err := s.Fail(ctx, "metadata-2869", "retry", 3); err == nil {
				t.Fatal("fail accepted invalid UTF-8 metadata")
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='metadata-2869'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("partial transition: %s", status)
			}
		})
	}
}

// Valid Unicode metadata is legitimate and must not block an unsigned release.
func TestSendingExit2870AllowsValidUnicodeMetadata(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at,reason,token_symbol,campaign_id,invitation_code) VALUES('metadata-2870','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z','revisión válida','Símbolo','campaña','invitación')`); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUnsentClaim(ctx, "metadata-2870"); err != nil {
		t.Fatalf("valid Unicode metadata rejected: %v", err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='metadata-2870'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "queued" {
		t.Fatalf("expected queued after release, got %s", status)
	}
}
