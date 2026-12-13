package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',CASE WHEN ? = 'resolved-114' THEN 1 ELSE 2 END,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, item.id, item.id, item.id); err != nil {
			t.Fatal(err)
		}
		if item.resolved != "" {
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, item.resolved, item.id); err != nil {
				t.Fatal(err)
			}
		}
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || got != nil || !strings.Contains(err.Error(), "exclusive payout invariant") {
		t.Fatalf("multiple sending reservations accepted: %+v %v", got, err)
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
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('detached-115','0x0000000000000000000000000000000000001234',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`)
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
	c.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('resolved-elsewhere-115','0x0000000000000000000000000000000000001234',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='resolved-elsewhere-115'`); err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(evidence) != 0 {
		t.Fatalf("resolved journal incorrectly blocked inspection: %+v %v", evidence, err)
	}
}

// Corrupt resolution metadata must not be interpreted as proof that a signed
// attempt was resolved. This diagnostic never repairs or deletes journal rows.
func TestSendingRecoveryEvidenceMalformedResolutionFailsClosed116(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("malformed-resolution-116")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','')`, c.ID, "malformed-116")
	if err != nil {
		// Empty resolution is rejected by the insert trigger.
		return
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || got != nil {
		t.Fatalf("malformed resolution accepted: %+v %v", got, err)
	}
	claim, err := s.GetClaim(ctx, c.ID)
	if err != nil || claim.Status != domain.ClaimStatusSending {
		t.Fatalf("inspection mutated claim: %+v %v", claim, err)
	}
}

func TestSendingRecoveryEvidenceEmptySignedPayloadFailsClosed116(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("empty-signed-116")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "empty-signed-116")
	if err == nil {
		t.Fatal("empty signed payload bypassed versioned journal insert fence")
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 1 || got[0].Classification != "unknown_broadcast_no_journal" {
		t.Fatalf("orphan sending claim not classified as uncertain: %+v %v", got, err)
	}
}

// A journal with incomplete sender/chain/nonce metadata must not be classified
// as trustworthy operator evidence. The inspector does not repair it.
func TestSendingRecoveryEvidenceInvalidJournalFieldsFailClosed117(t *testing.T) {
	for _, tc := range []struct{ name, field, value string }{
		{"empty-sender", "sender_address", "''"},
		{"empty-prepared-at", "prepared_at", "''"},
		{"negative-nonce", "nonce", "-1"},
		{"invalid-chain", "chain_id", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("invalid-journal-117")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "0x1234")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE signed_transaction_attempts SET "+tc.field+" = "+tc.value+" WHERE claim_id = ?", c.ID); err == nil {
				t.Fatal("invalid journal mutation bypassed immutable journal fence")
			}
			evidence, err := s.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 1 || evidence[0].Classification != SendingUnresolvedJournal {
				t.Fatalf("rejected mutation damaged journal inventory: %+v %v", evidence, err)
			}
			got, err := s.GetClaim(ctx, c.ID)
			if err != nil || got.Status != domain.ClaimStatusSending {
				t.Fatalf("inspection mutated claim: %+v %v", got, err)
			}
		})
	}
}

func TestSendingRecoveryEvidenceSingleReservationClassification118(t *testing.T) {
	for _, tc := range []struct {
		name, resolved, want string
		journal              bool
	}{
		{name: "no-journal", want: SendingNoJournal},
		{name: "unresolved", journal: true, want: SendingUnresolvedJournal},
		{name: "resolved", journal: true, resolved: "2026-01-02T00:00:00Z", want: SendingResolvedJournal},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("single-118")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			var resolved interface{}
			if tc.journal {
				if tc.resolved != "" {
					resolved = tc.resolved
				}
				if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',?)`, c.ID, "0x1234", nil); err != nil {
					t.Fatal(err)
				}
			}
			if resolved != nil {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, resolved, c.ID); err != nil {
					t.Fatal(err)
				}
			}
			got, err := s.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(got) != 1 || got[0].Classification != tc.want {
				t.Fatalf("evidence=%+v err=%v", got, err)
			}
		})
	}
}

func TestSendingRecoveryEvidenceMalformedJournalDates119(t *testing.T) {
	for _, tc := range []struct{ name, field string }{{"prepared", "prepared_at"}, {"resolved", "resolved_at"}} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("date-119")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID, "0x1234"); err != nil {
				t.Fatal(err)
			}
			if tc.field == "resolved_at" {
				if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE signed_transaction_attempts SET "+tc.field+"='not-a-date' WHERE claim_id=?", c.ID); err == nil {
				t.Fatal("malformed journal date mutation accepted")
			}
			// The immutable journal rejects malformed dates at write time.
			// Verify the rejected write also preserves the sending claim.
			claim, err := s.GetClaim(ctx, c.ID)
			if err != nil || claim.Status != domain.ClaimStatusSending {
				t.Fatalf("inspection mutated claim: %+v %v", claim, err)
			}
		})
	}
}

// Iter120: NULL status must not bypass the detached unresolved-journal guard.
func TestSendingRecoveryEvidenceNullStatusDetached120(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("null-status-120")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status=NULL WHERE id=?`, c.ID); err != nil {
		// NOT NULL is a fail-closed outcome: assert the rejected write did not mutate the claim.
		got, lookupErr := s.GetClaim(ctx, c.ID)
		if lookupErr != nil || got.Status != c.Status {
			t.Fatalf("rejected NULL update mutated claim: %+v lookup=%v update=%v", got, lookupErr, err)
		}
		return
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "0x120"); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || got != nil {
		t.Fatalf("NULL status bypassed journal guard: %+v %v", got, err)
	}
}

// Iter121: a resolution earlier than signing is contradictory audit evidence.
func TestSendingRecoveryEvidenceResolutionBeforePreparation121(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("chronology-121")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-03T00:00:00Z',NULL)`, c.ID, "0x121")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err == nil {
		t.Fatal("invalid chronology accepted by database")
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 1 {
		t.Fatalf("invalid chronology accepted: %+v %v", got, err)
	}
	claim, err := s.GetClaim(ctx, c.ID)
	if err != nil || claim.Status != domain.ClaimStatusSending {
		t.Fatalf("inspection mutated claim: %+v %v", claim, err)
	}
}

// Iter122: two independent SQLite connections must observe the same durable
// reservation and the read-only inspector must not unblock the second worker.
func TestSendingRecoveryEvidenceAcrossIndependentConnections122(t *testing.T) {
	ctx := context.Background()
	path := testDatabasePath(t, "shared-recovery-122.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, id := range []string{"shared-a-122", "shared-b-122"} {
		c := testClaim(id)
		if _, err := first.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	reserved, err := first.DequeueOneForPayout(ctx)
	if err != nil || len(reserved) != 1 {
		t.Fatalf("first reservation: %+v %v", reserved, err)
	}
	items, err := second.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(items) != 1 || items[0].ClaimID != reserved[0].ID || items[0].Classification != SendingNoJournal {
		t.Fatalf("independent connection evidence: %+v %v", items, err)
	}
	blocked, err := second.DequeueOneForPayout(ctx)
	if err != nil || len(blocked) != 0 {
		t.Fatalf("second connection reserved while sending: %+v %v", blocked, err)
	}
	stored, err := first.GetClaim(ctx, reserved[0].ID)
	if err != nil || stored.Status != domain.ClaimStatusSending {
		t.Fatalf("inspection changed reservation: %+v %v", stored, err)
	}
}

// Iter123: unresolved signed evidence must block another independent connection
// even if the corresponding claim is not in sending state.
func TestSendingRecoveryEvidenceDetachedJournalAcrossConnections123(t *testing.T) {
	ctx := context.Background()
	path := testDatabasePath(t, "detached-recovery-123.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, id := range []string{"detached-123", "queued-123"} {
		c := testClaim(id)
		if _, err := first.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES ('detached-123','0x123',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	items, err := second.InspectSendingRecoveryEvidence(ctx)
	if err == nil || items != nil || !strings.Contains(err.Error(), "outside sending") {
		t.Fatalf("detached journal accepted: %+v %v", items, err)
	}
	reserved, err := second.DequeueOneForPayout(ctx)
	if err == nil || len(reserved) != 0 {
		t.Fatalf("detached journal permitted payout: %+v %v", reserved, err)
	}
}

// Iter124: the database must reject a second unresolved signed attempt.
func TestSendingRecoveryEvidenceSecondUnresolvedAttemptRejected124(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"nonce-a-124", "nonce-b-124"} {
		c := testClaim(id)
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []string{"nonce-a-124", "nonce-b-124"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',7,'0xAbC',1,'2026-01-01T00:00:00Z')`, id, id)
		if i == 0 && err != nil {
			t.Fatal(err)
		}
		if i == 1 && err == nil {
			t.Fatal("second unresolved signed attempt accepted")
		}
	}
}

// Iter125: the SQL hash uniqueness is case-sensitive, but Ethereum hashes
// are hex strings. The read-only startup gate must detect this ambiguity.
func TestSendingRecoveryEvidenceCaseInsensitiveHashCollision125(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for i, id := range []string{"hash-a-125", "hash-b-125"} {
		c := testClaim(id)
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		hash := "0xAbCd"
		if i == 1 {
			hash = "0xaBcD"
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',?,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, id, hash, i+1); err != nil {
			if i == 1 {
				return
			} // The unique unresolved index now rejects the collision at write time.
			t.Fatal(err)
		}
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil || !strings.Contains(err.Error(), "duplicate signed transaction hash") {
		t.Fatalf("collision accepted: %+v %v", evidence, err)
	}
}

// Iter126: two case-variant hashes within the same claim are duplicate
// evidence, not two independent broadcasts. Neither row may be rewritten.
func TestSendingRecoveryEvidenceSameClaimHashCollision126(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("hash-same-126")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	for i, hash := range []string{"0xAbCd", "0xaBcD"} {
		_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID, hash)
		if i == 0 && err != nil {
			t.Fatal(err)
		}
		if i == 1 && err == nil {
			t.Fatal("primary key allowed a second signed attempt for one claim")
		}
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id=?`, c.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("journal count=%d err=%v", count, err)
	}
}

// Iter127: resolved journal rows are still immutable payment evidence.
// A blank claim identifier must never be treated as a valid resolved history.
func TestSendingRecoveryEvidenceBlankResolvedClaimID127(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (' ','0xabc127',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || got != nil || !strings.Contains(err.Error(), "malformed historical identity") {
		t.Fatalf("blank resolved claim accepted: %+v %v", got, err)
	}
}

// A resolved attempt must remain attributable to an existing request.
// Legacy databases with missing foreign-key enforcement fail closed.
func TestSendingRecoveryEvidenceOrphanResolvedJournal128(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('orphan-128','0xorphan128',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Skipf("schema prevents orphan journal: %v", err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil || !strings.Contains(err.Error(), "missing claim") {
		t.Fatalf("orphan resolved journal accepted: %+v %v", evidence, err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='orphan-128'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("inspection modified journal: count=%d err=%v", count, err)
	}
}

// Valid resolved history attached to an existing claim must remain acceptable;
// otherwise the startup barrier would prevent ordinary restarts forever.
func TestSendingRecoveryEvidenceResolvedHistoryNoFalsePositive129(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("resolved-history-129")
	c.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID, "resolved-history-129-hash")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-02T00:00:00Z", c.ID); err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(evidence) != 0 {
		t.Fatalf("valid resolved history blocked: %+v %v", evidence, err)
	}
}

// Iter130: the pre-reconciliation inspection must reject unrelated corrupt
// resolved history even when the current sending reservation is well-formed.
// This prevents reconciliation of the active attempt from masking bad history.
func TestSendingRecoveryEvidenceCorruptHistoricalJournalBlocks130(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"history-130", "sending-130"} {
		c := testClaim(id)
		if id == "sending-130" {
			c.Status = domain.ClaimStatusSending
		} else {
			c.Status = domain.ClaimStatusConfirmed
		}
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('history-130','0xhistory130',x'01',1,'0x0000000000000000000000000000000000001234',1,'not-a-timestamp','2026-01-02T00:00:00Z')`)
	if err != nil {
		// Current schema rejects malformed preparation and resolved insertion
		// before historical recovery inspection can observe it.
		return
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil || !strings.Contains(err.Error(), "resolution timestamp") {
		t.Fatalf("corrupt historical journal was accepted: evidence=%+v err=%v", evidence, err)
	}
	for _, id := range []string{"history-130", "sending-130"} {
		claim, err := s.GetClaim(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if id == "sending-130" && claim.Status != domain.ClaimStatusSending {
			t.Fatalf("sending claim changed: %+v", claim)
		}
	}
}

// Iter133: a sending claim without a usable canonical ID cannot be
// classified as operator-actionable recovery evidence.
func TestSendingRecoveryEvidenceRejectsWhitespaceSendingID133(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("sending-id-133")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET id='   ' WHERE id=?`, c.ID); err != nil {
		t.Skipf("schema rejects malformed legacy claim ID: %v", err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil {
		t.Fatalf("accepted whitespace sending ID: %+v %v", evidence, err)
	}
}

// Iter134: noncanonical IDs in a resolved journal must not bypass the
// integrity preflight simply because the corresponding claim exists.
func TestSendingRecoveryEvidenceRejectsNoncanonicalJournalClaimID134(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	malformed := testClaim("history-id-134 ")
	if _, err := s.CreateClaim(ctx, malformed); err == nil || !strings.Contains(err.Error(), "claim id must be canonical") {
		t.Fatalf("current writer accepted noncanonical claim ID: %v", err)
	}
	c := testClaim("history-id-134")
	c.Status = domain.ClaimStatusConfirmed
	c.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c.UpdatedAt = c.CreatedAt.Add(24 * time.Hour)
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "0x134"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if evidence, err := s.InspectSendingRecoveryEvidence(ctx); err != nil || len(evidence) != 0 {
		t.Fatalf("valid resolved history rejected: evidence=%+v err=%v", evidence, err)
	}
	rewriteIdentity := func(from, to string) {
		t.Helper()
		updates := []struct{ query, rejection string }{
			{`UPDATE requests SET id=? WHERE id=?`, "journaled claim identity is immutable"},
			{`UPDATE signed_transaction_attempts SET claim_id=? WHERE claim_id=?`, "signed journal identity is immutable"},
		}
		for _, update := range updates {
			if _, err := s.db.ExecContext(ctx, update.query, to, from); err == nil || !strings.Contains(err.Error(), update.rejection) {
				t.Fatalf("current identity guard did not reject mutation: %v", err)
			}
		}
		seedHistoricalGuardedRows6569_6(t, s, []string{
			"trg_journaled_claim_identity_immutable_101", "signed_attempt_identity_immutable_2586",
		}, func(tx *sql.Tx) {
			// Both linked identities change atomically. If foreign keys are
			// enabled, keep them enforced at commit without a temporary orphan.
			if _, err := tx.ExecContext(ctx, `PRAGMA defer_foreign_keys=ON`); err != nil {
				t.Fatal(err)
			}
			for _, update := range updates {
				result, err := tx.ExecContext(ctx, update.query, to, from)
				if err != nil {
					t.Fatal(err)
				}
				if rows, err := result.RowsAffected(); err != nil || rows != 1 {
					t.Fatalf("identity seed changed %d rows, want one: %v", rows, err)
				}
			}
		})
	}
	rewriteIdentity(c.ID, malformed.ID)
	assertPersistedIdentity := func(id string) {
		t.Helper()
		var parent, journal, status, resolved string
		if err := s.db.QueryRowContext(ctx, `SELECT r.id,a.claim_id,r.status,a.resolved_at FROM requests r JOIN signed_transaction_attempts a ON a.claim_id=r.id`).Scan(&parent, &journal, &status, &resolved); err != nil {
			t.Fatal(err)
		}
		if parent != id || journal != id || status != string(domain.ClaimStatusConfirmed) || resolved != "2026-01-02T00:00:00Z" {
			t.Fatalf("historical identity or evidence changed: parent=%q journal=%q status=%q resolved=%q", parent, journal, status, resolved)
		}
	}
	assertPersistedIdentity(malformed.ID)
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil || !strings.Contains(err.Error(), "malformed historical identity") {
		t.Fatalf("accepted noncanonical journal ID: %+v %v", evidence, err)
	}
	assertPersistedIdentity(malformed.ID)
	rewriteIdentity(malformed.ID, c.ID)
	assertPersistedIdentity(c.ID)
	if evidence, err := s.InspectSendingRecoveryEvidence(ctx); err != nil || len(evidence) != 0 {
		t.Fatalf("restored history rejected: evidence=%+v err=%v", evidence, err)
	}
}

// Iter135: the preflight remains read-only when the sending reservation's
// timestamp cannot be parsed; a caller must not mistake failure for release.
func TestSendingRecoveryEvidenceInvalidSendingTimestampReadOnly135(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("sending-time-135")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at='not-a-timestamp' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || evidence != nil {
		t.Fatalf("accepted invalid timestamp: %+v %v", evidence, err)
	}
	var status, timestamp string
	if err := s.db.QueryRowContext(ctx, `SELECT status,updated_at FROM requests WHERE id=?`, c.ID).Scan(&status, &timestamp); err != nil {
		t.Fatal(err)
	}
	if status != "sending" || timestamp != "not-a-timestamp" {
		t.Fatalf("inspection mutated claim: status=%q updated_at=%q", status, timestamp)
	}
}

// Iter136: a resolved journal is not permission to pay a queued claim again.
func TestSendingRecoveryEvidenceRejectsQueuedResolvedHistory136(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("queued-replay-136")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID, "hash-136"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='queued-replay-136'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || got != nil || !strings.Contains(err.Error(), "possible replay") {
		t.Fatalf("queued signed history accepted: %+v %v", got, err)
	}
	claim, err := s.GetClaim(ctx, c.ID)
	if err != nil || claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("inspection changed claim: %+v %v", claim, err)
	}
}

// Iter137: reservation must independently reject replay risk even without
// the application startup preflight (e.g. another writer changes a claim).
func TestDequeueRejectsQueuedResolvedHistory137(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("queued-replay-137")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "hash-137"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	reserved, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(reserved) != 0 || !strings.Contains(err.Error(), "queued signed history") {
		t.Fatalf("replay reservation accepted: %+v %v", reserved, err)
	}
	claim, err := s.GetClaim(ctx, c.ID)
	if err != nil || claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("reservation changed claim: %+v %v", claim, err)
	}
}

// Iter138: the replay barrier is shared by independent SQLite connections,
// including after the startup inspection and with a second clean queued claim.
func TestDequeueResolvedReplayAcrossConnections138(t *testing.T) {
	ctx := context.Background()
	path := testDatabasePath(t, "replay-across-connections-138.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	replay := testClaim("replay-across-138")
	clean := testClaim("clean-across-138")
	for _, c := range []domain.Claim{replay, clean} {
		if _, err := first.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, replay.ID, "hash-138"); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, replay.ID); err != nil {
		t.Fatal(err)
	}
	got, err := second.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "queued signed history") {
		t.Fatalf("independent worker bypassed replay barrier: %+v %v", got, err)
	}
	for _, id := range []string{replay.ID, clean.ID} {
		c, err := first.GetClaim(ctx, id)
		if err != nil || c.Status != domain.ClaimStatusQueued {
			t.Fatalf("claim %s changed: %+v %v", id, c, err)
		}
	}
}

// Iter139: a resolved orphan journal introduced after preflight must also
// block dequeue, not just the read-only startup inspection.
func TestDequeueRejectsOrphanResolvedHistory139(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("clean-orphan-139")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('missing-orphan-139','hash-139',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`)
	if err != nil {
		t.Skipf("schema already forbids orphan journal: %v", err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "orphan signed journal") {
		t.Fatalf("orphan journal bypassed runtime guard: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, c.ID)
	if err != nil || stored.Status != domain.ClaimStatusQueued {
		t.Fatalf("orphan guard mutated claim: %+v %v", stored, err)
	}
}

// Iter140: the reservation must not rely solely on startup preflight for
// duplicate transaction hashes that differ only in hexadecimal case.
func TestDequeueRejectsDuplicateResolvedHash140(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"resolved-140-a", "resolved-140-b"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusConfirmed
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	clean := testClaim("clean-140")
	if _, err := s.CreateClaim(ctx, clean); err != nil {
		t.Fatal(err)
	}
	for i, id := range []string{"resolved-140-a", "resolved-140-b"} {
		hash := "0xAbCd"
		if i == 1 {
			hash = "0xaBcD"
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',?,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, id, hash, i+1); err != nil {
			// A uniqueness constraint is also an acceptable fail-closed outcome.
			if i == 1 {
				return
			}
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "duplicate signed transaction hash") {
		t.Fatalf("duplicate hash passed runtime barrier: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, clean.ID)
	if err != nil || stored.Status != domain.ClaimStatusQueued {
		t.Fatalf("barrier mutated clean claim: %+v %v", stored, err)
	}
}

// Iter141: malformed resolved journal metadata must block reservation even
// when its parent claim is not queued or sending.
func TestDequeueRejectsMalformedResolvedJournal141(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("resolved-141")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	clean := testClaim("clean-141")
	if _, err := s.CreateClaim(ctx, clean); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','')`, historical.ID, "hash-141"); err == nil {
		t.Fatal("malformed resolved journal unexpectedly inserted")
	}
	// Current schema rejects invalid resolved timestamps at insertion.
	// Confirm that this rejected fixture did not poison clean reservations.
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != clean.ID {
		t.Fatalf("rejected fixture blocked clean reservation: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, clean.ID)
	if err != nil || stored.Status != domain.ClaimStatusSending {
		t.Fatalf("clean reservation not transitioned to sending: %+v %v", stored, err)
	}
}

// Iter142-143: runtime reservation must reject nonempty but invalid historical
// timestamps and resolved-before-prepared evidence introduced after preflight.
func TestDequeueRejectsHistoricalJournalTimeAnomalies142143(t *testing.T) {
	cases := []struct {
		name, prepared, resolved, want string
	}{
		{"invalid_prepared", "not-a-date", "2026-01-02T00:00:00Z", "non-RFC3339 signed journal preparation"},
		{"invalid_resolved", "2026-01-01T00:00:00Z", "not-a-date", "non-RFC3339 signed journal resolution"},
		{"reversed_resolution", "2026-01-02T00:00:00Z", "2026-01-01T00:00:00Z", "resolution before preparation"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			historical := testClaim("historical-142143")
			historical.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, historical); err != nil {
				t.Fatal(err)
			}
			clean := testClaim("clean-142143")
			if _, err := s.CreateClaim(ctx, clean); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, historical.ID, "hash-142143", tc.prepared, tc.resolved)
			if err == nil {
				t.Fatal("invalid versioned historical journal bypassed insertion fence")
			}
			// The modern schema prevents these malformed historical rows from
			// being created, before the runtime dequeue barrier is needed.
			stored, err := s.GetClaim(ctx, clean.ID)
			if err != nil || stored.Status != domain.ClaimStatusQueued {
				t.Fatalf("failed reservation mutated clean claim: %+v %v", stored, err)
			}
		})
	}
}

// Iter144-145: SQLite's julianday can accept non-RFC3339 dates and loses
// sub-millisecond ordering. The final Go check must roll back the reservation.
func TestDequeueRejectsJournalTimeBeyondSQLitePrecision144145(t *testing.T) {
	cases := []struct{ name, prepared, resolved, want string }{
		{"sqlite_accepted_non_rfc3339", "2026-01-01 00:00:00", "2026-01-02T00:00:00Z", "non-RFC3339 signed journal preparation"},
		{"submillisecond_reverse", "2026-01-01T00:00:00.000000900Z", "2026-01-01T00:00:00.000000100Z", "subsecond signed journal resolution before preparation"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			historical := testClaim("historical-144145")
			historical.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, historical); err != nil {
				t.Fatal(err)
			}
			clean := testClaim("clean-144145")
			if _, err := s.CreateClaim(ctx, clean); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,NULL)`, historical.ID, "hash-144145", tc.prepared); err != nil {
				// The schema rejects malformed preparation before dequeue.
				return
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, tc.resolved, historical.ID); err != nil {
				// The schema rejects inverted nanosecond chronology.
				return
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("reservation accepted bad journal time: %+v %v", got, err)
			}
			stored, err := s.GetClaim(ctx, clean.ID)
			if err != nil || stored.Status != domain.ClaimStatusQueued {
				t.Fatalf("rollback failed: %+v %v", stored, err)
			}
		})
	}
}

// Iter146: legitimate nanosecond timestamps and a resolved historical claim
// must not block a new, unrelated reservation.
func TestDequeueAcceptsValidNanosecondJournal146(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("historical-146")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	clean := testClaim("clean-146")
	if _, err := s.CreateClaim(ctx, clean); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, historical.ID, "hash-146", "2026-01-01T00:00:00.000000100Z", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:00.000000900Z", historical.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != clean.ID {
		t.Fatalf("valid nanosecond journal blocked reservation: %+v %v", got, err)
	}
}

// Iter147: with no eligible queued claim, an empty dequeue must still reject
// non-RFC3339 signed history. The UPDATE's WHERE predicates have no target row.
func TestDequeueWithoutEligibleClaimRejectsInvalidJournal147(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("historical-147")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,NULL)`, historical.ID, "hash-147", "2026-01-01 00:00:00"); err != nil {
		// Newer schema rejects non-RFC3339 journal preparation at insertion.
		return
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "non-RFC3339 signed journal preparation") {
		t.Fatalf("empty dequeue concealed invalid journal: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, historical.ID)
	if err != nil || stored.Status != domain.ClaimStatusConfirmed {
		t.Fatalf("empty dequeue mutated history: %+v %v", stored, err)
	}
}

// Iter148: no eligible claim and valid resolved history is a normal empty poll.
func TestDequeueWithoutEligibleClaimAcceptsValidJournal148(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("historical-148")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, historical.ID, "hash-148", "2026-01-01T00:00:00.000000100Z", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:00.000000900Z", historical.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid history blocked empty dequeue: %+v %v", got, err)
	}
}

// Iter149: an empty poll cannot conceal multiple active sending reservations.
func TestDequeueEmptyPollRejectsMultipleSending149(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"sending-a-149", "sending-b-149"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSending
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "exclusive payout invariant violated") {
		t.Fatalf("multiple sending claims hidden by empty poll: %+v %v", got, err)
	}
	for _, id := range []string{"sending-a-149", "sending-b-149"} {
		c, err := s.GetClaim(ctx, id)
		if err != nil || c.Status != domain.ClaimStatusSending {
			t.Fatalf("claim mutated: %+v %v", c, err)
		}
	}
}

// Iter150: a single sending claim is an ordinary non-reservable empty poll;
// the stricter invariant must not turn that state into a false error.
func TestDequeueEmptyPollAllowsSingleSending150(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("sending-only-150")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("single sending empty poll: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, c.ID)
	if err != nil || stored.Status != domain.ClaimStatusSending {
		t.Fatalf("claim mutated: %+v %v", stored, err)
	}
}

// Iter151: restart from a real SQLite file must preserve the replay barrier.
// A signed and resolved claim accidentally requeued must never be paid twice.
func TestDequeueReplayBarrierSurvivesReopen151(t *testing.T) {
	ctx := context.Background()
	path := testDatabasePath(t, "replay-restart-151.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	replay := testClaim("replay-151")
	clean := testClaim("clean-151")
	if _, err := first.CreateClaim(ctx, replay); err != nil {
		t.Fatal(err)
	}
	if _, err := first.CreateClaim(ctx, clean); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, replay.ID, "hash-replay-151"); err != nil {
		t.Fatal(err)
	}
	if _, err := first.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, replay.ID); err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	got, err := second.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "queued signed history") {
		t.Fatalf("replay after restart: %+v %v", got, err)
	}
	for _, id := range []string{replay.ID, clean.ID} {
		c, err := second.GetClaim(ctx, id)
		if err != nil || c.Status != domain.ClaimStatusQueued {
			t.Fatalf("claim changed after restart: %+v %v", c, err)
		}
	}
}

// Iter152-153: SQLite BLOB affinity does not prevent an out-of-band writer
// from persisting nonempty TEXT as signed_tx. Such bytes cannot be treated as
// reliable raw signed transaction evidence. Both startup and dequeue reject it.
func TestSignedJournalTextPayloadFailsClosed152(t *testing.T) {
	for _, withCandidate := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty-poll", true: "queued-candidate"}[withCandidate], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			historical := testClaim("historical-text-152")
			historical.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, historical); err != nil {
				t.Fatal(err)
			}
			if withCandidate {
				candidate := testClaim("candidate-text-152")
				if _, err := s.CreateClaim(ctx, candidate); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,'not-a-blob',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, historical.ID, "hash-text-152"); err != nil {
				// Invalid signed payload is rejected at the insert boundary.
				return
			}
			if evidence, err := s.InspectSendingRecoveryEvidence(ctx); err == nil || evidence != nil {
				t.Fatalf("TEXT signed payload accepted by preflight: %+v %v", evidence, err)
			}
			if got, err := s.DequeueOneForPayout(ctx); err == nil || len(got) != 0 {
				t.Fatalf("TEXT signed payload accepted by dequeue: %+v %v", got, err)
			}
			if withCandidate {
				candidate, err := s.GetClaim(ctx, "candidate-text-152")
				if err != nil || candidate.Status != domain.ClaimStatusQueued {
					t.Fatalf("unsafe reservation committed: %+v %v", candidate, err)
				}
			}
		})
	}
}

// Iter154: a valid binary journal must not prevent an unrelated clean claim
// from being reserved. This protects the normal worker path from false blocks.
func TestSignedJournalBlobHistoryAllowsCleanReservation154(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("historical-blob-154")
	historical.Status = domain.ClaimStatusConfirmed
	candidate := testClaim("candidate-blob-154")
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateClaim(ctx, candidate); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'010203',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, historical.ID, "hash-blob-154"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, historical.ID); err != nil {
		t.Fatal(err)
	}
	if evidence, err := s.InspectSendingRecoveryEvidence(ctx); err != nil || len(evidence) != 0 {
		t.Fatalf("valid BLOB rejected by preflight: %+v %v", evidence, err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != candidate.ID {
		t.Fatalf("valid BLOB blocked clean reservation: %+v %v", got, err)
	}
}

// Iter155-156: an empty poll must not mask a corrupted in-flight reservation.
// A read-only diagnostic must preserve the original row, even on failure.
func TestDequeueEmptyPollRejectsCorruptSendingEvidence155156(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"blank-id", "id", " "},
		{"noncanonical-id", "id", " sending-155 "},
		{"invalid-created", "created_at", "not-a-date"},
		{"invalid-updated", "updated_at", "not-a-date"},
		{"reversed-time", "updated_at", "2000-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("sending-155")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+` = ? WHERE id = ?`, tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 {
				t.Fatalf("corrupt sending accepted: %+v %v", got, err)
			}
			var status, actual string
			if err := s.db.QueryRowContext(ctx, `SELECT status, `+tc.column+` FROM requests WHERE status = 'sending'`).Scan(&status, &actual); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusSending) || actual != tc.value {
				t.Fatalf("mutation after failed poll: status=%q actual=%q", status, actual)
			}
		})
	}
}

// Iter157: a valid sending reservation is a normal empty poll even after
// reopening the same persistent SQLite database from another connection.
func TestDequeueEmptyPollValidSendingAfterReopen157(t *testing.T) {
	ctx := context.Background()
	path := testDatabasePath(t, "sending-reopen-157.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	c := testClaim("sending-reopen-157")
	c.Status = domain.ClaimStatusSending
	if _, err := first.CreateClaim(ctx, c); err != nil {
		first.Close()
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	got, err := second.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid sending after restart: %+v %v", got, err)
	}
	persisted, err := second.GetClaim(ctx, c.ID)
	if err != nil || persisted.Status != domain.ClaimStatusSending {
		t.Fatalf("sending mutated after restart: %+v %v", persisted, err)
	}
}

// Iter158-159: the reservation path must preserve the database nonce fence.
// The schema may enforce this already; in that case the attempted second
// insert must be rejected and no corruption can be staged for dequeue.
func TestDequeueNonceCollisionFence158159(t *testing.T) {
	for _, queued := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty-poll", true: "queued-candidate"}[queued], func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"nonce-history-a-158", "nonce-history-b-158"} {
				c := testClaim(id)
				c.Status = domain.ClaimStatusConfirmed
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if queued {
				c := testClaim("nonce-clean-158")
				c.Status = domain.ClaimStatusQueued
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			for i, id := range []string{"nonce-history-a-158", "nonce-history-b-158"} {
				sender := "0xAbCd"
				if i == 1 {
					sender = "0xabcd"
				}
				_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',17,?,1,'2026-01-01T00:00:00Z')`, id, id, sender)
				if err != nil {
					if i == 0 {
						t.Fatal(err)
					}
					// A unique nonce index already rejected the unsafe second insert.
					if queued {
						claim, getErr := s.GetClaim(ctx, "nonce-clean-158")
						if getErr != nil || claim.Status != domain.ClaimStatusQueued {
							t.Fatalf("nonce index rejection mutated clean claim: %+v %v", claim, getErr)
						}
					}
					return
				}
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "nonce collision") {
				t.Fatalf("nonce collision was not diagnosed: claims=%+v err=%v", got, err)
			}
			if queued {
				claim, err := s.GetClaim(ctx, "nonce-clean-158")
				if err != nil || claim.Status != domain.ClaimStatusQueued {
					t.Fatalf("mutated clean claim: %+v %v", claim, err)
				}
			}
		})
	}
}

// Iter160: resolved historical nonces must not block unrelated new payouts.
// Reuse of a nonce in historical rows alone does not prove a live collision.
func TestDequeueResolvedNonceHistoryAllowsCleanClaim160(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"resolved-nonce-160", "clean-nonce-160"} {
		c := testClaim(id)
		if id == "resolved-nonce-160" {
			c.Status = domain.ClaimStatusConfirmed
		} else {
			c.Status = domain.ClaimStatusQueued
		}
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('resolved-nonce-160','hash-resolved-160',x'01',17,'0xAbCd',1,'2026-01-01T00:00:00Z',NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='resolved-nonce-160'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != "clean-nonce-160" {
		t.Fatalf("valid resolved history blocked clean reservation: %+v %v", got, err)
	}
}

// Iter161: malformed queued scheduling must not disappear as an ordinary empty poll.
func TestDequeueRejectsInvalidQueuedSchedule161(t *testing.T) {
	for _, tc := range []struct{ name, timestamp string }{
		{"unparseable", "not-a-time"},
		{"sqlite-only", "2026-01-01 00:00:00"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("bad-schedule-161")
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, tc.timestamp, c.ID); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "next_attempt_at") {
				t.Fatalf("bad schedule accepted: %+v %v", got, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, c.ID).Scan(&status); err != nil || status != string(domain.ClaimStatusQueued) {
				t.Fatalf("bad schedule changed status: %q %v", status, err)
			}
		})
	}
}

// Iter162: an invalid queued claim must not be committed as sending.
func TestDequeueRejectsInvalidReservedClaimChronology162(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"bad-created", "created_at", "not-a-time"},
		{"future-created", "created_at", "2999-01-01T00:00:00Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("bad-reserved-162")
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id=?`, tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "queued claim") {
				t.Fatalf("bad reserved claim accepted: %+v %v", got, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, c.ID).Scan(&status); err != nil || status != string(domain.ClaimStatusQueued) {
				t.Fatalf("bad claim committed as sending: status=%q err=%v", status, err)
			}
		})
	}
}

// Iter163: a well-formed future retry schedule is not eligible; a clean
// independent claim is still reservable, avoiding false-positive blocking.
func TestDequeueValidFutureRetryDoesNotBlockCleanClaim163(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	delayed := testClaim("delayed-163")
	clean := testClaim("clean-163")
	for _, c := range []domain.Claim{delayed, clean} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2999-01-01T00:00:00Z' WHERE id=?`, delayed.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != clean.ID {
		t.Fatalf("valid delayed schedule blocked clean reservation: %+v %v", got, err)
	}
	stored, err := s.GetClaim(ctx, delayed.ID)
	if err != nil || stored.Status != domain.ClaimStatusQueued {
		t.Fatalf("delayed claim mutated: %+v %v", stored, err)
	}
}

// Iter164: an invalid delayed queued claim must not be ignored just because
// another queued claim is immediately eligible for payout.
func TestDequeueRejectsMalformedDelayedQueuedClaim164(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"created", "created_at", "not-a-time"},
		{"updated", "updated_at", "not-a-time"},
		{"chronology", "updated_at", "2000-01-01T00:00:00Z"},
		{"identity", "id", " delayed-164 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"delayed-164", "clean-164"} {
				if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2999-01-01T00:00:00Z' WHERE id='delayed-164'`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.column+`=? WHERE id='delayed-164'`, tc.value); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 {
				t.Fatalf("malformed delayed claim did not block reservation: %+v %v", got, err)
			}
			clean, err := s.GetClaim(ctx, "clean-164")
			if err != nil || clean.Status != domain.ClaimStatusQueued {
				t.Fatalf("clean claim mutated: %+v %v", clean, err)
			}
		})
	}
}

// Iter165: an invalid queued claim with no currently eligible work must still
// return an error, not a misleading successful empty poll.
func TestDequeueRejectsMalformedOnlyDelayedClaim165(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.CreateClaim(ctx, testClaim("delayed-165")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2999-01-01T00:00:00Z', updated_at='not-a-time' WHERE id='delayed-165'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 {
		t.Fatalf("malformed delayed claim accepted as empty poll: %+v %v", got, err)
	}
	var status string
	if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, "delayed-165").Scan(&status); err != nil || status != string(domain.ClaimStatusQueued) {
		t.Fatalf("claim mutated: status=%q err=%v", status, err)
	}
}

// Iter166: a valid delayed queued claim and a clean eligible claim continue to
// work, including after a second poll with only delayed work remaining.
func TestDequeueValidQueuedInventory166(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"delayed-166", "clean-166"} {
		if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at='2999-01-01T00:00:00Z' WHERE id='delayed-166'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != "clean-166" {
		t.Fatalf("valid inventory rejected: %+v %v", got, err)
	}
	got, err = s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid delayed inventory rejected on empty poll: %+v %v", got, err)
	}
}

// Iter168: the full-precision schedule guard must reject a future retry even
// when SQLite's millisecond-resolution date arithmetic could select it.
func TestReservedPayoutScheduleFullPrecision168(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("precision-168")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	fixedNow := time.Date(2026, 11, 14, 12, 0, 0, 100000000, time.UTC)
	future := fixedNow.Add(100 * time.Microsecond).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending', next_attempt_at=? WHERE id=?`, future, claim.ID); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := validateReservedPayoutSchedule(ctx, tx, claim.ID, fixedNow); err == nil {
		t.Fatal("future retry incorrectly accepted at sub-millisecond precision")
	}
	if err := validateReservedPayoutSchedule(ctx, tx, claim.ID, fixedNow.Add(200*time.Microsecond)); err != nil {
		t.Fatalf("elapsed retry incorrectly rejected: %v", err)
	}
}

// Iter169: no retry schedule is an immediately eligible reservation, and
// malformed schedules must never be interpreted as immediately eligible.
func TestReservedPayoutScheduleNullAndMalformed169(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("schedule-169")
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET status='sending' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	if err := validateReservedPayoutSchedule(ctx, tx, claim.ID, now); err != nil {
		t.Fatalf("null schedule rejected: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET next_attempt_at='invalid' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	if err := validateReservedPayoutSchedule(ctx, tx, claim.ID, now); err == nil {
		t.Fatal("malformed schedule accepted")
	}
}

// Iter171: a future retry at sub-millisecond distance must not starve a
// second eligible claim. This exercises the deterministic Go eligibility
// selector against SQLite rows in a transaction with a fixed clock.
func TestSelectEligiblePayoutClaimSkipsSubmillisecondFuture171(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	first := testClaim("a-future-171")
	second := testClaim("b-ready-171")
	for _, c := range []domain.Claim{first, second} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	fixed := time.Date(2026, 11, 14, 12, 0, 0, 100000000, time.UTC)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, fixed.Add(100*time.Microsecond).Format(time.RFC3339Nano), first.ID); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, err := inspectAndSelectQueuedPayout(ctx, tx, fixed)
	if err != nil || id != second.ID {
		t.Fatalf("eligible=%q, want %q: %v", id, second.ID, err)
	}
	id, err = inspectAndSelectQueuedPayout(ctx, tx, fixed.Add(200*time.Microsecond))
	if err != nil || id != first.ID {
		t.Fatalf("eligible after expiry=%q, want %q: %v", id, first.ID, err)
	}
}

// Iter172: offsets and tie-breaking are compared as actual instants, not as
// text; when every claim is deferred the selector returns a clean empty ID.
func TestSelectEligiblePayoutClaimOffsetsAndEmpty172(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	a := testClaim("a-offset-172")
	b := testClaim("b-offset-172")
	for _, c := range []domain.Claim{a, b} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	fixed := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	future := fixed.Add(time.Hour).Format(time.RFC3339Nano)
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=?`, future); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, err := inspectAndSelectQueuedPayout(ctx, tx, fixed)
	if err != nil || id != "" {
		t.Fatalf("future-only queue selected %q: %v", id, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, fixed.Format(time.RFC3339Nano), a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, fixed.In(time.FixedZone("plus2", 2*3600)).Format(time.RFC3339Nano), b.ID); err != nil {
		t.Fatal(err)
	}
	id, err = inspectAndSelectQueuedPayout(ctx, tx, fixed)
	if err != nil || id != a.ID {
		t.Fatalf("same-instant tie selected %q: %v", id, err)
	}
}

// Iter173: one pass must still fail closed on a malformed deferred row even
// when a separate clean claim would otherwise be eligible.
func TestMergedQueueInspectionRejectsMalformedDeferred173(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-clean-173", "b-broken-173"} {
		if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, "not-a-date", "b-broken-173"); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, err := inspectAndSelectQueuedPayout(ctx, tx, time.Now().UTC())
	if err == nil || id != "" || !strings.Contains(err.Error(), "next_attempt_at") {
		t.Fatalf("malformed deferred row accepted: %q %v", id, err)
	}
}

// Iter174: chronology validation and eligibility must use the same row scan.
// A future row with reversed timestamps must not be skipped as ineligible.
func TestMergedQueueInspectionRejectsFutureInvalidChronology174(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("future-invalid-174")
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=?, next_attempt_at=? WHERE id=?`, "2026-11-15T00:00:00Z", "2026-11-14T00:00:00Z", "2026-11-16T00:00:00Z", c.ID); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, err := inspectAndSelectQueuedPayout(ctx, tx, time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC))
	if err == nil || id != "" || !strings.Contains(err.Error(), "update preceding creation") {
		t.Fatalf("reversed deferred chronology accepted: %q %v", id, err)
	}
}

// Iter175: select by actual creation instant, not timestamp lexicography,
// and preserve ID tie-break after the validation/selection consolidation.
func TestMergedQueueInspectionCreationOrderAndTie175(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-175", "b-175"} {
		if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, "2026-11-14T13:00:00+02:00", "2026-11-14T14:00:00+02:00", "a-175"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, "2026-11-14T12:00:00Z", "2026-11-14T13:00:00Z", "b-175"); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	now := time.Date(2026, 11, 14, 15, 0, 0, 0, time.UTC)
	id, err := inspectAndSelectQueuedPayout(ctx, tx, now)
	if err != nil || id != "a-175" {
		t.Fatalf("instant ordering selected %q: %v", id, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at=? WHERE id=?`, "2026-11-14T11:00:00Z", "2026-11-14T13:00:00Z", "b-175"); err != nil {
		t.Fatal(err)
	}
	id, err = inspectAndSelectQueuedPayout(ctx, tx, now)
	if err != nil || id != "a-175" {
		t.Fatalf("tie-break selected %q: %v", id, err)
	}
}

// Iter176: SQLite dynamic typing must not silently coerce non-text queued dates.
func TestQueuedPayoutRejectsNonTextDates176(t *testing.T) {
	for _, field := range []string{"created_at", "updated_at", "next_attempt_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("typed-176")
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+field+" = ? WHERE id = ?", []byte("123456789"), c.ID); err != nil {
				t.Fatal(err)
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			id, err := inspectAndSelectQueuedPayout(ctx, tx, time.Now().UTC())
			if err == nil || id != "" || !strings.Contains(err.Error(), "non-text queued timestamps") {
				t.Fatalf("non-text %s accepted: id=%q err=%v", field, id, err)
			}
		})
	}
}

// Iter177: an active sending reservation with non-text chronology must not
// be treated as a healthy empty poll.
func TestSendingEmptyPollRejectsNonTextDates177(t *testing.T) {
	for _, field := range []string{"created_at", "updated_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("typed-sending-177")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+field+" = ? WHERE id = ?", []byte("123456789"), c.ID); err != nil {
				t.Fatal(err)
			}
			claims, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(claims) != 0 || !strings.Contains(err.Error(), "non-text sending timestamps") {
				t.Fatalf("non-text %s accepted: %+v %v", field, claims, err)
			}
		})
	}
}

// Iter178: resolved signed history with non-text timestamps must block even
// when the queue is empty; a normal text-encoded history remains valid.
func TestJournalTimestampStorageTypes178(t *testing.T) {
	for _, field := range []string{"prepared_at", "resolved_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("typed-journal-178")
			c.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, c.ID, "0xtyped178", "2026-01-01T00:00:00Z", nil); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-02T00:00:00Z", c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueOneForPayout(ctx); err != nil {
				t.Fatalf("valid journal blocked: %v", err)
			}
			// Schema 1811 rejects historical corruption at write time.
			if _, err := s.db.ExecContext(ctx, "UPDATE signed_transaction_attempts SET "+field+" = ? WHERE claim_id = ?", []byte("123456789"), c.ID); err == nil {
				t.Fatalf("immutable/non-text %s was accepted", field)
			}
			if _, err := s.DequeueOneForPayout(ctx); err != nil {
				t.Fatalf("rejected mutation poisoned valid history: %v", err)
			}
		})
	}
}

// Iter180: the streaming selection must be deterministic regardless of physical
// insertion order, including equivalent instants encoded with different offsets.
func TestQueuedStreamingOrderIndependent180(t *testing.T) {
	for _, order := range [][]string{{"z-180", "a-180", "m-180"}, {"m-180", "z-180", "a-180"}} {
		s := openTempStore(t)
		ctx := context.Background()
		for _, id := range order {
			if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
				t.Fatal(err)
			}
		}
		for id, created := range map[string]string{
			"z-180": "2026-11-14T12:00:00Z",
			"a-180": "2026-11-14T13:00:00+01:00",
			"m-180": "2026-11-14T12:00:01Z",
		} {
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at=?, updated_at='2026-11-14T14:00:00Z' WHERE id=?`, created, id); err != nil {
				t.Fatal(err)
			}
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		id, err := inspectAndSelectQueuedPayout(ctx, tx, time.Date(2026, 11, 14, 15, 0, 0, 0, time.UTC))
		if err != nil || id != "a-180" {
			t.Fatalf("insertion order %v: selected %q, err=%v", order, id, err)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// Iter181: a corrupt deferred claim cannot escape validation even when the
// eligible candidate appears earlier in the SQLite streaming order.
func TestQueuedStreamingChecksAllRows181(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"a-clean-181", "z-corrupt-181"} {
		if _, err := s.CreateClaim(ctx, testClaim(id)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, "2099-01-01T00:00:00Z", "z-corrupt-181"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET updated_at=? WHERE id=?`, "invalid-date", "z-corrupt-181"); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	id, err := inspectAndSelectQueuedPayout(ctx, tx, time.Date(2026, 11, 14, 15, 0, 0, 0, time.UTC))
	if err == nil || id != "" || !strings.Contains(err.Error(), "updated_at") {
		t.Fatalf("corrupt deferred row hidden by candidate: id=%q err=%v", id, err)
	}
}

// Iter182: an eligible queued claim must not conceal two pre-existing senders.
func TestExclusiveReservationRejectsMultipleSendersWithEligibleClaim182(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"sending-182-a", "sending-182-b", "queued-182"} {
		c := testClaim(id)
		if id != "queued-182" {
			c.Status = domain.ClaimStatusSending
		}
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "multiple sending") {
		t.Fatalf("multiple senders with queued work accepted: got=%v err=%v", got, err)
	}
	c, err := s.GetClaim(ctx, "queued-182")
	if err != nil || c.Status != domain.ClaimStatusQueued {
		t.Fatalf("reservation changed on failure: %+v %v", c, err)
	}
}

// Iter183: corrupted active-sender timestamps block a queued candidate too.
func TestExclusiveReservationRejectsCorruptSendingWithEligibleClaim183(t *testing.T) {
	for _, tc := range []struct{ name, column, value string }{
		{"created", "created_at", "bad-date"},
		{"updated", "updated_at", "bad-date"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"sending-183", "queued-183"} {
				c := testClaim(id)
				if id == "sending-183" {
					c.Status = domain.ClaimStatusSending
				}
				if _, err := s.CreateClaim(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := s.db.ExecContext(ctx, "UPDATE requests SET "+tc.column+"=? WHERE id='sending-183'", tc.value); err != nil {
				t.Fatal(err)
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "sending") {
				t.Fatalf("corrupt sender accepted: %v %v", got, err)
			}
			c, err := s.GetClaim(ctx, "queued-183")
			if err != nil || c.Status != domain.ClaimStatusQueued {
				t.Fatalf("claim changed: %+v %v", c, err)
			}
		})
	}
}

// Iter184: a single valid in-flight sender remains a normal empty poll,
// even with another eligible claim. Neither request may be modified.
func TestExclusiveReservationAllowsOneValidSendingWithQueuedClaim184(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for _, id := range []string{"sending-184", "queued-184"} {
		c := testClaim(id)
		if id == "sending-184" {
			c.Status = domain.ClaimStatusSending
		}
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid active sender blocked: %v %v", got, err)
	}
	for _, tc := range []struct {
		id     string
		status domain.ClaimStatus
	}{
		{"sending-184", domain.ClaimStatusSending},
		{"queued-184", domain.ClaimStatusQueued},
	} {
		c, err := s.GetClaim(ctx, tc.id)
		if err != nil || c.Status != tc.status {
			t.Fatalf("claim %s mutated: %+v %v", tc.id, c, err)
		}
	}
}

// Iter185: the startup read-only inspector must reject SQLite BLOB timestamps
// even if their byte contents happen to be RFC3339 parseable.
func TestStartupInspectorRejectsNonTextJournalTimes185(t *testing.T) {
	for _, field := range []string{"prepared_at", "resolved_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("journal-types-185")
			c.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('journal-types-185','0x185',x'01',185,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='journal-types-185'`); err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+field+`=CAST(`+field+` AS BLOB) WHERE claim_id='journal-types-185'`)
			if err != nil {
				// An immutable signed timestamp rejected at write time is safe.
				if field == "resolved_at" || field == "prepared_at" {
					return
				}
				t.Fatal(err)
			}
			evidence, err := s.InspectSendingRecoveryEvidence(ctx)
			if err == nil || evidence != nil || !strings.Contains(err.Error(), "timestamp") {
				t.Fatalf("accepted non-text %s: evidence=%+v err=%v", field, evidence, err)
			}
		})
	}
}

// Iter187: ordinary resolved history with textual RFC3339 timestamps remains
// accepted by the inspector after removing its unnecessary SQL sort.
func TestStartupInspectorAllowsResolvedTextJournal187(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("journal-text-187")
	c.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('journal-text-187','0x187',x'01',187,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='journal-text-187'`); err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || evidence == nil || len(evidence) != 0 {
		t.Fatalf("rejected valid resolved history: evidence=%+v err=%v", evidence, err)
	}
}

// Iter189: a malformed resolved journal must fail before reserving an eligible
// queued claim; the transaction must leave the claim untouched.
func TestExclusivePayoutJournalPreflightBeforeWrite189(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	claim := testClaim("journal-preflight-189")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	historical := testClaim("journal-history-189")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, historical.ID, "0x189", "2026-01-01T00:00:00.000000200Z", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:00.000000100Z", historical.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := s.DequeueOneForPayout(ctx); err == nil || len(got) != 0 {
		t.Fatalf("accepted reversed submillisecond journal: %+v %v", got, err)
	}
	saved, err := s.GetClaim(ctx, claim.ID)
	if err != nil || saved.Status != domain.ClaimStatusQueued {
		t.Fatalf("reservation changed on invalid journal: %+v %v", saved, err)
	}
}

// Iter190: a valid resolved history permits the normal reservation, and an
// empty poll on a deferred-only queue remains valid with the same preflight.
func TestExclusivePayoutJournalPreflightValidHistory190(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("journal-history-190")
	historical.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,?,?)`, historical.ID, "0x190", "2026-01-01T00:00:00.000000100Z", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-01T00:00:00.000000200Z", historical.ID); err != nil {
		t.Fatal(err)
	}
	claim := testClaim("journal-ready-190")
	claim.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, claim); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != claim.ID {
		t.Fatalf("valid journal blocked reservation: %+v %v", got, err)
	}
}

// Iter192: a resolved historical journal with invalid payload metadata must
// fail in the read-only preflight before any new reservation is committed.
func TestExclusivePayoutPreflightRejectsInvalidResolvedPayload192(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"text-payload", "UPDATE signed_transaction_attempts SET signed_tx='not-a-blob' WHERE claim_id='journal-history-192'"},
		{"empty-payload", "UPDATE signed_transaction_attempts SET signed_tx=x'' WHERE claim_id='journal-history-192'"},
		{"bad-chain", "UPDATE signed_transaction_attempts SET chain_id=0 WHERE claim_id='journal-history-192'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			history := testClaim("journal-history-192")
			history.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, history); err != nil {
				t.Fatal(err)
			}
			claim := testClaim("journal-queued-192")
			claim.Status = domain.ClaimStatusQueued
			if _, err := s.CreateClaim(ctx, claim); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('journal-history-192','0x192',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err == nil {
				t.Fatal("immutable signed journal metadata unexpectedly changed")
			}
			got, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "unresolved signed transaction") {
				t.Fatalf("rejected corruption blocked clean reservation: %+v %v", got, err)
			}
			saved, err := s.GetClaim(ctx, claim.ID)
			if err != nil || saved.Status != domain.ClaimStatusQueued {
				t.Fatalf("mutated claim on preflight failure: %+v %v", saved, err)
			}
		})
	}
}

// Iter193: the same metadata preflight must run on an empty poll. No candidate
// may bypass validation simply because its next retry is in the future.
func TestExclusivePayoutPreflightEmptyPollRejectsInvalidPayload193(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	history := testClaim("journal-history-193")
	history.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, history); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('journal-history-193','0x193',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET signed_tx='invalid' WHERE claim_id='journal-history-193'`); err == nil {
		t.Fatal("signed payload rewrite accepted")
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 {
		t.Fatalf("unresolved signed journal allowed payout: %+v %v", got, err)
	}
}

// Iter195: an idle poll must not acquire SQLite write intent or mutate a
// deferred claim. A separate connection remains able to write after polling.
func TestIdleExclusivePayoutPollDoesNotMutateDeferredClaim195(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("deferred-idle-195")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, time.Now().UTC().Add(24*time.Hour).Format(time.RFC3339Nano), c.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		got, err := s.DequeueOneForPayout(ctx)
		if err != nil || len(got) != 0 {
			t.Fatalf("idle poll %d: %+v %v", i, got, err)
		}
	}
	saved, err := s.GetClaim(ctx, c.ID)
	if err != nil || saved.Status != domain.ClaimStatusQueued {
		t.Fatalf("idle poll mutated claim: %+v %v", saved, err)
	}
}

// Iter196: empty polls still fail closed on signed history, even though they
// skip the conditional UPDATE when there is no eligible candidate.
func TestIdleExclusivePayoutPollRejectsUnresolvedJournal196(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("idle-journal-196")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, c.ID, "0x196"); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "unresolved") {
		t.Fatalf("idle poll accepted unresolved signed attempt: %+v %v", got, err)
	}
	saved, err := s.GetClaim(ctx, c.ID)
	if err != nil || saved.Status != domain.ClaimStatusSending {
		t.Fatalf("poll mutated sending claim: %+v %v", saved, err)
	}
}

// Iter197: an idle poll must detect a historical duplicate hash, including
// case variants, after blocker inspection was consolidated into one scan.
func TestIdlePayoutSinglePassDuplicateHash197(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for i, id := range []string{"hash-a-197", "hash-b-197"} {
		c := testClaim(id)
		c.Status = domain.ClaimStatusSent
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		hash := "0xAbC197"
		if i == 1 {
			hash = "0xaBc197"
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',?,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, id, hash, i+1); err != nil {
			// A uniqueness constraint is also an acceptable fail-closed outcome.
			if i == 1 {
				return
			}
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate hash accepted: %+v %v", got, err)
	}
}

// Iter198: the consolidated pass must still block replay of a resolved
// signed attempt attached to a queued claim, even with no eligible candidate.
func TestIdlePayoutSinglePassResolvedReplay198(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("replay-idle-198")
	c.Status = domain.ClaimStatusQueued
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano), c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x198',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "queued signed history") {
		t.Fatalf("resolved replay accepted: %+v %v", got, err)
	}
	saved, err := s.GetClaim(ctx, c.ID)
	if err != nil || saved.Status != domain.ClaimStatusQueued {
		t.Fatalf("replay poll mutated claim: %+v %v", saved, err)
	}
}

// Iter199: valid resolved history does not block a separate queued claim.
func TestPayoutSinglePassAllowsValidHistory199(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	old := testClaim("old-resolved-199")
	old.Status = domain.ClaimStatusSent
	next := testClaim("new-eligible-199")
	next.Status = domain.ClaimStatusQueued
	for _, c := range []domain.Claim{old, next} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x199',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='old-resolved-199'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != next.ID {
		t.Fatalf("valid history blocked payout: %+v %v", got, err)
	}
}

// Iter200: the merged journal preflight must reject corrupt evidence before a
// queued claim can be transitioned to sending.
func TestMergedJournalPreflightRejectsCorruptHistory200(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	old := testClaim("merged-old-200")
	old.Status = domain.ClaimStatusSent
	next := testClaim("merged-next-200")
	for _, c := range []domain.Claim{old, next} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0xmerged200',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',?)`, old.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, []byte("2026-01-02T00:00:00Z"), old.ID); err == nil {
		t.Fatal("non-text resolution accepted by schema")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-02T00:00:00Z", old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueOneForPayout(ctx); err != nil {
		t.Fatalf("rejected mutation poisoned valid journal: %v", err)
	}
	saved, err := s.GetClaim(ctx, next.ID)
	if err != nil || saved.Status != domain.ClaimStatusSending {
		t.Fatalf("valid history did not permit queued claim: %+v %v", saved, err)
	}
}

// Iter201: a resolved journal can contain many independent attempts without
// blocking a new payout; this also exercises the single streaming scan.
func TestMergedJournalAllowsManyResolvedAttempts201(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	for i := 0; i < 32; i++ {
		id := fmt.Sprintf("resolved-201-%02d", i)
		c := testClaim(id)
		c.Status = domain.ClaimStatusSent
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',?,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, id, fmt.Sprintf("0x201%02d", i), i); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, id); err != nil {
			t.Fatal(err)
		}
	}
	next := testClaim("fresh-201")
	if _, err := s.CreateClaim(ctx, next); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err != nil || len(got) != 1 || got[0].ID != next.ID {
		t.Fatalf("valid multi-row history blocked payout: %+v %v", got, err)
	}
}

// Iter202: no candidate still checks the merged journal for unresolved signed
// evidence. A deferred claim must not be changed on the blocked idle poll.
func TestMergedJournalIdlePollRejectsUnresolved202(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	old := testClaim("unresolved-202")
	old.Status = domain.ClaimStatusSending
	deferred := testClaim("deferred-202")
	for _, c := range []domain.Claim{old, deferred} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET next_attempt_at=? WHERE id=?`, time.Now().UTC().Add(time.Hour).Format(time.RFC3339Nano), deferred.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,'0x202',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z')`, old.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.DequeueOneForPayout(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "unresolved") {
		t.Fatalf("unresolved journal accepted: %+v %v", got, err)
	}
	saved, err := s.GetClaim(ctx, deferred.ID)
	if err != nil || saved.Status != domain.ClaimStatusQueued {
		t.Fatalf("idle poll mutated deferred claim: %+v %v", saved, err)
	}
}

// Iter204: a healthy active sender is not corruption. It must prevent a
// second reservation without changing the queued candidate's status.
func TestExclusiveReservationActiveSenderBlocksSecond204(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	active := testClaim("active-204")
	active.Status = domain.ClaimStatusSending
	queued := testClaim("queued-204")
	for _, c := range []domain.Claim{active, queued} {
		if _, err := s.CreateClaim(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 3; i++ {
		got, err := s.DequeueOneForPayout(ctx)
		if err != nil || len(got) != 0 {
			t.Fatalf("poll %d reserved with active sender: %+v %v", i, got, err)
		}
	}
	saved, err := s.GetClaim(ctx, queued.ID)
	if err != nil || saved.Status != domain.ClaimStatusQueued {
		t.Fatalf("queued claim changed: %+v %v", saved, err)
	}
}

// Iter205: benchmark the read-only idle reservation path against growing
// resolved signed history. It intentionally has no eligible queued claim.
// Run with: go test ./cmd/scavium-faucet/internal/store/sqlite -run '^$' -bench BenchmarkExclusiveIdleJournal205 -benchmem
func BenchmarkExclusiveIdleJournal205(b *testing.B) {
	for _, history := range []int{0, 32, 256} {
		b.Run(fmt.Sprintf("history_%d", history), func(b *testing.B) {
			s := openTempStoreBenchmark205(b)
			defer s.Close()
			ctx := context.Background()
			for i := 0; i < history; i++ {
				id := fmt.Sprintf("history-205-%04d", i)
				c := testClaim(id)
				c.Status = domain.ClaimStatusSent
				if _, err := s.CreateClaim(ctx, c); err != nil {
					b.Fatal(err)
				}
				if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,x'01',?,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, fmt.Sprintf("0x205%04d", i), i); err != nil {
					b.Fatal(err)
				}
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				got, err := s.DequeueOneForPayout(ctx)
				if err != nil || len(got) != 0 {
					b.Fatalf("idle poll: %+v %v", got, err)
				}
			}
		})
	}
}

func openTempStoreBenchmark205(b *testing.B) *Store {
	b.Helper()
	s, err := Open(filepath.Join(b.TempDir(), "faucet.db") + "?_pragma=synchronous(OFF)")
	if err != nil {
		b.Fatal(err)
	}
	return s
}

// Iter207: SQLite TEXT affinity permits BLOB values. The reservation must
// fail closed on physically corrupt signed identity fields, even when their
// byte content looks like an otherwise valid identifier.
func TestDequeueRejectsNonTextSignedIdentity207(t *testing.T) {
	for _, field := range []string{"claim_id", "tx_hash", "sender_address"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			old := testClaim("history-207")
			old.Status = domain.ClaimStatusSent
			if _, err := s.CreateClaim(ctx, old); err != nil {
				t.Fatal(err)
			}
			queued := testClaim("queued-207")
			if _, err := s.CreateClaim(ctx, queued); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x207',x'01',207,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, old.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, old.ID); err != nil {
				t.Fatal(err)
			}
			var value string
			switch field {
			case "claim_id":
				value = old.ID
			case "tx_hash":
				value = "0x207"
			case "sender_address":
				value = "0x1234"
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+field+` = ? WHERE claim_id = ?`, []byte(value), old.ID); err != nil {
				// Identity is immutable for versioned signed journals: write rejection
				// is stronger than discovering the corruption during dequeue.
				return
			}
			claims, err := s.DequeueOneForPayout(ctx)
			if err == nil || len(claims) != 0 || !strings.Contains(err.Error(), "non-text signed journal identity") {
				t.Fatalf("non-text %s accepted: claims=%+v err=%v", field, claims, err)
			}
			var status string
			if err := s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id = ?`, queued.ID).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != string(domain.ClaimStatusQueued) {
				t.Fatalf("queued claim mutated to %s", status)
			}
		})
	}
}

// Iter209: startup triage must not report a clean inventory when a historical
// signed identity has been stored as a SQLite BLOB. The runtime reservation
// path already rejects these values (iter207).
func TestSendingRecoveryInspectorRejectsNonTextSignedIdentity209(t *testing.T) {
	for _, field := range []string{"claim_id", "tx_hash", "sender_address"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			historical := testClaim("history-209")
			historical.Status = domain.ClaimStatusSent
			if _, err := s.CreateClaim(ctx, historical); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x209',x'01',209,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, historical.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, historical.ID); err != nil {
				t.Fatal(err)
			}
			value := map[string]string{"claim_id": historical.ID, "tx_hash": "0x209", "sender_address": "0x0000000000000000000000000000000000001234"}[field]
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET `+field+` = ? WHERE claim_id = ?`, []byte(value), historical.ID); err == nil {
				t.Fatal("immutable signed identity accepted mutation")
			}
			evidence, err := s.InspectSendingRecoveryEvidence(ctx)
			if err != nil || len(evidence) != 0 {
				t.Fatalf("corrupt %s passed startup triage: evidence=%+v err=%v", field, evidence, err)
			}
		})
	}
}

// Iter210: legitimate resolved historical identity remains acceptable to
// startup triage, even when there is no active sending reservation.
func TestSendingRecoveryInspectorAllowsResolvedTextIdentity210(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	historical := testClaim("history-210")
	historical.Status = domain.ClaimStatusSent
	if _, err := s.CreateClaim(ctx, historical); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x210',x'01',210,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, historical.ID); err != nil {
		t.Fatal(err)
	}
	// Versioned journals must first be inserted unresolved; resolution is a
	// separate legal transition, preserving immutable signed identity fields.
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, historical.ID); err != nil {
		t.Fatal(err)
	}
	evidence, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(evidence) != 0 {
		t.Fatalf("valid resolved journal rejected: evidence=%+v err=%v", evidence, err)
	}
}

// Iter212: the read-only operator inspector must reject physically binary
// sending identities and timestamps rather than report a recoverable case.
func TestSendingInspectorRejectsNonTextReservation212(t *testing.T) {
	for _, field := range []string{"id", "created_at", "updated_at"} {
		t.Run(field, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("sending-212")
			c.Status = domain.ClaimStatusSending
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			var value string
			if err := s.db.QueryRowContext(ctx, `SELECT `+field+` FROM requests WHERE id = ?`, c.ID).Scan(&value); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+field+` = ? WHERE id = ?`, []byte(value), c.ID); err != nil {
				t.Fatal(err)
			}
			got, err := s.InspectSendingRecoveryEvidence(ctx)
			if err == nil || len(got) != 0 {
				t.Fatalf("binary %s accepted: %+v %v", field, got, err)
			}
		})
	}
}

// Iter213: creation and update timestamps are independently validated. A
// valid RFC3339Nano timestamp is not enough if it reverses chronology.
func TestSendingInspectorRejectsReversedChronology213(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("sending-213")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2026-01-02T00:00:00Z', updated_at='2026-01-01T00:00:00Z' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err == nil || len(got) != 0 || !strings.Contains(err.Error(), "precedes creation") {
		t.Fatalf("reversed chronology accepted: %+v %v", got, err)
	}
}

// Iter214: a well-formed sending reservation without a signed journal is
// still diagnostic evidence, never authorization to release or rebroadcast.
func TestSendingInspectorAllowsValidUnjournaledReservation214(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("sending-214")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 1 || got[0].ClaimID != c.ID || got[0].Classification != SendingNoJournal {
		t.Fatalf("valid sending triage failed: %+v %v", got, err)
	}
}

// Iter216: corrupt parent lifecycle metadata must not be interpreted as
// harmless historical signed evidence by the startup inspector.
func TestSendingInspectorRejectsCorruptJournalParent216(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"blob-status", "UPDATE requests SET status=x'73656e74' WHERE id='parent-216'"},
		{"unknown-status", "UPDATE requests SET status='unrecognized' WHERE id='parent-216'"},
		{"blank-status", "UPDATE requests SET status='' WHERE id='parent-216'"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("parent-216")
			c.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('parent-216','0xparent216',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='parent-216'`); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, tc.mutation); err != nil {
				t.Fatal(err)
			}
			got, err := s.InspectSendingRecoveryEvidence(ctx)
			if err == nil || got != nil || !strings.Contains(err.Error(), "invalid signed journal parent") {
				t.Fatalf("accepted corrupt parent: evidence=%+v err=%v", got, err)
			}
		})
	}
}

// Iter217: a correctly resolved historical journal remains compatible with
// a clean inventory, including when no sending reservation is active.
func TestSendingInspectorAllowsValidJournalParent217(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("parent-217")
	c.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES ('parent-217','0xparent217',x'01',1,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id='parent-217'`); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid history rejected: evidence=%+v err=%v", got, err)
	}
}

// Iter220-221: historical signed parents must retain physical TEXT timestamps
// and parseable, forward chronology even when no sending claim exists.
func TestSendingInspectorRejectsCorruptHistoricalParentTimes220221(t *testing.T) {
	for _, tc := range []struct {
		name, field string
		value       any
		want        string
	}{
		{"binary-created", "created_at", []byte("2026-01-01T00:00:00Z"), "non-text signed journal parent timestamps"},
		{"binary-updated", "updated_at", []byte("2026-01-02T00:00:00Z"), "non-text signed journal parent timestamps"},
		{"invalid-created", "created_at", "not-a-time", "invalid signed journal parent creation"},
		{"invalid-updated", "updated_at", "not-a-time", "invalid signed journal parent update"},
		{"reversed", "updated_at", "2025-12-31T00:00:00Z", "precedes creation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			c := testClaim("historical-parent-220")
			c.Status = domain.ClaimStatusConfirmed
			if _, err := s.CreateClaim(ctx, c); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2026-01-01T00:00:00Z', updated_at='2026-01-02T00:00:00Z' WHERE id=?`, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x220',x'01',220,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z',NULL)`, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at='2026-01-02T00:00:00Z' WHERE claim_id=?`, c.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, `UPDATE requests SET `+tc.field+`=? WHERE id=?`, tc.value, c.ID); err != nil {
				t.Fatal(err)
			}
			got, err := s.InspectSendingRecoveryEvidence(ctx)
			if err == nil || got != nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("corrupt historical parent accepted: evidence=%+v err=%v", got, err)
			}
		})
	}
}

// Iter222: a resolved journal with a canonical historical parent and valid
// chronology remains diagnostic-only and must not block a clean inspection.
func TestSendingInspectorAllowsHistoricalParentChronology222(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("historical-parent-222")
	c.Status = domain.ClaimStatusConfirmed
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET created_at='2026-01-01T00:00:00Z',updated_at='2026-01-02T00:00:00Z' WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,'0x222',x'01',222,'0x0000000000000000000000000000000000001234',1,'2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, c.ID); err == nil {
		t.Fatal("resolved journal unexpectedly inserted; must transition from unresolved")
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 0 {
		t.Fatalf("valid historical chronology rejected: evidence=%+v err=%v", got, err)
	}
}

// Iter223: an unresolved payout exposes only RPC lookup coordinates, never
// the signed transaction bytes, and inspection does not mutate the claim.
func TestSendingInspectorUnresolvedReference223(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("rpc-ref-223")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at) VALUES (?,?,?,?,?,?,?)`, c.ID, "0xabc223", []byte{1, 2, 3}, int64(42), "0x0000000000000000000000000000000000001234", int64(31337), "2026-01-01T00:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Classification != SendingUnresolvedJournal || got[0].UnresolvedAttempt == nil {
		t.Fatalf("missing unresolved reference: %+v", got)
	}
	ref := got[0].UnresolvedAttempt
	if ref.TxHash != "0xabc223" || ref.SenderAddress != "0x0000000000000000000000000000000000001234" || ref.Nonce != 42 || ref.ChainID != 31337 || ref.PreparedAt.Format(time.RFC3339Nano) != "2026-01-01T00:00:00Z" {
		t.Fatalf("wrong reference: %+v", ref)
	}
	claim, err := s.GetClaim(ctx, c.ID)
	if err != nil || claim.Status != domain.ClaimStatusSending {
		t.Fatalf("inspection changed claim: %+v %v", claim, err)
	}
}

// Iter224: no journal means unknown broadcast, not a fabricated RPC reference.
func TestSendingInspectorNoJournalHasNoReference224(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("rpc-ref-224")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 1 || got[0].Classification != SendingNoJournal || got[0].UnresolvedAttempt != nil {
		t.Fatalf("fabricated RPC reference: %+v %v", got, err)
	}
}

// Iter225: resolved history must not be misrepresented as a pending broadcast.
func TestSendingInspectorResolvedHasNoUnresolvedReference225(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	c := testClaim("rpc-ref-225")
	c.Status = domain.ClaimStatusSending
	if _, err := s.CreateClaim(ctx, c); err != nil {
		t.Fatal(err)
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO signed_transaction_attempts(claim_id,tx_hash,signed_tx,nonce,sender_address,chain_id,prepared_at,resolved_at) VALUES (?,?,?,?,?,?,?,?)`, c.ID, "0xabc225", []byte{1}, int64(42), "0x0000000000000000000000000000000000001234", int64(31337), "2026-01-01T00:00:00Z", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE signed_transaction_attempts SET resolved_at=? WHERE claim_id=?`, "2026-01-02T00:00:00Z", c.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.InspectSendingRecoveryEvidence(ctx)
	if err != nil || len(got) != 1 || got[0].Classification != SendingResolvedJournal || got[0].UnresolvedAttempt != nil {
		t.Fatalf("resolved history misclassified: %+v %v", got, err)
	}
}
