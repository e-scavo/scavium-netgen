package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter2989 documents the actual queue-to-reservation representation of the
// legacy native token defaults, before changing any economic-identity guard.
func TestNative2989LegacyDefaultsReservationShape(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/native.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	address := common.HexToAddress("0x1111111111111111111111111111111111111111")
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_type,token_decimals,amount_wei,status,created_at,updated_at) VALUES('native-2989',?,'native','native',18,'1000','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, address.Hex())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 {
		t.Fatalf("claims=%d", len(claims))
	}
	t.Logf("native reservation: tokenID=%q tokenType=%q decimals=%d", claims[0].TokenID, claims[0].TokenType, claims[0].TokenDecimals)
}
