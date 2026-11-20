package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

func TestRecoveryHistoricalAmount1062FailsClosedAcrossHandles(t *testing.T) {
	for _, tc := range []struct {
		name    string
		column  string
		corrupt any
	}{
		{"negative amount", "amount_wei", "-1"},
		{"binary amount", "amount_wei", []byte("1")},
		{"zero amount", "amount_wei", "0"},
		{"negative retry", "retry_count", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			hash, signed, sender := signedFixture93(t, 1062)
			if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('historical1062',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('historical1062',?,?,1062,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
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
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id='historical1062'", tc.corrupt); err != nil {
				t.Fatal(err)
			}
			count := 42
			evidence, err := other.inspectSendingRecoveryEvidenceWithCount886(ctx, &count)
			if err == nil || !strings.Contains(err.Error(), "invalid signed journal parent amount or retry count") || evidence != nil || count != 42 {
				t.Fatalf("fail closed evidence=%v count=%d err=%v", evidence, count, err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id='historical1062'", map[string]any{"amount_wei": "1", "retry_count": 0}[tc.column]); err != nil {
				t.Fatal(err)
			}
			evidence, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 0 {
				t.Fatalf("repaired history evidence=%v err=%v", evidence, err)
			}
		})
	}
}

// Iter1063: startup preflight must reject corrupt *resolved* history even when
// there is no active sending claim and no unresolved journal to reconcile.
func TestWorkerPreflight1063RejectsCorruptResolvedHistory(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	hash, signed, sender := signedFixture93(t, 1063)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES('historical1063',?,'1','confirmed','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, common.HexToAddress("0x1234").Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES('historical1063',?,?,1063,?,31337,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, hash.Hex(), signed, sender.Hex()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='0' WHERE id='historical1063'`); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "history-1063", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil || !strings.Contains(err.Error(), "invalid signed journal parent amount or retry count") {
		t.Fatalf("preflight accepted corrupt historical journal: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted payout")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id='historical1063'`).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "confirmed" {
		t.Fatalf("preflight modified confirmed history: %q", status)
	}
}
