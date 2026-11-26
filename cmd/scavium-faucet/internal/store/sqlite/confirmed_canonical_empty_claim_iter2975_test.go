package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestCanonicalAudit2975EmptyDurableClaimCannotDisappearBehindCursor(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `UPDATE reconciliation_confirmations SET claim_id='' WHERE claim_id=?`, id); err != nil {
		t.Fatal(err)
	}
	// The empty ID is not selected by the keyset query claim_id > ''.
	// A silent empty page would conceal a corrupt persisted confirmation.
	page, err := s.AuditConfirmedCanonicalPage2939(ctx, auditRPC2937{}, "", 10)
	if err == nil || !strings.Contains(err.Error(), "empty durable claim ID") || len(page) != 0 {
		t.Fatalf("corrupt confirmation skipped: page=%+v err=%v", page, err)
	}
}
