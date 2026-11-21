package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum/common"
)

func setupConfirmedProof317(t *testing.T) (*Store, string) {
	t.Helper()
	s, id := setupSendingRPC235(t)
	ctx := context.Background()
	fence, err := s.AcquireReconciliationFence(ctx, "proof-317", time.Minute)
	if err != nil {
		s.Close()
		t.Fatal(err)
	}
	var hash string
	if err := s.db.QueryRowContext(ctx, `SELECT tx_hash FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&hash); err != nil {
		s.Close()
		t.Fatal(err)
	}
	result, err := s.db.ExecContext(ctx, `INSERT INTO reconciliation_observations(claim_id,tx_hash,fence_generation,fence_owner,receipt_found,confirmed,reverted,observed_at) VALUES(?,?,?,?,1,1,0,?)`, id, hash, fence.Generation, fence.Owner, time.Now().UTC().Format(time.RFC3339Nano))
	if err != nil {
		s.Close()
		t.Fatal(err)
	}
	oid, err := result.LastInsertId()
	if err != nil {
		s.Close()
		t.Fatal(err)
	}
	evidence := chain.SignedAttemptInspection{Hash: common.HexToHash(hash), BlockHash: common.HexToHash("0x1234"), ReceiptFound: true, Confirmed: true, ReceiptStatus: 1, ReceiptEvidenceHash: common.HexToHash("0x1335"), Confirmations: 3, BlockNumber: 100, GasUsed: 21000}
	if err := s.ResolveConfirmedSignedAttemptFenced(ctx, id, oid, *fence, evidence); err != nil {
		s.Close()
		t.Fatal(err)
	}
	return s, id
}

func TestFencedConfirmationProofRead317(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	proof, err := s.LoadFencedConfirmationProof(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if proof.ClaimID != id || proof.BlockNumber != 100 || proof.GasUsed != 21000 || proof.Confirmations != 3 {
		t.Fatalf("unexpected proof: %+v", proof)
	}
	_, err = s.LoadFencedConfirmationProof(context.Background(), "missing-proof-317")
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing proof: %v", err)
	}
}

func TestFencedConfirmationProofRejectsTampering317(t *testing.T) {
	for _, tc := range []struct{ name, statement string }{
		{"proof_hash", `UPDATE reconciliation_confirmations SET tx_hash='0xbeef'`},
		{"proof_block_type", `UPDATE reconciliation_confirmations SET block_number=CAST('100' AS BLOB)`},
		{"observation_owner", `UPDATE reconciliation_observations SET fence_owner='wrong-owner'`},
		{"journal_hash", `UPDATE signed_transaction_attempts SET tx_hash='0xbeef'`},
		{"transaction_gas", `UPDATE transactions SET gas_used=21001`},
		{"request_status", `UPDATE requests SET status='sending'`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), tc.statement); err != nil {
				// Iter1447: a schema constraint rejecting the adversarial UPDATE
				// is a successful fail-closed outcome, not a skipped test.
				// Other SQL errors must remain test failures.
				if !strings.Contains(strings.ToLower(err.Error()), "constraint") && !strings.Contains(strings.ToLower(err.Error()), "datatype mismatch") {
					t.Fatalf("unexpected corruption setup failure: %v", err)
				}
				t.Logf("schema rejected corrupt evidence: %v", err)
				return
			}
			if _, err := s.LoadFencedConfirmationProof(context.Background(), id); err == nil {
				t.Fatal("accepted inconsistent confirmation proof")
			}
		})
	}
}

func TestFencedConfirmationProofRejectsAmbiguousTransaction317(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	_, err := s.db.ExecContext(context.Background(), `INSERT INTO transactions(request_id,tx_hash,from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at) SELECT request_id,'0xabcdef',from_address,to_address,value_wei,status,block_number,gas_used,created_at,updated_at FROM transactions WHERE request_id=?`, id)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadFencedConfirmationProof(context.Background(), id); err == nil {
		t.Fatal("accepted ambiguous confirmed transaction inventory")
	}
}

// The proof must not predate either its diagnostic RPC observation or the
// signed journal resolution; all three timestamps are checked in one snapshot.
func TestFencedConfirmationProofRejectsChronology318(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"observation_after_resolution", `UPDATE reconciliation_observations SET observed_at='2999-01-01T00:00:00Z'`},
		{"journal_future_timestamp", `UPDATE signed_transaction_attempts SET resolved_at='2999-01-01T00:00:00Z'`},
		{"invalid_observation_timestamp", `UPDATE reconciliation_observations SET observed_at='invalid-date'`},
		{"invalid_journal_timestamp", `UPDATE signed_transaction_attempts SET resolved_at='invalid-date'`},
		{"blob_observation_timestamp", `UPDATE reconciliation_observations SET observed_at=CAST(observed_at AS BLOB)`},
		{"blob_observation_id", `UPDATE reconciliation_observations SET id=CAST(id AS BLOB)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), tc.query); err != nil {
				// Iter1447: a schema constraint rejecting the adversarial UPDATE
				// is a successful fail-closed outcome, not a skipped test.
				// Other SQL errors must remain test failures.
				if !strings.Contains(strings.ToLower(err.Error()), "constraint") && !strings.Contains(strings.ToLower(err.Error()), "datatype mismatch") {
					t.Fatalf("unexpected corruption setup failure: %v", err)
				}
				t.Logf("schema rejected corrupt evidence: %v", err)
				return
			}
			if _, err := s.LoadFencedConfirmationProof(context.Background(), id); err == nil {
				t.Fatal("accepted invalid proof chronology or physical storage")
			}
		})
	}
}

// A TEXT-valued claim must not be accepted through an implicit SQLite
// conversion of a BLOB identity in any of the linked records.
func TestFencedConfirmationProofRejectsNonTextLinkedIdentity319(t *testing.T) {
	for _, tc := range []struct{ name, query string }{
		{"request_id", `UPDATE requests SET id=CAST(id AS BLOB)`},
		{"journal_claim", `UPDATE signed_transaction_attempts SET claim_id=CAST(claim_id AS BLOB)`},
		{"transaction_request", `UPDATE transactions SET request_id=CAST(request_id AS BLOB)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			if _, err := s.db.ExecContext(context.Background(), tc.query); err != nil {
				// Iter1447: a schema constraint rejecting the adversarial UPDATE
				// is a successful fail-closed outcome, not a skipped test.
				// Other SQL errors must remain test failures.
				if !strings.Contains(strings.ToLower(err.Error()), "constraint") && !strings.Contains(strings.ToLower(err.Error()), "datatype mismatch") {
					t.Fatalf("unexpected corruption setup failure: %v", err)
				}
				t.Logf("schema rejected corrupt evidence: %v", err)
				return
			}
			if _, err := s.LoadFencedConfirmationProof(context.Background(), id); err == nil {
				t.Fatal("accepted non-TEXT linked identity")
			}
		})
	}
}
