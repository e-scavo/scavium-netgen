package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A malformed legacy record must only block accounting for a status and token
// actually selected by the budget policy, never unrelated ledger partitions.
func TestAccounting3731LegacyCorruptionStatusAndTokenScope(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	records := []struct{ id, token, status, at, amount string }{
		{"3731-good", "SCV", string(domain.ClaimStatusReceived), formatTime(start.Add(time.Hour)), "5"},
		{"3731-other-token", "OTHER", string(domain.ClaimStatusReceived), "bad-timestamp", "7"},
		{"3731-other-status", "SCV", string(domain.ClaimStatusQueued), "bad-timestamp", "11"},
	}
	for _, r := range records {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, r.id, "0x1111111111111111111111111111111111111111", r.token, r.token, r.amount, r.status, r.at, r.at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, start.Add(24*time.Hour), []domain.ClaimStatus{domain.ClaimStatusReceived})
	if err != nil {
		t.Fatalf("unrelated corrupt ledger partitions must not block accounting: %v", err)
	}
	if got.Cmp(big.NewInt(5)) != 0 {
		t.Fatalf("got %s, want 5", got)
	}
	for _, tc := range []struct {
		token    string
		statuses []domain.ClaimStatus
	}{
		{"SCV", []domain.ClaimStatus{domain.ClaimStatusReceived, domain.ClaimStatusQueued}},
		{"OTHER", []domain.ClaimStatus{domain.ClaimStatusReceived}},
	} {
		if _, err := s.DailyClaimAmountWeiForToken(ctx, tc.token, start, start.Add(24*time.Hour), tc.statuses); err == nil {
			t.Fatalf("corrupt selected partition %s must fail closed", tc.token)
		}
	}
}

// Invalid amounts are accounting evidence failures, not zero-consumption rows.
// A malformed amount in an unrelated token must not contaminate the scoped sum.
func TestAccounting3732LegacyAmountIntegrityScoped(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	start := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	for _, r := range []struct{ id, token, amount string }{
		{"3732-valid", "SCV", "9"},
		{"3732-invalid-other", "OTHER", "not-an-integer"},
	} {
		at := formatTime(start.Add(time.Hour))
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_symbol,amount_wei,status,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?)`, r.id, "0x1111111111111111111111111111111111111111", r.token, r.token, r.amount, string(domain.ClaimStatusReceived), at, at); err != nil {
			t.Fatal(err)
		}
	}
	statuses := []domain.ClaimStatus{domain.ClaimStatusReceived}
	got, err := s.DailyClaimAmountWeiForToken(ctx, "SCV", start, start.Add(24*time.Hour), statuses)
	if err != nil || got.Cmp(big.NewInt(9)) != 0 {
		t.Fatalf("valid token sum=%v err=%v", got, err)
	}
	if _, err := s.DailyClaimAmountWeiForToken(ctx, "OTHER", start, start.Add(24*time.Hour), statuses); err == nil {
		t.Fatal("malformed amount must fail closed")
	}
}
