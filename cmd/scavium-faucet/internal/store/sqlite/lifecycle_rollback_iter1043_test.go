package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestLifecycleRollback1043CampaignAuditBoundary(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := time.Now().UTC()
	c := domain.Campaign{ID: "campaign-1043-audited", Name: "Audited", Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaignWithAudit(ctx, c, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audited campaign deletion: %v", err)
	}
	if _, err := s.GetCampaign(ctx, c.ID); err != nil {
		t.Fatalf("audited campaign removed: %v", err)
	}
	c.ID = "campaign-1043-rollback"
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCampaign(ctx, c.ID); err != nil {
		t.Fatalf("rollback deletion: %v", err)
	}
	if _, err := s.GetCampaign(ctx, c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("rollback retained row: %v", err)
	}
}

func TestLifecycleRollback1043TokenAuditAndReferences(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	now := formatTime(time.Now().UTC())
	insert := func(id string) {
		t.Helper()
		_, err := s.db.ExecContext(ctx, `INSERT INTO faucet_tokens (id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,enabled,source,metadata,owner_address,created_at,updated_at) VALUES (?,'T','Token','native','',18,'1','1',0,'','','',?,?)`, id, now, now)
		if err != nil {
			t.Fatal(err)
		}
	}
	insert("token-1043-audited")
	if _, err := s.db.ExecContext(ctx, `INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES ('token_create','admin','token-1043-audited','',?)`, now); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFaucetToken(ctx, "token-1043-audited"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("audited token deletion: %v", err)
	}
	insert("token-1043-referenced")
	if _, err := s.CreateCampaign(ctx, domain.Campaign{ID: "campaign-1043-reference", Name: "Reference", TokenID: "token-1043-referenced", Scope: domain.CampaignScopePublic}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteFaucetToken(ctx, "token-1043-referenced"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("referenced token deletion: %v", err)
	}
	insert("token-1043-rollback")
	if err := s.DeleteFaucetToken(ctx, "token-1043-rollback"); err != nil {
		t.Fatalf("rollback deletion: %v", err)
	}
	if err := s.DeleteFaucetToken(ctx, "token-1043-rollback"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing token deletion: %v", err)
	}
}

func TestLifecycleRollback1043InvalidContext(t *testing.T) {
	var nilStore *Store
	for _, fn := range []func(context.Context, string) error{nilStore.DisableCampaign, nilStore.DeleteCampaign, nilStore.DeleteFaucetToken} {
		if err := fn(context.Background(), "x"); err == nil {
			t.Fatal("nil store accepted")
		}
	}
	s := openTempStore(t)
	defer s.Close()
	for _, fn := range []func(context.Context, string) error{s.DisableCampaign, s.DeleteCampaign, s.DeleteFaucetToken} {
		if err := fn(nil, "x"); err == nil {
			t.Fatal("nil context accepted")
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := fn(ctx, "x"); !errors.Is(err, context.Canceled) {
			t.Fatalf("cancellation: %v", err)
		}
	}
}
