package sqlite

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A forged response JSON plus forged token row must not rewrite creation
// chronology while the original audit and receipt retain their old date.
func TestToken5983CreateReplayRejectsForgedChronology(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "replay.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{
		ID: "token5983", Name: "Chronology", Symbol: "CHR", Type: domain.TokenTypeNative,
		Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0),
	}
	saved, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5983")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5983"); err != nil {
		t.Fatalf("untampered replay: %v", err)
	}
	fake := saved.CreatedAt.Add(time.Minute)
	saved.CreatedAt, saved.UpdatedAt = fake, fake
	encoded, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET created_at=?,updated_at=? WHERE id=?`, formatTime(fake), formatTime(fake), token.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET result_json=? WHERE request_key=?`, string(encoded), "key5983"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5983"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("forged chronology passed token create replay: %v", err)
	}
}

// Even with unchanged timestamps and an intact audit, a modified token row
// and matching forged result JSON must not redefine the original request.
func TestToken5987CreateReplayRejectsForgedPolicyResult(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "policy5987.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	token := domain.FaucetTokenCatalogEntry{
		ID: "token5987", Name: "Original", Symbol: "ORG", Type: domain.TokenTypeNative,
		Enabled: true, Source: "admin", AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(0),
	}
	saved, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5987")
	if err != nil {
		t.Fatal(err)
	}
	saved.Name = "Forged"
	encoded, err := json.Marshal(saved)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET name=? WHERE id=?`, saved.Name, token.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE admin_token_request_results SET result_json=? WHERE request_key=?`, string(encoded), "key5987"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateFaucetTokenWithAuditKey(ctx, token, "operator", "key5987"); !errors.Is(err, ErrAdminTokenReplayStateConflict) {
		t.Fatalf("forged token policy passed replay: %v", err)
	}
}
