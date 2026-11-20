package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestRecoveryHistoricalRecipient1064FailsClosedAcrossHandles(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corrupt any
	}{
		{"invalid", "not-an-evm-address"},
		{"binary", []byte("0x0000000000000000000000000000000000001234")},
		{"padded", " 0x0000000000000000000000000000000000001234 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 1064)
			good := common.HexToAddress("0x1234").Hex()
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('historical1064',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, good); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('historical1064',?,?,1064,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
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
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='historical1064'`, tc.corrupt); err != nil {
				t.Fatal(err)
			}
			count := 17
			got, err := other.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
			if err == nil || !strings.Contains(err.Error(), "invalid signed journal parent recipient") || got != nil || count != 17 {
				t.Fatalf("accepted historical corruption evidence=%v count=%d err=%v", got, count, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET address=? WHERE id='historical1064'`, good); err != nil {
				t.Fatal(err)
			}
			got, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(got) != 0 {
				t.Fatalf("repaired history evidence=%v err=%v", got, err)
			}
		})
	}
}
