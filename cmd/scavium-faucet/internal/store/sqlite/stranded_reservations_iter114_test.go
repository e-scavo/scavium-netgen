package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestSendingRecoveryEvidenceReadOnly114(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	ids := []string{"no-journal-114", "resolved-114", "unresolved-114"}
	for _, id := range ids {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for _, item := range []struct{ id, resolved string }{{"resolved-114", "2026-01-02T00:00:00Z"}, {"unresolved-114", ""}} {
		var resolved interface{}
		if item.resolved != "" {
			resolved = item.resolved
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x1234',1,'2026-01-01T00:00:00Z',?)`, item.id, item.id, resolved); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d", len(got))
	}
	byID := map[string]SendingRecoveryEvidence{}
	for _, item := range got {
		byID[item.ClaimID] = item
	}
	if byID[ids[0]].Classification != SendingNoJournal || byID[ids[1]].Classification != SendingResolvedJournal || byID[ids[2]].Classification != SendingUnresolvedJournal {
		t.Fatalf("wrong classification: %+v", byID)
	}
	for _, id := range ids {
		claim, err := s.GetClaim(ctx, id)
		if err != nil || claim.Status != domain.ClaimStatusSending {
			t.Fatalf("inspection mutated %s: %+v %v", id, claim, err)
		}
	}
}

func TestSendingRecoveryEvidenceMissingJournalFailsClosed114(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if _, err := s.db.Exec(`DROP TABLE signed_transaction_attempts`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.InspectSendingRecoveryEvidence(context.Background()); err == nil {
		t.Fatal("missing journal was accepted")
	}
}

// A clean sending list must not hide an unresolved transaction journal
// belonging to a claim that is queued, sent, or missing entirely.
func TestSendingRecoveryEvidenceDetachedJournalFailsClosed115(t *testing.T) {
	for _, tc := range []struct {
		name      string
		makeClaim bool
		status    domain.ClaimStatus
	}{
		{name: "queued", makeClaim: true, status: domain.ClaimStatusQueued},
		{name: "sent", makeClaim: true, status: domain.ClaimStatusSent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			if tc.makeClaim {
				c := testClaim("detached-115")
				c.Status = tc.status
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('detached-115','0x1234',x'01',1,'0x1234',1,'2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			evidence, err := s.InspectSendingRecoveryEvidence(ctx)
			if err == nil || evidence != nil {
				t.Fatalf("detached journal accepted: evidence=%+v err=%v", evidence, err)
			}
		})
	}
}

func TestSendingRecoveryEvidenceResolvedNonSendingHistoryAllowed115(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("resolved-elsewhere-115")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('resolved-elsewhere-115','0x1234',x'01',1,'0x1234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(evidence) != 0 {
		t.Fatalf("resolved journal incorrectly blocked inspection: %+v %v", evidence, err)
	}
}
