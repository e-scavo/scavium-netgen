package admin

import (
	"context"
	"errors"
	"testing"
)

func TestAdmin4035DurableModeRequiresAuditAndRecovery(t *testing.T) {
	ctx := context.Background()
	// A read-only adapter must not silently publish an unaudited runtime mode.
	noAudit := NewSQLiteReadAdminService(&struct{ ReadStore }{})
	ctl := &modeController4029{mode: "active"}
	noAudit.SetModeController(ctl)
	if err := noAudit.SetMode(ctx, "paused", "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("missing audit: %v", err)
	}
	if noAudit.fallback.mode != "active" || ctl.mode != "active" || len(noAudit.fallback.auditLog.Recent(10)) != 0 {
		t.Fatal("unaudited mode published")
	}
	// An adapter that persists audits but cannot recover the latest mode must
	// reject startup instead of silently booting with the default mode.
	durable := NewSQLiteReadAdminService(&modeAuditStore4029{})
	ctl2 := &modeController4029{mode: "active"}
	durable.SetModeController(ctl2)
	if err := durable.RestoreAuditedMode(ctx); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("missing recovery: %v", err)
	}
	if durable.fallback.mode != "active" || ctl2.mode != "active" {
		t.Fatal("mode changed on rejected recovery")
	}
}
