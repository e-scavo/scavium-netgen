package sqlite

import (
	"context"
	"testing"
)

func TestClaim4600DirectWriterRejectsNoncanonicalIdempotencyKeys(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	for i, key := range []string{" key", "key ", "\tkey"} {
		c := testClaim("iter4600-bad-" + string(rune('a'+i)))
		if _, err := s.CreateClaimWithIdempotency(ctx, c, key); err == nil {
			t.Fatalf("accepted %q", key)
		}
		if _, err := s.GetClaim(ctx, c.ID); err == nil {
			t.Fatalf("persisted invalid key %q", key)
		}
	}
	c := testClaim("iter4600-valid")
	if _, err := s.CreateClaimWithIdempotency(ctx, c, "iter4600-key"); err != nil {
		t.Fatal(err)
	}
	got, err := s.CreateClaimWithIdempotency(ctx, c, "iter4600-key")
	if err != nil || got.ID != c.ID {
		t.Fatalf("valid replay: %+v %v", got, err)
	}
}
