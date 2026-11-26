package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"math/big"
)

type mutateProofRPC3019 struct{ change func() error }

func (r mutateProofRPC3019) TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error) {
	if err := r.change(); err != nil {
		return nil, err
	}
	return nil, ethereum.NotFound
}
func (r mutateProofRPC3019) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return nil, nil
}

// The RPC provider is allowed to interleave a database repair between the
// read-only proof snapshot and the audit write transaction.
func TestCanonical3019ProofChangesDuringRPC(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"deleted", `DELETE FROM reconciliation_confirmations WHERE claim_id=?`},
		{"changed_hash", `UPDATE reconciliation_confirmations SET tx_hash='0xdeadbeef' WHERE claim_id=?`},
		{"changed_height", `UPDATE reconciliation_confirmations SET block_number=block_number+1 WHERE claim_id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, id := setupConfirmedProof317(t)
			defer s.Close()
			// A real NotFound is returned after the concurrent change, so the audit
			// would normally persist a missing_receipt alert unless it revalidates.
			rpc := mutateProofRPC3019{change: func() error { _, err := s.db.Exec(tc.sql, id); return err }}
			n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
			if n != 0 || err == nil || !strings.Contains(err.Error(), "confirmation") {
				t.Fatalf("n=%d err=%v", n, err)
			}
			var cursor string
			e := s.db.QueryRow(`SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&cursor)
			if e != nil && !strings.Contains(e.Error(), "no rows") {
				t.Fatal(e)
			}
			if cursor != "" {
				t.Fatalf("cursor advanced: %q", cursor)
			}
			alerts, e := s.ListCanonicalAlerts2940(context.Background(), "", 10)
			if e != nil || len(alerts) != 0 {
				t.Fatalf("alerts=%+v err=%v", alerts, e)
			}
		})
	}
}

// Iter3020: a checkpoint that was valid before RPC cannot be silently reset
// when it disappears during the network round trip.
func TestCanonical3020CheckpointDeletedDuringRPC(t *testing.T) {
	s, id := setupConfirmedProof317(t)
	defer s.Close()
	if _, err := s.db.Exec(`CREATE TABLE canonical_audit_cursor_2942 (id INTEGER PRIMARY KEY CHECK(id=1), claim_id TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`INSERT INTO canonical_audit_cursor_2942(id,claim_id) VALUES(1,?)`, id); err != nil {
		t.Fatal(err)
	}
	// An empty page causes no RPC call. A second confirmation must be present
	// after the checkpoint to allow a controlled concurrent mutation.
	second := id + "-later"
	_, err := s.db.Exec(`INSERT INTO reconciliation_confirmations(claim_id,observation_id,tx_hash,block_hash,block_number,gas_used,confirmations,fence_generation,fence_owner,resolved_at) SELECT ?,observation_id+100000,tx_hash,block_hash,block_number,gas_used,confirmations,fence_generation,fence_owner,resolved_at FROM reconciliation_confirmations WHERE claim_id=?`, second, id)
	if err != nil {
		t.Fatal(err)
	}
	rpc := mutateProofRPC3019{change: func() error {
		_, err := s.db.Exec(`DELETE FROM reconciliation_confirmations WHERE claim_id=?`, id)
		return err
	}}
	n, err := s.RunCanonicalAuditCycle2942(context.Background(), rpc, 10)
	if n != 0 || err == nil || !strings.Contains(err.Error(), "checkpoint confirmation disappeared") {
		t.Fatalf("n=%d err=%v", n, err)
	}
	var after string
	if err := s.db.QueryRow(`SELECT claim_id FROM canonical_audit_cursor_2942 WHERE id=1`).Scan(&after); err != nil || after != id {
		t.Fatalf("after=%q err=%v", after, err)
	}
}
