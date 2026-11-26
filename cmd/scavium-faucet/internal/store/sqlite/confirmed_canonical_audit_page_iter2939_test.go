package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum"
	"testing"
)

// A cursor beyond the existing confirmation must yield an empty page without
// contacting RPC; the first page remains compatible with the legacy API.
func TestCanonicalAudit2939KeysetPage(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	rpc := auditRPC2937{err: ethereum.NotFound}
	first, err := s.AuditConfirmedCanonicalPage2939(ctx, rpc, "", 1)
	if err != nil || len(first) != 1 || first[0].ClaimID != id || first[0].Status != "missing_receipt" {
		t.Fatalf("first=%+v err=%v", first, err)
	}
	next, err := s.AuditConfirmedCanonicalPage2939(ctx, rpc, first[0].ClaimID, 1)
	if err != nil || len(next) != 0 {
		t.Fatalf("next=%+v err=%v", next, err)
	}
	legacy, err := s.AuditConfirmedCanonical2937(ctx, rpc, 1)
	if err != nil || len(legacy) != 1 || legacy[0].ClaimID != id {
		t.Fatalf("legacy=%+v err=%v", legacy, err)
	}
}
