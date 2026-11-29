package admin

import (
	"context"
	"errors"
	"sync"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

type modeAuditStore4029 struct {
	ReadStore
	mu      sync.Mutex
	fail    bool
	entries []domain.AdminAuditEntry
}

func (s *modeAuditStore4029) AppendAdminAudit(_ context.Context, e domain.AdminAuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail {
		return errors.New("injected audit failure")
	}
	s.entries = append(s.entries, e)
	return nil
}
func (s *modeAuditStore4029) ListAdminAudit(_ context.Context, _ int) ([]domain.AdminAuditEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]domain.AdminAuditEntry(nil), s.entries...), nil
}

type modeController4029 struct{ mode string }

func (c *modeController4029) SetFaucetMode(mode string) { c.mode = mode }
func TestAdmin4029ModeAuditFailureDoesNotPublish(t *testing.T) {
	store := &modeAuditStore4029{fail: true}
	svc := NewSQLiteReadAdminService(store)
	controller := &modeController4029{mode: "active"}
	svc.SetModeController(controller)
	if err := svc.SetMode(context.Background(), "paused", "operator"); err == nil {
		t.Fatal("expected injected failure")
	}
	if svc.fallback.mode != "active" || controller.mode != "active" {
		t.Fatalf("mode changed without audit: %q %q", svc.fallback.mode, controller.mode)
	}
	if got := svc.fallback.auditLog.Recent(100); len(got) != 0 {
		t.Fatalf("unexpected memory audit: %d", len(got))
	}
	store.fail = false
	if err := svc.SetMode(context.Background(), "paused", "operator"); !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("legacy audit-only adapter must fail closed: %v", err)
	}
	if svc.fallback.mode != "active" || controller.mode != "active" || len(store.entries) != 0 {
		t.Fatal("legacy adapter mutated mode or audit")
	}
}
