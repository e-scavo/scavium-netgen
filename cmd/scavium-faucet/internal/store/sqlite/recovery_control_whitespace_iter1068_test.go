package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestSendingRecoveryControlWhitespace1068AcrossHandles(t *testing.T) {
	for _, bad := range []string{"sending\n", "\tsending", "SENDING\r", "sending\v", "sending\f"} {
		t.Run(strings.ReplaceAll(bad, "\n", "newline"), func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('ambiguous1068','0x0000000000000000000000000000000000001234','1',?,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, bad)
			if err != nil {
				t.Fatal(err)
			}
			var path string
			if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
				t.Fatal(err)
			}
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			count := 99
			evidence, err := other.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
			if err == nil || !strings.Contains(err.Error(), "ambiguous sending reservation") || evidence != nil || count != 99 {
				t.Fatalf("unsafe inventory evidence=%v count=%d err=%v", evidence, count, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id='ambiguous1068'`); err != nil {
				t.Fatal(err)
			}
			evidence, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 1 {
				t.Fatalf("repaired inventory evidence=%v err=%v", evidence, err)
			}
		})
	}
}
