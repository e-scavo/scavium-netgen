package sqlite

import (
	"context"
	"math/big"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Iter2795: a migrated version-0 reservation remains a historical contract,
// not a version-1 economic promise. The journal is nevertheless immutable
// payout evidence and must prevent a second signature after process restart.
func TestLegacyReservation2795JournalPersistsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "legacy.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	recipient := common.HexToAddress("0x1234567890123456789012345678901234567890")
	if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES('legacy-2795',?,'100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, recipient.Hex()); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2795, GasPrice: big.NewInt(1), Gas: 21000, To: &recipient, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if err = s.PrepareSignedTransaction(ctx, "legacy-2795", signed.Hash(), raw, 2795, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var version, count int
	if err = s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id='legacy-2795'`).Scan(&version); err != nil || version != 0 {
		t.Fatalf("version changed: %d %v", version, err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='legacy-2795' AND resolved_at IS NULL`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("journal missing: %d %v", count, err)
	}
	err = s.PrepareSignedTransaction(ctx, "legacy-2795", signed.Hash(), raw, 2795, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "unresolved signed transaction") {
		t.Fatalf("replay not blocked: %v", err)
	}
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts WHERE claim_id='legacy-2795'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("duplicate journal: %d %v", count, err)
	}
}

// Iter2796: a legacy unresolved signature fences unrelated claims too. The
// durable ambiguity is global, not scoped only to the historical claim.
func TestLegacyReservation2796BlocksOtherClaimsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "global-legacy.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	recipient := common.HexToAddress("0x1234567890123456789012345678901234567890")
	for _, id := range []string{"legacy-2796", "other-2796"} {
		version := 0
		if id == "other-2796" {
			version = 1
		}
		if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,?,'1','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, id, recipient.Hex(), version); err != nil {
			t.Fatal(err)
		}
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	sign := func(n uint64) (*types.Transaction, []byte) {
		t.Helper()
		tx, e := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: n, GasPrice: big.NewInt(1), Gas: 21000, To: &recipient, Value: big.NewInt(1)}), types.LatestSignerForChainID(big.NewInt(31337)), key)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := tx.MarshalBinary()
		if e != nil {
			t.Fatal(e)
		}
		return tx, raw
	}
	first, raw := sign(2796)
	if err = s.PrepareSignedTransaction(ctx, "legacy-2796", first.Hash(), raw, 2796, sender, 31337); err != nil {
		t.Fatal(err)
	}
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	second, raw2 := sign(2797)
	err = s.PrepareSignedTransaction(ctx, "other-2796", second.Hash(), raw2, 2797, sender, 31337)
	if err == nil || !strings.Contains(err.Error(), "unresolved signed transaction") {
		t.Fatalf("unrelated payout not fenced: %v", err)
	}
	var n int
	if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("journal count %d: %v", n, err)
	}
}
