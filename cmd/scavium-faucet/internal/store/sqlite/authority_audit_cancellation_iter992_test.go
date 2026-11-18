package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A formatter may cancel the request while an administrative transaction is
// open. The policy mutation and its audit must both roll back.
func TestAuthorityAudit992CancelDuringPolicyFormatter(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := s.ClearRuntimePolicyWithAudit(ctx, "admin", func(domain.RuntimePolicy) string {
		cancel()
		return "before"
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(context.Background(), `SELECT count(*) FROM admin_audit_logs WHERE action = 'clear_runtime_policy'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cancelled transaction wrote %d audit rows", count)
	}
}
