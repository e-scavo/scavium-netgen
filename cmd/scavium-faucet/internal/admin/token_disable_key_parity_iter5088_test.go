package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTokenDisable5088ReplayKeyBoundaryAdapter(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	for _, key := range []string{"", " leading", "trailing ", "a,b", "a\x00b", "a\nb", "a\u200bb", strings.Repeat("x", 129)} {
		if err := s.DisableTokenKey(context.Background(), "token5088", "operator", key); !errors.Is(err, ErrInvalidTokenDisableInput) {
			t.Fatalf("key=%q err=%v", key, err)
		}
	}
	for _, key := range []string{"key", "k:./_-", strings.Repeat("x", 128)} {
		if err := s.DisableTokenKey(context.Background(), "token5088", "operator", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("valid key=%q err=%v", key, err)
		}
	}
}
