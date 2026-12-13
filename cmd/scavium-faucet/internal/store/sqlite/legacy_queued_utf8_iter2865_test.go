package sqlite

import (
	"context"
	"strings"
	"testing"
)

func TestLegacy2865InvalidUTF8MetadataBlocksEntireQueue(t *testing.T) {
	for _, column := range []string{"reason", "token_id", "token_symbol", "campaign_id", "invitation_code", "token_type", "token_address"} {
		t.Run(column, func(t *testing.T) {
			s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			ctx := context.Background()
			insert := `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,next_attempt_at) VALUES(?,?,'1','native','','queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`
			address := "0x1234567890123456789012345678901234567890"
			if _, err := s.db.ExecContext(ctx, insert, "eligible-2865", address, nil); err != nil {
				t.Fatal(err)
			}
			if _, err := s.db.ExecContext(ctx, insert, "deferred-2865", address, "2099-01-01T00:00:00Z"); err != nil {
				t.Fatal(err)
			}
			// CAST to TEXT deliberately preserves invalid UTF-8 while typeof() is text.
			query := `UPDATE requests SET ` + column + `=CAST(x'ff' AS TEXT) WHERE id='deferred-2865'`
			if _, err := s.db.ExecContext(ctx, query); err != nil {
				t.Fatal(err)
			}
			if _, err := s.DequeueBatch(ctx, 1); err == nil || !strings.Contains(err.Error(), "invalid queued chronology") {
				t.Fatalf("invalid UTF-8 in %s was accepted: %v", column, err)
			}
			var sending int
			if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM requests WHERE status='sending'`).Scan(&sending); err != nil || sending != 0 {
				t.Fatalf("partial reservation %d: %v", sending, err)
			}
		})
	}
}

func TestLegacy2866ValidUTF8MetadataDoesNotBlockReservation(t *testing.T) {
	s, err := openFreshDurableTestStore6569_6(t, t.TempDir()+"/queue.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,reason,token_symbol,created_at,updated_at) VALUES('valid-2866','0x1234567890123456789012345678901234567890','1','native','','queued','revisión válida','Símbolo','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 1 || claims[0].ID != "valid-2866" {
		t.Fatalf("unexpected reservation: %+v", claims)
	}
}
