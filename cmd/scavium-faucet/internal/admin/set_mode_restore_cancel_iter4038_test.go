package admin

import (
	"context"
	"errors"
	"testing"
)

type modeRecoveryCancel4038 struct {
	*modeAuditStore4029
	cancel context.CancelFunc
	found  bool
}

func (s *modeRecoveryCancel4038) LatestAuditedFaucetMode(context.Context) (string, bool, error) {
	s.cancel()
	return "paused", s.found, nil
}
func TestAdmin4038RestoreCancelledAfterRead(t *testing.T) {
	for _, found := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		store := &modeRecoveryCancel4038{modeAuditStore4029: &modeAuditStore4029{}, cancel: cancel, found: found}
		svc := NewSQLiteReadAdminService(store)
		ctl := &modeController4029{mode: "active"}
		svc.SetModeController(ctl)
		err := svc.RestoreAuditedMode(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("found=%v: err=%v", found, err)
		}
		if svc.fallback.mode != "active" || ctl.mode != "active" {
			t.Fatalf("found=%v: changed mode after cancellation", found)
		}
		if len(svc.fallback.auditLog.Recent(10)) != 0 {
			t.Fatal("recovery appended audit")
		}
	}
}
