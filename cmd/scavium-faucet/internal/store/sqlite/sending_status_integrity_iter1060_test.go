package sqlite

import (
	"context"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A second SQLite handle must not mistake an out-of-band malformed sending
// status for absence of any outstanding reservation.
func TestSendingInspection1060RejectsAmbiguousStatusAcrossHandles(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value any
	}{
		{"padded", " sending "},
		{"case changed", "SENDING"},
		{"binary", []byte("sending")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			claim := testClaim("status-integrity-1060")
			claim.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=? WHERE id=?`, tc.value, claim.ID); err != nil {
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
			if err == nil || !strings.Contains(err.Error(), "ambiguous sending reservation status") || len(evidence) != 0 {
				t.Fatalf("expected fail closed evidence=%v err=%v", evidence, err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
				t.Fatal(err)
			}
			evidence, err = other.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 1 || evidence[0].Classification != SendingNoJournal {
				t.Fatalf("expected repaired reservation evidence=%v err=%v", evidence, err)
			}
		})
	}
}

// Iter1061: the worker preflight must inherit the same fail-closed check,
// not merely the operator-facing inspector.
func TestWorkerPreflight1061RejectsAmbiguousSendingStatus(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("worker-status-1061")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=' sending ' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	rpc := &reconciliationRPC86{chainID: 31337, height: 102}
	cb := s.ConfirmedRecoveryPreflight422(ConfirmedRecoveryPreflightConfig422{Client: rpc, MinConfirmations: 3, Owner: "status-1061", LeaseTTL: time.Second, MaxClaims: 1})
	if err := cb(ctx); err == nil || !strings.Contains(err.Error(), "ambiguous sending reservation status") {
		t.Fatalf("preflight accepted ambiguous reservation: %v", err)
	}
	if rpc.sends != 0 {
		t.Fatal("preflight broadcasted payout")
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, claim.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != " sending " {
		t.Fatalf("preflight mutated reservation: %q", status)
	}
}
