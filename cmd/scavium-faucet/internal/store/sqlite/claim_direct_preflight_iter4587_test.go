package sqlite

import (
	"context"
	"errors"
	"testing"
)

func TestClaim4587DirectPreflightAndIdempotentIdentity(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("claim-4587")
	if _, err := s.CreateClaimWithIdempotency(ctx, c, "key-4587"); err != nil {
		t.Fatal(err)
	}
	bad := c
	bad.ID = " " + c.ID + " "
	if _, err := s.CreateClaimWithIdempotency(ctx, bad, "key-4587"); err == nil {
		t.Fatal("accepted alias on idempotent replay")
	}
	var nilStore *Store
	if _, err := nilStore.CreateClaim(ctx, c); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.CreateClaim(nil, c); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.CreateClaim(canceled, c); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
	got, err := s.GetClaim(ctx, c.ID)
	if err != nil || got.ID != c.ID {
		t.Fatalf("original claim changed: %+v %v", got, err)
	}
}
