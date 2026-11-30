package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestClaim4603KeyValidationConsistentAcrossReadAndWrite(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	bad := []string{"a b", "a,b", "a\x00b", "a\nb", "a\x7fb", "caf\xc3\xa9", strings.Repeat("a", 129), " key", "key "}
	for i, key := range bad {
		c := testClaim("iter4603-" + string(rune('a'+i)))
		if _, err := s.CreateClaimWithIdempotency(ctx, c, key); err == nil {
			t.Fatalf("writer accepted %q", key)
		}
		if _, err := s.GetClaimByIdempotencyKey(ctx, key); err == nil {
			t.Fatalf("reader accepted %q", key)
		}
		if _, err := s.GetClaim(ctx, c.ID); err == nil {
			t.Fatalf("invalid write persisted %q", key)
		}
	}
	c := testClaim("iter4603-valid")
	if _, err := s.CreateClaimWithIdempotency(ctx, c, "iter4603-valid-key"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetClaimByIdempotencyKey(ctx, "iter4603-valid-key"); err != nil || got.ID != c.ID {
		t.Fatalf("valid lookup: %+v %v", got, err)
	}
}
