package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Iter2507: Ack ownership is a durable SQLite invariant, not a worker-local
// in-memory set. A separate connection after restart must reject a collision
// even when a legacy row uses uppercase hex and a terminal status.
func TestAck2507CrossConnectionRestartRejectsHashReuse(t *testing.T) {
	for _, status := range []string{"sent", "confirmed", "failed"} {
		t.Run(status, func(t *testing.T) {
			owner := openTempStore(t)
			makeSentClaim624(t, owner, "owner-2507")
			var hash string
			if err := owner.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "owner-2507").Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := owner.db.Exec(`UPDATE transactions SET tx_hash=?,status=? WHERE request_id=?`, "0x"+strings.ToUpper(hash[2:]), status, "owner-2507"); err != nil {
				t.Fatal(err)
			}
			if _, err := owner.db.Exec(`UPDATE requests SET status=? WHERE id=?`, status, "owner-2507"); err != nil {
				t.Fatal(err)
			}
			var dbPath string
			if err := owner.db.QueryRow(`PRAGMA database_list`).Scan(new(int), new(string), &dbPath); err != nil {
				t.Fatal(err)
			}
			if err := owner.Close(); err != nil {
				t.Fatal(err)
			}
			successor, err := Open(dbPath)
			if err != nil {
				t.Fatal(err)
			}
			defer successor.Close()
			ctx := context.Background()
			if _, err := successor.CreateClaim(ctx, testClaim("candidate-2507")); err != nil {
				t.Fatal(err)
			}
			if _, err := successor.DequeueBatch(ctx, 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			tx := domain.Transaction{Hash: common.HexToHash(hash), From: common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), To: common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"), ValueWei: big.NewInt(1), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			if err := successor.Ack(ctx, "candidate-2507", tx); err == nil {
				t.Fatal("restarted connection accepted another claim's hash")
			}
			var claimStatus string
			if err := successor.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "candidate-2507").Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sending" {
				t.Fatalf("rejected Ack changed claim status: %s", claimStatus)
			}
			var rows int
			if err := successor.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE request_id=?`, "candidate-2507").Scan(&rows); err != nil {
				t.Fatal(err)
			}
			if rows != 0 {
				t.Fatalf("rejected Ack inserted %d rows", rows)
			}
		})
	}
}
