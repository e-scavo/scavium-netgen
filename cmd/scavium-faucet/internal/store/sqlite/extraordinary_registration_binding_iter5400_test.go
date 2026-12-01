package sqlite

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

// 5400: a signed authority cannot promote an unverified asset identity by
// altering the token after the original on-chain verified registration.
func TestExtraordinary5400VerifiedAssetIdentityBinding(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"symbol", `UPDATE token_registrations SET symbol='OTHER' WHERE token_id='extra5344'`},
		{"type", `UPDATE token_registrations SET token_type='native' WHERE token_id='extra5344'`},
		{"decimals", `UPDATE token_registrations SET decimals=6 WHERE token_id='extra5344'`},
		{"contract", `UPDATE token_registrations SET token_address='0x3333333333333333333333333333333333333333' WHERE token_id='extra5344'`},
		{"owner", `UPDATE token_registrations SET owner_address='0x3333333333333333333333333333333333333333' WHERE token_id='extra5344'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, pub, _, approval, sig, now := setupExtraordinary5344(t)
			if _, err := s.db.Exec(tc.statement); err != nil {
				t.Fatal(err)
			}
			err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, sig, now)
			if !errors.Is(err, ErrExtraordinaryRevocationConflict) {
				t.Fatalf("stale verified asset accepted: %v", err)
			}
			assertNoExtraordinaryWrites5345(t, s)
		})
	}
	t.Run("matching-registration", func(t *testing.T) {
		s, pub, _, a, sig, now := setupExtraordinary5344(t)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, sig, now); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("signature-still-mandatory", func(t *testing.T) {
		s, pub, _, a, _, now := setupExtraordinary5344(t)
		if err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, a, nil, now); !errors.Is(err, revocationauthority.ErrInvalidAuthorization) {
			t.Fatalf("missing signature: %v", err)
		}
		assertNoExtraordinaryWrites5345(t, s)
	})
}

// 5401: an otherwise matching registration cannot conceal a second approved
// registration that asserts a different on-chain verified asset identity.
func TestExtraordinary5401ContradictoryApprovedEvidence(t *testing.T) {
	s, pub, _, a, sig, now := setupExtraordinary5344(t)
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO token_registrations(id,token_id,symbol,name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at) SELECT 'other5401',token_id,'CONFLICT',name,token_type,token_address,decimals,amount_wei,daily_budget_wei,owner_address,status,reason,wallet_challenge_id,remote_ip,fingerprint,created_at,updated_at FROM token_registrations WHERE id='reg5344'`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); !errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("contradictory approved evidence: %v", err)
	}
	assertNoExtraordinaryWrites5345(t, s)
	// Repair evidence and retry the exact approval: the rejected attempt must
	// not have consumed its nonce, created an audit or modified the token.
	if _, err := s.db.ExecContext(ctx, `UPDATE token_registrations SET symbol='EX' WHERE id='other5401'`); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeVerifiedTokenWithApproval5343(ctx, 31337, pub, a, sig, now); err != nil {
		t.Fatalf("repaired evidence rejected: %v", err)
	}
}
