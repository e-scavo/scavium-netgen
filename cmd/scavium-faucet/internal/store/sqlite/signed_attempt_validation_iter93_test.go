package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

func TestPrepareSignedTransactionRejectsInconsistentEvidence93(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES ('strict-93','0x1234','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	hash, payload, signer := signedFixture93(t, 7)
	cases := []struct {
		name    string
		hash    common.Hash
		payload []byte
		nonce   uint64
		sender  common.Address
		chain   int64
	}{
		{"invalid bytes", hash, []byte{1}, 7, signer, 31337},
		{"hash mismatch", common.HexToHash("0x1234"), payload, 7, signer, 31337},
		{"nonce mismatch", hash, payload, 8, signer, 31337},
		{"sender mismatch", hash, payload, 7, common.HexToAddress("0x1234"), 31337},
		{"chain mismatch", hash, payload, 7, signer, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := s.PrepareSignedTransaction(ctx, "strict-93", tc.hash, tc.payload, tc.nonce, tc.sender, tc.chain); err == nil {
				t.Fatal("invalid signed evidence accepted")
			}
			count, err := s.UnresolvedSignedTransactionCount(ctx)
			if err != nil || count != 0 {
				t.Fatalf("invalid evidence persisted: %d %v", count, err)
			}
		})
	}
	if err := s.PrepareSignedTransaction(ctx, "strict-93", hash, payload, 7, signer, 31337); err != nil {
		t.Fatalf("valid evidence rejected: %v", err)
	}
}
