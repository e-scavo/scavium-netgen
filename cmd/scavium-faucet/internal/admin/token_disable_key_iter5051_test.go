package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDisableTokenKey5051CanonicalBoundary(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	for _, tc := range []struct{ id, key string }{
		{" token", "valid"}, {"token ", "valid"},
		{"token", " key"}, {"token", "key "},
		{"token", "key\tother"}, {"token", "key,other"},
		{"token", "key\nother"}, {"token", strings.Repeat("x", 129)},
		{"token", ""},
	} {
		if err := s.DisableTokenKey(context.Background(), tc.id, "actor", tc.key); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("id=%q key=%q: expected invalid input, got %v", tc.id, tc.key, err)
		}
	}
	for _, key := range []string{"valid-key", "key:2", strings.Repeat("x", 128)} {
		if err := s.DisableTokenKey(context.Background(), "token", "actor", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("valid key=%q: expected missing persistent capability, got %v", key, err)
		}
	}
}
