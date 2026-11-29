package admin

import (
	"context"
	"errors"
	"testing"
)

type modeRecoveryFault4036 struct {
	*modeAuditStore4029
	mode  string
	found bool
	err   error
}

func (s *modeRecoveryFault4036) LatestAuditedFaucetMode(context.Context) (string, bool, error) {
	return s.mode, s.found, s.err
}

func TestAdmin4036RecoveryFailsClosedOnInvalidHistory(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, mode string
		found      bool
		err        error
		wantErr    bool
	}{
		{name: "corrupt mode", mode: "invalid", found: true, wantErr: true},
		{name: "empty mode", mode: "", found: true, wantErr: true},
		{name: "read error", err: errors.New("sqlite read failed"), wantErr: true},
		{name: "no previous mode", found: false},
		{name: "valid mode", mode: "maintenance", found: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := &modeRecoveryFault4036{modeAuditStore4029: &modeAuditStore4029{}, mode: tc.mode, found: tc.found, err: tc.err}
			svc := NewSQLiteReadAdminService(store)
			ctl := &modeController4029{mode: "active"}
			svc.SetModeController(ctl)
			err := svc.RestoreAuditedMode(ctx)
			if (err != nil) != tc.wantErr {
				t.Fatalf("error=%v wantErr=%v", err, tc.wantErr)
			}
			expected := "active"
			if !tc.wantErr && tc.found {
				expected = tc.mode
			}
			if svc.fallback.mode != expected || ctl.mode != expected {
				t.Fatalf("runtime=%q controller=%q want=%q", svc.fallback.mode, ctl.mode, expected)
			}
			if len(svc.fallback.auditLog.Recent(10)) != 0 {
				t.Fatal("recovery must not append audit")
			}
		})
	}
}
