package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter3230: the verified recovery handoff must reject mutations introduced
// by SQLite AFTER DELETE triggers, not merely concurrent external writers.
func TestBroadcast3230RecoveryDeleteTriggerMutatesJournalOrClaim(t *testing.T) {
	for _, tc := range []struct{ name, sql string }{
		{"claim-status", `UPDATE requests SET status='confirmed' WHERE id=OLD.claim_id;`},
		{"journal-nonce", `UPDATE signed_transaction_attempts SET nonce=nonce+1 WHERE claim_id=OLD.claim_id;`},
		{"journal-resolved", `UPDATE signed_transaction_attempts SET resolved_at='2026-01-01T00:00:00Z' WHERE claim_id=OLD.claim_id;`},
		{"journal-signed-bytes", `UPDATE signed_transaction_attempts SET signed_tx=zeroblob(length(signed_tx)) WHERE claim_id=OLD.claim_id;`},
		{"claim-address", `UPDATE requests SET address='0x0000000000000000000000000000000000000001' WHERE id=OLD.claim_id;`},
		{"claim-amount", `UPDATE requests SET amount_wei='999' WHERE id=OLD.claim_id;`},
		{"claim-token-id", `UPDATE requests SET token_id='another-asset' WHERE id=OLD.claim_id;`},
		{"claim-token-type", `UPDATE requests SET token_type='erc20' WHERE id=OLD.claim_id;`},
		{"claim-token-contract", `UPDATE requests SET token_address='0x0000000000000000000000000000000000000001' WHERE id=OLD.claim_id;`},
		{"claim-reservation-version", `UPDATE requests SET signed_payout_reservation_version=1 WHERE id=OLD.claim_id;`},
		{"claim-address-type", `UPDATE requests SET address=CAST(address AS BLOB) WHERE id=OLD.claim_id;`},
		{"claim-amount-type", `UPDATE requests SET amount_wei=CAST(amount_wei AS BLOB) WHERE id=OLD.claim_id;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			dbPath := filepath.Join(t.TempDir(), "handoff.db")
			s, err := openFreshDurableTestStore6569_6(t, dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = s.Close() }()
			hash, raw, sender := signedFixture93(t, 3230)
			id := "handoff-trigger-3230"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, id, sender.Hex()); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 3230, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.BeginSignedBroadcast(ctx, id, hash); err != nil {
				t.Fatal(err)
			}
			s.broadcastLockMu.Lock()
			unlockBroadcastFile(s.broadcastLock)
			s.broadcastLock = nil
			s.broadcastLockMu.Unlock()
			header := &types.Header{Number: big.NewInt(100)}
			receipt := &types.Receipt{TxHash: hash, BlockNumber: big.NewInt(100), BlockHash: header.Hash(), Status: types.ReceiptStatusSuccessful, GasUsed: 21000}
			reader := &switchingBroadcastChain2742{chainReader2703: chainReader2703{receipt: receipt, header: header, head: 105}, chainID: 31337}
			if _, err = s.db.ExecContext(ctx, `CREATE TRIGGER mutate_recovery_3230 AFTER DELETE ON broadcast_inflight BEGIN `+tc.sql+` END`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err == nil {
				t.Fatal("released RPC marker after trigger mutated authority")
			}
			var markers, pending int
			var status string
			var nonce int64
			var address, amount string
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
				t.Fatalf("marker rollback: %d %v", markers, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil || pending != 1 {
				t.Fatalf("journal rollback: %d %v", pending, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT nonce FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&nonce); err != nil || nonce != 3230 {
				t.Fatalf("nonce rollback: %d %v", nonce, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil || status != "sending" {
				t.Fatalf("status rollback: %s %v", status, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT address,amount_wei FROM requests WHERE id=?`, id).Scan(&address, &amount); err != nil || address != sender.Hex() || amount != "1" {
				t.Fatalf("payout identity rollback: %s %s %v", address, amount, err)
			}
			// Iter3232: the rollback must survive a process-equivalent close
			// and reopen before an operator retries the verified handoff.
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 1 {
				t.Fatalf("marker after restart: %d %v", markers, err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NULL`, id).Scan(&pending); err != nil || pending != 1 {
				t.Fatalf("journal after restart: %d %v", pending, err)
			}
			// Iter3236: restart must preserve the original payout destination
			// and amount as well as the signed journal and RPC marker.
			if err = s.db.QueryRowContext(ctx, `SELECT address,amount_wei FROM requests WHERE id=?`, id).Scan(&address, &amount); err != nil || address != sender.Hex() || amount != "1" {
				t.Fatalf("payout identity after restart: %s %s %v", address, amount, err)
			}
			if _, err = s.db.ExecContext(ctx, `DROP TRIGGER mutate_recovery_3230`); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseVerifiedBroadcastBarrierStrict2767(ctx, reader, 3); err != nil {
				t.Fatalf("safe retry: %v", err)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM broadcast_inflight`).Scan(&markers); err != nil || markers != 0 {
				t.Fatalf("marker after retry: %d %v", markers, err)
			}
		})
	}
}
