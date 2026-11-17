package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// Historical signed evidence must remain a recovery barrier across independent
// SQLite handles, even if a current sending claim has a well-formed journal.
func TestRecovery898HistoricalTimestampCorruptionSurvivesPhysicalReopen(t *testing.T) {
	ctx := context.Background()
	s, active := setupSendingRPC235(t)
	var path string
	if err := s.db.QueryRowContext(ctx, `SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	hash, signed, sender := signedFixture93(t, 898)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('history898',?,'1','confirmed','2026-01-01T00:00:00Z','2026-03-01T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('history898',?,?,898,?,31337,'2026-01-02T00:00:00.123456790Z','2026-01-02T00:00:00.123456789Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		reopened, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		count := 898
		_, inspectErr := reopened.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
		if inspectErr == nil || !strings.Contains(inspectErr.Error(), "chronology") {
			reopened.Close()
			t.Fatalf("restart %d accepted corrupt history: %v", i, inspectErr)
		}
		if count != 898 {
			reopened.Close()
			t.Fatalf("restart %d published count %d", i, count)
		}
		var status string
		if err := reopened.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, active).Scan(&status); err != nil || status != "sending" {
			reopened.Close()
			t.Fatalf("restart %d changed active request: %q %v", i, status, err)
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
	}
	repaired, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer repaired.Close()
	if _, err := repaired.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00.123456791Z' WHERE claim_id='history898'`); err != nil {
		t.Fatal(err)
	}
	if _, err := repaired.inspectSendingRecoveryEvidenceWithCount886(ctx, nil); err != nil {
		t.Fatalf("repaired historical evidence rejected: %v", err)
	}
}
