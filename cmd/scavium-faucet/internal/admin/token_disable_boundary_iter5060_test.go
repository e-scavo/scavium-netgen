package admin

import (
	"context"
	"errors"
	"testing"
)

// The non-keyed and keyed administrative boundaries must not silently alias
// token identifiers. In particular a whitespace-only ID is not a missing
// token and a padded ID cannot be normalized into a different token request.
func TestDisableToken5060CanonicalBoundary(t *testing.T) {
	persistent := NewSQLiteReadAdminService(nil)
	for _, id := range []string{"", " ", " token", "token ", "\ttoken"} {
		t.Run("fallback_"+id, func(t *testing.T) {
			s := NewInMemoryAdminService()
			if err := s.DisableToken(context.Background(), id, "operator"); !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("id %q: expected invalid campaign, got %v", id, err)
			}
		})
		t.Run("adapter_"+id, func(t *testing.T) {
			if err := persistent.DisableToken(context.Background(), id, "operator"); !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("id %q: expected invalid campaign, got %v", id, err)
			}
		})
	}
}
