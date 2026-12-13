package sqlite

import (
	"context"
	"path/filepath"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A v1 empty token_type may be historical TEXT, but not a BLOB that the SQL
// scanner silently decodes into the same empty Go string.
func TestAck6274VersionOneLegacyEmptyTokenRequiresTextStorage(t *testing.T) {
	for _, tc := range []struct{ name, mutation string }{
		{"empty_token_blob", `UPDATE requests SET token_type=CAST('' AS BLOB) WHERE id=?`},
		{"recipient_blob", `UPDATE requests SET address=CAST(address AS BLOB) WHERE id=?`},
		{"amount_blob", `UPDATE requests SET amount_wei=CAST(amount_wei AS BLOB) WHERE id=?`},
		{"contract_blob", `UPDATE requests SET token_address=CAST(token_address AS BLOB) WHERE id=?`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "ack-v1-empty.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			hash, raw, sender := signedFixture93(t, 234)
			id := "ack6274-legacy"
			if _, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,token_address,status,created_at,updated_at,signed_payout_reservation_version) VALUES (?,'0x0000000000000000000000000000000000001234','1','native','','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, id); err != nil {
				t.Fatal(err)
			}
			if err = s.PrepareSignedTransaction(ctx, id, hash, raw, 234, sender, 31337); err != nil {
				t.Fatal(err)
			}
			if err = s.Ack(ctx, id, domain.Transaction{Hash: hash}); err != nil {
				t.Fatal(err)
			}
			rows, e := s.db.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='trigger' AND tbl_name='requests'`)
			if e != nil {
				t.Fatal(e)
			}
			var names []string
			for rows.Next() {
				var name string
				if e = rows.Scan(&name); e != nil {
					t.Fatal(e)
				}
				names = append(names, name)
			}
			if e = rows.Err(); e != nil {
				t.Fatal(e)
			}
			rows.Close()
			for _, name := range names {
				if _, e = s.db.ExecContext(ctx, `DROP TRIGGER "`+name+`"`); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = s.db.ExecContext(ctx, `UPDATE requests SET token_type='' WHERE id=?`, id); e != nil {
				t.Fatal(e)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e != nil || !ok {
				t.Fatalf("valid legacy v1: ok=%v err=%v", ok, e)
			}
			if _, e = s.db.ExecContext(ctx, tc.mutation, id); e != nil {
				t.Fatalf("mutate: %v", e)
			}
			if ok, e := s.InspectDurableAck2749(ctx, id, hash); e == nil || ok {
				t.Fatalf("corrupt legacy v1 storage accepted: ok=%v err=%v", ok, e)
			}
		})
	}
}
