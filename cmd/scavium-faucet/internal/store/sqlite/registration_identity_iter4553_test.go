package sqlite

import (
	"context"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestRegistration4553CanonicalIdentityAcrossWriters(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, reg := range []domain.FaucetTokenRegistration{
		{ID: " reg4553 ", TokenID: "token4553", Status: domain.TokenRegistrationPending},
		{ID: "reg4553", TokenID: " token4553 ", Status: domain.TokenRegistrationPending},
	} {
		if _, err := s.CreateTokenRegistration(ctx, reg); err == nil {
			t.Fatal("direct accepted alias")
		}
		if _, err := s.CreateTokenRegistrationWithAudit(ctx, reg, domain.AdminAuditEntry{}); err == nil {
			t.Fatal("audited accepted alias")
		}
		if _, err := s.CreateTokenRegistrationWithChallenge(ctx, reg, domain.AdminAuditEntry{}, time.Now()); err == nil {
			t.Fatal("challenge accepted alias")
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM token_registrations WHERE token_id LIKE '%4553%'").Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected registration %d %v", count, err)
	}
	if err := s.DeleteTokenRegistration(ctx, " reg4553 "); err == nil {
		t.Fatal("delete accepted alias")
	}
}

func TestRegistration4554AuditedCreationRequiresLiveStoreContextAndPending(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	reg := domain.FaucetTokenRegistration{ID: "reg4554", TokenID: "token4554", Status: domain.TokenRegistrationPending}
	var nilStore *Store
	if _, err := nilStore.CreateTokenRegistrationWithAudit(ctx, reg, domain.AdminAuditEntry{}); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.CreateTokenRegistrationWithAudit(nil, reg, domain.AdminAuditEntry{}); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.CreateTokenRegistrationWithAudit(canceled, reg, domain.AdminAuditEntry{}); err == nil {
		t.Fatal("cancelled context accepted")
	}
	reg.Status = domain.TokenRegistrationApproved
	if _, err := s.CreateTokenRegistrationWithAudit(ctx, reg, domain.AdminAuditEntry{}); err == nil {
		t.Fatal("approved bypass accepted")
	}
	reg.Status = domain.TokenRegistrationRejected
	if _, err := s.CreateTokenRegistrationWithChallenge(ctx, reg, domain.AdminAuditEntry{}, time.Now()); err == nil {
		t.Fatal("rejected bypass accepted")
	}
	var count int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM token_registrations WHERE id=?", reg.ID).Scan(&count); err != nil || count != 0 {
		t.Fatalf("unexpected registration %d %v", count, err)
	}
}
