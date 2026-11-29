package admin

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type cancellingAudit4074 struct {
	ReadStore
	AuditStore
	cancel context.CancelFunc
}

func (s *cancellingAudit4074) ListAdminAudit(ctx context.Context, limit int) ([]domain.AdminAuditEntry, error) {
	s.cancel()
	return []domain.AdminAuditEntry{{Action: "set_mode", Detail: "paused"}}, nil
}

func TestAdmin4074AuditReadCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := NewSQLiteReadAdminService(&cancellingAudit4074{cancel: cancel})
	entries, err := svc.RecentAuditLog(ctx, 10)
	if !errors.Is(err, context.Canceled) || entries != nil {
		t.Fatalf("late cancellation: entries=%v err=%v", entries, err)
	}
	if _, err := svc.RecentAuditLog(nil, 10); err == nil {
		t.Fatal("nil context accepted")
	}
}

type auditReadFailure4075 struct {
	ReadStore
	AuditStore
	cancel context.CancelFunc
	called *int
}

func (s *auditReadFailure4075) ListAdminAudit(ctx context.Context, limit int) ([]domain.AdminAuditEntry, error) {
	*s.called++
	if s.cancel != nil {
		s.cancel()
	}
	return nil, errors.New("storage failure")
}

func TestAdmin4075AuditCancellationPrecedence(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	called := 0
	svc := NewSQLiteReadAdminService(&auditReadFailure4075{cancel: cancel, called: &called})
	if _, err := svc.RecentAuditLog(ctx, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("want cancellation over storage failure: %v", err)
	}
	if called != 1 {
		t.Fatalf("want one read, got %d", called)
	}
	if _, err := svc.RecentAuditLog(ctx, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("want pre-cancel: %v", err)
	}
	if called != 1 {
		t.Fatalf("pre-cancel invoked storage: %d", called)
	}
}
