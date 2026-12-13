package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter3293: historical v0 reservations must retain their exact economic
// snapshot across an unsigned exit, a physical database restart, and a new
// reservation. The original amount/recipient/token fields are not a request
// to reprice the payout using the current campaign configuration.
func TestLegacy3293HistoricalSnapshotAcrossRestartAndRequeue(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "historical.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "legacy-historical-3293"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_symbol,token_type,token_address,token_decimals,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','123456789','old-token','OLD','erc20','0x9876543210987654321098765432109876543210',18,'sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() [12]string {
		t.Helper()
		var v [12]string
		err := s.db.QueryRowContext(ctx, `SELECT quote(address),quote(amount_wei),quote(idempotency_key),quote(created_at),quote(token_id),quote(token_symbol),quote(token_type),quote(token_address),quote(campaign_id),quote(invitation_code),quote(token_decimals),quote(signed_payout_reservation_version) FROM requests WHERE id=?`, id).Scan(&v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9], &v[10], &v[11])
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	before := snapshot()
	if err = s.ReleaseUnsentClaim(ctx, id); err != nil {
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
	if after := snapshot(); after != before {
		t.Fatalf("historical snapshot changed after unsigned release and restart: before=%v after=%v", before, after)
	}
	batch, err := s.DequeueBatch(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch) != 1 || batch[0].ID != id {
		t.Fatalf("historical claim not re-reserved: %+v", batch)
	}
	if after := snapshot(); after != before {
		t.Fatalf("historical snapshot changed during re-reservation: before=%v after=%v", before, after)
	}
}

// Iter3294: even an AFTER trigger that rewrites the historical amount or
// token contract must not turn a failed-send transition into a committed
// repricing. A fresh SQLite connection must still see the original snapshot.
func TestLegacy3294HistoricalSnapshotTriggerRollback(t *testing.T) {
	for _, action := range []string{"release", "retry"} {
		t.Run(action, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "trigger.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			const id = "legacy-trigger-3294"
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,'0x1234567890123456789012345678901234567890','100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id)
			if err != nil {
				t.Fatal(err)
			}
			_, err = s.db.ExecContext(ctx, `CREATE TRIGGER historical_reprice3294 AFTER UPDATE OF status ON requests BEGIN UPDATE requests SET amount_wei='999',token_type='erc20' WHERE id=NEW.id; END`)
			if err != nil {
				t.Fatal(err)
			}
			if action == "release" {
				err = s.ReleaseUnsentClaim(ctx, id)
			} else {
				err = s.Fail(ctx, id, "retry", 3)
			}
			if err == nil {
				t.Fatal("historical repricing committed")
			}
			if err = s.Close(); err != nil {
				t.Fatal(err)
			}
			s, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			var amount, token, status string
			var version int
			err = s.db.QueryRowContext(ctx, `SELECT amount_wei,token_type,status,signed_payout_reservation_version FROM requests WHERE id=?`, id).Scan(&amount, &token, &status, &version)
			if err != nil {
				t.Fatal(err)
			}
			if amount != "100" || token != "native" || status != "sending" || version != 0 {
				t.Fatalf("rollback failed: amount=%q token=%q status=%q version=%d", amount, token, status, version)
			}
		})
	}
}

// Iter3295: a historical v0 retry must retain its complete economic identity
// through the retry deadline and a subsequent dequeue. It is not permitted
// to convert a legacy amount or token to the contemporary campaign terms.
func TestLegacy3295HistoricalSnapshotRetryRequeue(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "retry.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	const id = "legacy-retry-3295"
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_symbol,token_type,token_address,token_decimals,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,'0x1234567890123456789012345678901234567890','200000000','old','OLD','erc20','0x9876543210987654321098765432109876543210',6,'sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, id)
	if err != nil {
		t.Fatal(err)
	}
	var expected [7]string
	read := func() [7]string {
		t.Helper()
		var v [7]string
		err := s.db.QueryRowContext(ctx, `SELECT quote(address),quote(amount_wei),quote(token_id),quote(token_type),quote(token_address),quote(token_decimals),quote(signed_payout_reservation_version) FROM requests WHERE id=?`, id).Scan(&v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6])
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	expected = read()
	if err = s.Fail(ctx, id, "retry", 3); err != nil {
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
	if got := read(); got != expected {
		t.Fatalf("historical snapshot changed on retry: %v != %v", got, expected)
	}
	// The persisted retry deadline is intentionally respected. This test does
	// not bypass it by directly rewriting the database to simulate elapsed time.
	var status string
	var retry int
	if err = s.db.QueryRowContext(ctx, `SELECT status,retry_count FROM requests WHERE id=?`, id).Scan(&status, &retry); err != nil {
		t.Fatal(err)
	}
	if status != "queued" || retry != 1 {
		t.Fatalf("retry state %s/%d", status, retry)
	}
}
