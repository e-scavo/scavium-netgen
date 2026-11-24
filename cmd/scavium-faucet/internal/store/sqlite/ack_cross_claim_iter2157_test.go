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

// Iter2157: an Ack must not make a second claim sent for a payment already
// attributed to another claim, including a legacy case-variant hash. This
// test also checks that the rejected Ack rolls back the reservation update.
func TestAck2157RejectsCrossClaimHashBeforeSent(t *testing.T) {
	for _, status := range []string{"sent", "confirmed", "failed"} {
		t.Run(status, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			makeSentClaim624(t, s, "ack-owner-2157")
			var hash string
			if err := s.db.QueryRow(`SELECT tx_hash FROM transactions WHERE request_id=?`, "ack-owner-2157").Scan(&hash); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE transactions SET tx_hash=?,status=? WHERE request_id=?`, "0x"+strings.ToUpper(hash[2:]), status, "ack-owner-2157"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.Exec(`UPDATE requests SET status=? WHERE id=?`, status, "ack-owner-2157"); err != nil {
				t.Fatal(err)
			}
			if _, err := s.CreateClaim(context.Background(), testClaim("ack-candidate-2157")); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(context.Background(), 1); err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC()
			candidate := domain.Transaction{Hash: common.HexToHash(hash), From: common.HexToAddress("0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"), To: common.HexToAddress("0x70997970C51812dc3A010C7d01b50e0d17dc79C8"), ValueWei: big.NewInt(1), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
			if err := s.Ack(context.Background(), "ack-candidate-2157", candidate); err == nil {
				t.Fatal("Ack reused another claim's EVM payment")
			}
			var claimStatus string
			if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, "ack-candidate-2157").Scan(&claimStatus); err != nil {
				t.Fatal(err)
			}
			if claimStatus != "sending" {
				t.Fatalf("Ack partially committed: %s", claimStatus)
			}
			var count int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM transactions WHERE request_id=?`, "ack-candidate-2157").Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("Ack inserted %d transactions after collision", count)
			}
		})
	}
}
