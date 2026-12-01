package admin

import (
	"context"
	"errors"
	"testing"
)

func TestTokenDisable5071AuditActorBoundary(t *testing.T) {
	for _, actor := range []string{"operator\nadmin", "operator\radmin", "operator\x00admin", "operator\x7fadmin", "\t"} {
		t.Run("actor", func(t *testing.T) {
			fallback := NewInMemoryAdminService()
			adapter := NewSQLiteReadAdminService(nil)
			for name, run := range map[string]func() error{
				"fallback": func() error { return fallback.DisableToken(context.Background(), "token", actor) },
				"adapter":  func() error { return adapter.DisableToken(context.Background(), "token", actor) },
				"keyed":    func() error { return adapter.DisableTokenKey(context.Background(), "token", actor, "actor5071") },
			} {
				if err := run(); !errors.Is(err, ErrInvalidTokenDisableInput) {
					t.Errorf("%s actor %q: %v", name, actor, err)
				}
			}
		})
	}
}
