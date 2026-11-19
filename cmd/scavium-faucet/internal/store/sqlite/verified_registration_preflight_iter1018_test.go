package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestVerifiedRegistration1018RejectsUnavailableStoreAndContext(t *testing.T) {
	var nilStore *Store
	evidence := chain.AuthorityEvidence{}
	reg := domain.FaucetTokenRegistration{}
	cases := []struct {
		name  string
		store *Store
		ctx   context.Context
		want  error
	}{
		{"typed-nil-store", nilStore, context.Background(), nil},
		{"zero-store", &Store{}, context.Background(), nil},
		{"nil-context", &Store{}, nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.store.CreateVerifiedTokenRegistration(tc.ctx, reg, evidence)
			if err == nil {
				t.Fatal("expected fail-closed error")
			}
		})
	}
}

func TestVerifiedRegistration1018NilContextOnOpenStore(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	_, err := s.CreateVerifiedTokenRegistration(nil, domain.FaucetTokenRegistration{}, chain.AuthorityEvidence{})
	if err == nil {
		t.Fatal("nil context must be rejected before validation or SQL")
	}
}

func TestVerifiedRegistration1018CanceledContextHasNoEffects(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.CreateVerifiedTokenRegistration(ctx, domain.FaucetTokenRegistration{}, chain.AuthorityEvidence{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
	for _, table := range []string{"token_registrations", "faucet_tokens", "admin_audit_logs"} {
		var count int
		if err := s.db.QueryRowContext(context.Background(), "SELECT count(*) FROM "+table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("cancelled registration modified %s: %d", table, count)
		}
	}
}
