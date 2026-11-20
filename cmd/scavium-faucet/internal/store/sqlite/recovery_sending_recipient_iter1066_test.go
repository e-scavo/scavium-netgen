package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestSendingRecipient1066FailsClosedAcrossHandles(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"invalid", "not-an-address"},
		{"binary", []byte("0x0000000000000000000000000000000000001234")},
		{"padded", " 0x0000000000000000000000000000000000001234 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			good := common.HexToAddress("0x1234").Hex()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('sending1066',?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, good); err != nil {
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
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='sending1066'`, tc.value); err != nil {
				t.Fatal(err)
			}
			count := 19
			got, err := other.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
			if err == nil || !strings.Contains(err.Error(), "invalid sending reservation recipient") || got != nil || count != 19 {
				t.Fatalf("corrupt recipient accepted: evidence=%v count=%d err=%v", got, count, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='sending1066'`, good); err != nil {
				t.Fatal(err)
			}
			got, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(got) != 1 || got[0].ClaimID != "sending1066" {
				t.Fatalf("repaired inventory=%v err=%v", got, err)
			}
		})
	}
}
