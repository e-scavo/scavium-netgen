package admin

import (
	"context"
	"errors"
	"testing"
)

func TestTokenDisable5084AmbiguousIDAcrossAdminPaths(t *testing.T) {
	ctx := context.Background()
	fallback := NewInMemoryAdminService()
	hybrid := NewSQLiteReadAdminService(nil)
	for _, id := range []string{"a\nb", "a\u200bb", "a\u2028b", "a\x00b"} {
		for _, tc := range []struct {
			name string
			call func() error
		}{
			{"fallback", func() error { return fallback.DisableToken(ctx, id, "operator") }},
			{"hybrid", func() error { return hybrid.DisableToken(ctx, id, "operator") }},
			{"keyed", func() error { return hybrid.DisableTokenKey(ctx, id, "operator", "key-5084") }},
		} {
			if err := tc.call(); !errors.Is(err, ErrInvalidTokenDisableInput) {
				t.Errorf("%s id=%q err=%v", tc.name, id, err)
			}
		}
	}
}
