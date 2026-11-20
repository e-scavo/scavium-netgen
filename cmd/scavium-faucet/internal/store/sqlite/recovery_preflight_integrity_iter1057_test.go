package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A separate SQLite connection must see the same invalid reservation as the
// operator inspector, even though no signed journal exists for this claim.
func TestRecoveryPreflight1057RejectsCorruptSendingAcrossHandles(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"zero amount", "amount_wei", "0"},
		{"negative amount", "amount_wei", "-7"},
		{"nondecimal amount", "amount_wei", "bogus"},
		{"negative retries", "retry_count", "-1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("preflight-1057")
			claim.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', updated_at=? WHERE id=?`, formatTime(time.Now().UTC()), claim.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id=?`, tc.value, claim.ID); err != nil {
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
			evidence, err := other.InspectSendingRecoveryEvidence(ctx)
			if err == nil || !strings.Contains(err.Error(), "invalid sending reservation amount or retry count") || len(evidence) != 0 {
				t.Fatalf("expected fail closed evidence=%v err=%v", evidence, err)
			}
			repair := "100"
			if tc.column == "retry_count" {
				repair = "0"
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id=?`, repair, claim.ID); err != nil {
				t.Fatal(err)
			}
			evidence, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 1 || evidence[0].Classification != SendingNoJournal {
				t.Fatalf("expected unsigned reservation after repair evidence=%v err=%v", evidence, err)
			}
		})
	}
}

// Iter1058: the actual renewing worker callback must stop before RPC or any
// journal mutation when the SQLite reservation itself is corrupt.
func TestWorkerPreflight1058RejectsCorruptUnsignedReservation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("worker-preflight-1058")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', amount_wei='0' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "integrity-1058", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil || !strings.Contains(err.Error(), "invalid sending reservation amount or retry count") {
		t.Fatalf("worker accepted corrupt payout: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted payout")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "sending" {
		t.Fatalf("preflight mutated claim: %s", status)
	}
}
