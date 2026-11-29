package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestAuthority4332DurableKeyedTokenReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	run := func(actor, id, key string) error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, actor, rpc, 31337, 2, common.Hash{}, key)
	}
	if err := run("operator", id, "receipt-4332"); err != nil {
		t.Fatal(err)
	}
	if err := run("operator", id, "receipt-4332"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := run("other", id, "receipt-4332"); !errors.Is(err, ErrVerifiedActivationKeyConflict4330) {
		t.Fatalf("conflict: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='token' AND request_key='receipt-4332'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipt %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit %d %v", count, err)
	}
}

func TestAuthority4333DurableKeyedCampaignReplay(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := s.RevalidateAndEnableToken(ctx, id, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	c := domain.Campaign{ID: "activation-4333", Name: "Activation", TokenID: id, Scope: domain.CampaignScopePublic, CreatedAt: now, UpdatedAt: now}
	if _, err := s.CreateCampaign(ctx, c); err != nil {
		t.Fatal(err)
	}
	run := func(actor, key string) error {
		return s.RevalidateAndEnableCampaignKey4330(ctx, c.ID, actor, rpc, 31337, 2, common.Hash{}, key)
	}
	if err := run("operator", "receipt-4333"); err != nil {
		t.Fatal(err)
	}
	if err := run("operator", "receipt-4333"); err != nil {
		t.Fatalf("replay: %v", err)
	}
	if err := run("other", "receipt-4333"); !errors.Is(err, ErrVerifiedActivationKeyConflict4330) {
		t.Fatalf("conflict: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_verified_activation_results WHERE kind='campaign' AND request_key='receipt-4333'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipt %d %v", count, err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='campaign_enable_authority_revalidated' AND target=?`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit %d %v", count, err)
	}
}

func TestAuthority4334ReceiptFailureRollsBackGrant(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER reject_receipt_4334 BEFORE INSERT ON admin_verified_activation_results BEGIN SELECT RAISE(ABORT,'receipt unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	activate := func() error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "receipt-4334")
	}
	if err := activate(); err == nil {
		t.Fatal("activation without receipt")
	}
	tok, err := s.GetFaucetToken(ctx, id)
	if err != nil || tok.Enabled {
		t.Fatalf("rollback: %+v %v", tok, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE action='token_enable_authority_revalidated' AND target=?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("audit rollback: %d %v", count, err)
	}
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER reject_receipt_4334`); err != nil {
		t.Fatal(err)
	}
	if err := activate(); err != nil {
		t.Fatal(err)
	}
	if err := activate(); err != nil {
		t.Fatal(err)
	}
}

func TestAuthority4335ReplayCannotResurrectDisabledToken(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	id, _, owner := setupActivationToken(t, s)
	rpc := activationRPC{owner: owner, chainID: 31337}
	run := func() error {
		return s.RevalidateAndEnableTokenKey4330(ctx, id, "operator", rpc, 31337, 2, common.Hash{}, "receipt-4335")
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE faucet_tokens SET enabled=0 WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	if err := run(); err == nil {
		t.Fatal("replay reported enabled despite later disable")
	}
	token, err := s.GetFaucetToken(ctx, id)
	if err != nil || token.Enabled {
		t.Fatalf("disabled state: %+v %v", token, err)
	}
}
