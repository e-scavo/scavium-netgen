package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

func TestClaim4566LastClaimIdentityAndContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	addr := common.HexToAddress("0x0000000000000000000000000000000000004566")
	for _, id := range []string{"", " token4566", "token4566 ", " token4566 "} {
		if _, err := s.LastClaimByAddressAndToken(context.Background(), addr, id); err == nil {
			t.Fatalf("noncanonical token accepted: %q", id)
		}
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.LastClaimByAddressAndToken(canceled, addr, "token4566"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled token lookup: %v", err)
	}
	if _, err := s.LastClaimByAddress(canceled, addr); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled address lookup: %v", err)
	}
	if _, err := s.LastClaimByAddressAndToken(nil, addr, "token4566"); err == nil {
		t.Fatal("nil context accepted")
	}
	if _, err := s.LastClaimByAddress(nil, addr); err == nil {
		t.Fatal("nil context accepted")
	}
	var missing *Store
	if _, err := missing.LastClaimByAddressAndToken(context.Background(), addr, "token4566"); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := missing.LastClaimByAddress(context.Background(), addr); err == nil {
		t.Fatal("nil store accepted")
	}
	if _, err := s.LastClaimByAddressAndToken(context.Background(), addr, "token4566"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("valid lookup: %v", err)
	}
}
