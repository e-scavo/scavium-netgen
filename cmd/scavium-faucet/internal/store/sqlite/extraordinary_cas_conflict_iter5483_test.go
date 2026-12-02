package sqlite

import (
	"context"
	"errors"
	"testing"
)

// A lost CAS is a durable business-state conflict, not a storage outage.
// A BEFORE trigger simulates a concurrent actor making the guarded UPDATE
// affect zero rows after the verified token snapshot was read.
func TestExtraordinary5483LostCASIsConflictWithoutMutation(t *testing.T) {
	s, pub, _, approval, signature, at := setupExtraordinary5344(t)
	defer s.Close()
	if _, err := s.db.Exec(`CREATE TRIGGER avoid_extraordinary_cas_5483 BEFORE UPDATE OF enabled ON faucet_tokens WHEN NEW.enabled=0 BEGIN SELECT RAISE(IGNORE); END`); err != nil {
		t.Fatal(err)
	}
	err := s.RevokeVerifiedTokenWithApproval5343(context.Background(), 31337, pub, approval, signature, at)
	if !errors.Is(err, ErrExtraordinaryRevocationConflict) {
		t.Fatalf("lost CAS should return conflict, got %v", err)
	}
	assertNoExtraordinaryWrites5345(t, s)
}
