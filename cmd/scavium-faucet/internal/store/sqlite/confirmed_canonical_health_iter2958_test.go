package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum"
	"testing"
)

func TestCanonicalAuditHealth2958SuccessFailureAndRecovery(t *testing.T) {
	s, _ := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	initial, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || initial.Successes != 0 || initial.Failures != 0 {
		t.Fatalf("initial %+v %v", initial, err)
	}
	if _, err = s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: errors.New("offline")}, 1); err == nil {
		t.Fatal("expected RPC failure")
	}
	failed, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || failed.Failures != 1 || failed.Successes != 0 || failed.LastFailureUnix == 0 || failed.LastError == "" || failed.Cursor != "" {
		t.Fatalf("failed %+v %v", failed, err)
	}
	if n, err := s.RunCanonicalAuditCycleLeased2948(ctx, auditRPC2937{err: ethereum.NotFound}, 1); err != nil || n != 1 {
		t.Fatalf("recovery %d %v", n, err)
	}
	good, err := s.CanonicalAuditHealth2958(ctx)
	if err != nil || good.Failures != 1 || good.Successes != 1 || good.LastCount != 1 || good.LastSuccessUnix == 0 || good.LastError != "" || good.Cursor == "" || good.LeaseActive {
		t.Fatalf("good %+v %v", good, err)
	}
}
