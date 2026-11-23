package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingExit1989RejectsBlobMetadata(t *testing.T) {
	for _, field := range []string{"token_id", "token_symbol", "campaign_id", "invitation_code"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('metadata-1989','0x0000000000000000000000000000000000001234','1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+field+`=CAST('sample' AS BLOB) WHERE id='metadata-1989'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "metadata-1989"); err == nil || !strings.Contains(err.Error(), "evidence") {
				t.Fatalf("release accepted blob %s: %v", field, err)
			}
			if err = s.Fail(ctx, "metadata-1989", "retry", 3); err == nil || !strings.Contains(err.Error(), "evidence") {
				t.Fatalf("fail accepted blob %s: %v", field, err)
			}
			var status string
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='metadata-1989'`).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != "sending" {
				t.Fatalf("corrupt reservation transitioned: %s", status)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE requests SET `+field+`='' WHERE id='metadata-1989'`)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseUnsentClaim(ctx, "metadata-1989"); err != nil {
				t.Fatalf("repaired release: %v", err)
			}
		})
	}
}
