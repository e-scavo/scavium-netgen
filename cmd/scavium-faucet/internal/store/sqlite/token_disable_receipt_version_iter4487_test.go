package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestToken4487DisableReceiptRejectsSubsequentDisabledMutation(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	seedToken4459(t, s, "token-4487")
	key := "disable-4487"
	if err := s.DisableTokenWithAuditKey(ctx, "token-4487", "operator", key); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token-4487", "operator", key); err != nil {
		t.Fatalf("immediate replay: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET updated_at='2099-01-01T00:00:00Z' WHERE id=?`, "token-4487"); err != nil {
		t.Fatal(err)
	}
	if err := s.DisableTokenWithAuditKey(ctx, "token-4487", "operator", key); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("stale token receipt: %v", err)
	}
}
