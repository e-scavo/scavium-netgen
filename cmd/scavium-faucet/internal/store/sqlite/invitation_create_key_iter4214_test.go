package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestInvitation4214DurableCreateReplayConflictRollback(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	if _, err := s.CreateCampaignWithAudit(ctx, domain.Campaign{ID: "campaign4214", Name: "Invitation test", Scope: domain.CampaignScopePublic, Enabled: true}, "operator"); err != nil {
		t.Fatal(err)
	}
	invitation := domain.InvitationCode{Code: "invite4214", CampaignID: "campaign4214", MaxUses: 2, Enabled: true}
	first, err := s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "key4214")
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "key4214")
	if err != nil || !first.CreatedAt.Equal(again.CreatedAt) {
		t.Fatalf("replay %v %v %v", err, first, again)
	}
	changed := invitation
	changed.MaxUses = 3
	if _, err = s.CreateInvitationCodeWithAuditKey(ctx, changed, "operator", "key4214"); !errors.Is(err, ErrAdminInvitationRequestKeyConflict) {
		t.Fatalf("conflict %v", err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='invite4214' AND action='invitation_create'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("audit %d %v", n, err)
	}
	if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER fail_invitation4214 BEFORE INSERT ON admin_invitation_request_results BEGIN SELECT RAISE(ABORT,'ledger unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	invitation.Code = "invite4214rollback"
	if _, err = s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "rollback4214"); err == nil {
		t.Fatal("expected rollback")
	}
	for _, q := range []string{`SELECT COUNT(*) FROM invitation_codes WHERE code='invite4214rollback'`, `SELECT COUNT(*) FROM admin_audit_logs WHERE target='invite4214rollback'`} {
		if err = s.db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 0 {
			t.Fatalf("rollback %s: %d %v", q, n, err)
		}
	}
	if _, err = s.db.ExecContext(ctx, `DROP TRIGGER fail_invitation4214`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "rollback4214"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `UPDATE invitation_codes SET uses=1 WHERE code='invite4214'`); err != nil {
		t.Fatal(err)
	}
	invitation.Code = "invite4214"
	if _, err = s.CreateInvitationCodeWithAuditKey(ctx, invitation, "operator", "key4214"); !errors.Is(err, ErrAdminInvitationReplayStateConflict) {
		t.Fatalf("stale replay %v", err)
	}
}
