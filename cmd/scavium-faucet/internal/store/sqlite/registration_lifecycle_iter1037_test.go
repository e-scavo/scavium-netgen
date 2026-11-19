package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRegistration1037RejectsDirectTerminalCreationAndInvalidInputs(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, status := range []domain.TokenRegistrationStatus{domain.TokenRegistrationApproved, domain.TokenRegistrationRejected, "unknown"} {
		_, err := s.CreateTokenRegistration(ctx, domain.FaucetTokenRegistration{ID: "bypass-1037", TokenID: "token-1037", Status: status})
		if err == nil {
			t.Fatalf("accepted direct status %s", status)
		}
	}
	for _, tc := range []domain.FaucetTokenRegistration{{ID: "", TokenID: "token-1037", Status: domain.TokenRegistrationPending}, {ID: "bypass-1037", TokenID: "", Status: domain.TokenRegistrationPending}} {
		if _, err := s.CreateTokenRegistration(ctx, tc); err == nil {
			t.Fatal("accepted empty identifier")
		}
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM token_registrations WHERE id = 'bypass-1037'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("direct creation wrote row: %d %v", n, err)
	}
	var nilStore *Store
	if _, err := nilStore.CreateTokenRegistration(ctx, domain.FaucetTokenRegistration{}); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.CreateTokenRegistration(nil, domain.FaucetTokenRegistration{}); err == nil {
		t.Fatal("nil context accepted")
	}
}

func TestRegistration1037ReviewedDecisionsCannotBeDeleted(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations (id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) VALUES ('reviewed-1037','token-reviewed-1037','TOK','Token','erc20','',18,'1','','','rejected','rejected','','','',?,?)`, formatTime(now), formatTime(now)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTokenRegistration(ctx, "reviewed-1037"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reviewed registration deleted: %v", err)
	}
	var n int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM token_registrations WHERE id = 'reviewed-1037'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("reviewed history lost: %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, "UPDATE token_registrations SET status = 'pending' WHERE id = 'reviewed-1037'"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTokenRegistration(ctx, "reviewed-1037"); err != nil {
		t.Fatalf("pending rollback failed: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM token_registrations WHERE id = 'reviewed-1037'").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pending rollback persisted: %d %v", n, err)
	}
}

func TestRegistration1037ReviewRejectsFutureTimestampAndNilInputs(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.ReviewTokenRegistrationAtomic(ctx, "x", domain.TokenRegistrationRejected, "", "operator", time.Now().Add(time.Hour)); err == nil {
		t.Fatal("future review accepted")
	}
	if _, err := s.ReviewTokenRegistrationAtomic(nil, "x", domain.TokenRegistrationRejected, "", "operator", time.Now()); err == nil {
		t.Fatal("nil context accepted")
	}
	var nilStore *Store
	if _, err := nilStore.ReviewTokenRegistrationAtomic(ctx, "x", domain.TokenRegistrationRejected, "", "operator", time.Now()); err == nil {
		t.Fatal("nil store accepted")
	}
}
