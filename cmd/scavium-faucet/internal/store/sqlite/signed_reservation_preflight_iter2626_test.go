package sqlite

import (
	"context"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2626-2628: missing sending authority must not be interpreted as the
// historical version-0 contract. Legacy version 0 remains readable and
// preparable without silently applying the version-1 economic assertion.
func TestPrepareSigned2626MissingReservationAndLegacyCompatibility(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	recipient := common.HexToAddress("0x1234567890123456789012345678901234567890")
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 43, GasPrice: big.NewInt(1), Gas: 21000, To: &recipient, Value: big.NewInt(7)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	err = s.PrepareSignedTransaction(ctx, "missing-2626", signed.Hash(), raw, 43, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "read signed payout reservation") {
		t.Fatalf("missing authority: %v", err)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("journal on missing authority: count=%d err=%v", count, err)
	}
	// Legacy claims deliberately lack version-1 semantic binding: the signed
	// transaction may not match the catalog amount. Never auto-upgrade them.
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('legacy-2626',?,'9','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, recipient.Hex()); err != nil {
		t.Fatal(err)
	}
	if err := s.PrepareSignedTransaction(ctx, "legacy-2626", signed.Hash(), raw, 43, sender, 31337); err != nil {
		t.Fatalf("legacy version 0 changed: %v", err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='legacy-2626' AND resolved_at IS NULL`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("legacy journal: count=%d err=%v", count, err)
	}
}
