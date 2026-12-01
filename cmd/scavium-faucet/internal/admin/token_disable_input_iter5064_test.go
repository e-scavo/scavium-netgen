package admin

import (
	"context"
	"errors"
	"testing"
)

// Iter5064: distinguish malformed requests from authority conflicts without
// breaking existing callers that still inspect ErrInvalidCampaign.
func TestTokenDisable5064InputClassification(t *testing.T) {
	ctx := context.Background()
	fallback := NewInMemoryAdminService()
	persistent := NewSQLiteReadAdminService(nil)
	cases := []struct {
		name string
		call func() error
	}{
		{"fallback-id", func() error { return fallback.DisableToken(ctx, " bad ", "operator") }},
		{"fallback-actor", func() error { return fallback.DisableToken(ctx, "valid", " ") }},
		{"adapter-id", func() error { return persistent.DisableToken(ctx, " bad ", "operator") }},
		{"adapter-actor", func() error { return persistent.DisableToken(ctx, "valid", " ") }},
		{"keyed-id", func() error { return persistent.DisableTokenKey(ctx, " bad ", "operator", "valid-key") }},
		{"keyed-key", func() error { return persistent.DisableTokenKey(ctx, "valid", "operator", "invalid key") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !errors.Is(err, ErrInvalidTokenDisableInput) || !errors.Is(err, ErrInvalidCampaign) {
				t.Fatalf("error=%v missing input/legacy identity", err)
			}
		})
	}
	if errors.Is(ErrInvalidCampaign, ErrInvalidTokenDisableInput) {
		t.Fatal("authority conflict must not classify as malformed input")
	}
}
