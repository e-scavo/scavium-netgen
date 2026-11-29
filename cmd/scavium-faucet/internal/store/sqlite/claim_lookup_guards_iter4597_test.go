package sqlite

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestClaim4597IdempotencyLookupRequiresCanonicalKey(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	for _, key := range []string{"", " key", "key ", "\tkey"} {
		if _, err := s.GetClaimByIdempotencyKey(ctx, key); err == nil {
			t.Fatalf("accepted invalid key %q", key)
		}
	}
	var missing *Store
	if _, err := missing.GetClaimByIdempotencyKey(ctx, "key"); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.GetClaimByIdempotencyKey(nil, "key"); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.GetClaimByIdempotencyKey(canceled, "key"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
}

func TestClaim4598AddressListingRequiresLiveContext(t *testing.T) {
	s := openTempStore(t)
	ctx := context.Background()
	var missing *Store
	if _, err := missing.ListClaimsByAddressPage(ctx, common.Address{}, 5, 0); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.ListClaimsByAddressPage(nil, common.Address{}, 5, 0); err == nil {
		t.Fatal("nil context accepted")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.ListClaimsByAddressPage(canceled, common.Address{}, 5, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: %v", err)
	}
	if _, err := s.ListClaimsByAddressPage(ctx, common.Address{}, 5, 0); err != nil {
		t.Fatalf("valid listing: %v", err)
	}
}
