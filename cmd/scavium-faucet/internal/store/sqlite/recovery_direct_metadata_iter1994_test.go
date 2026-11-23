package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestDirectUnsigned1994RejectsMetadataBlob(t *testing.T) {
	for _, column := range []string{"reason", "token_id", "token_symbol", "campaign_id", "invitation_code"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			now := formatTime(time.Now().UTC().Add(-time.Minute))
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, "direct-1994", "0x0000000000000000000000000000000000001234", "1", "sending", now, now)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST('bad' AS BLOB) WHERE id='direct-1994'`); err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseUnsentClaim(ctx, "direct-1994"); err == nil || !strings.Contains(err.Error(), "metadata storage") {
				t.Fatalf("release accepted %s: %v", column, err)
			}
			if err := s.Fail(ctx, "direct-1994", "retry", 3); err == nil || !strings.Contains(err.Error(), "metadata storage") {
				t.Fatalf("fail accepted %s: %v", column, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='direct-1994'`).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("state changed: %q %v", status, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`='repaired' WHERE id='direct-1994'`); err != nil {
				t.Fatal(err)
			}
			if err := s.ReleaseUnsentClaim(ctx, "direct-1994"); err != nil {
				t.Fatalf("repair rejected: %v", err)
			}
		})
	}
}
