package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// Iter2884-2886: a historical v0 contract is durable economic evidence even
// before signing. An AFTER trigger must not upgrade it during an unsigned
// exit, nor downgrade a modern v1 contract, including after a physical reopen.
func TestLegacyUnsigned2884ReservationVersionImmutableAcrossExitAndRestart(t *testing.T) {
	for _, version := range []int{0, 1} {
		for _, action := range []string{"release", "retry", "terminal"} {
			t.Run(action+"/version"+string(rune('0'+version)), func(t *testing.T) {
				ctx := context.Background()
				path := filepath.Join(t.TempDir(), "reservation.db")
				s, err := openFreshDurableTestStore6569_6(t, path)
				if err != nil {
					t.Fatal(err)
				}
				const claim = "legacy-version-2884"
				_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?, '0x1234567890123456789012345678901234567890','100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, claim, version)
				if err != nil {
					t.Fatal(err)
				}
				target := "queued"
				if action == "terminal" {
					target = "failed"
				}
				changed := 1 - version
				_, err = s.db.ExecContext(ctx, `CREATE TRIGGER corrupt_contract2884 AFTER UPDATE OF status ON requests WHEN OLD.status='sending' AND NEW.status='`+target+`' BEGIN UPDATE requests SET signed_payout_reservation_version=`+string(rune('0'+changed))+` WHERE id=NEW.id; END`)
				if err != nil {
					t.Fatal(err)
				}
				switch action {
				case "release":
					err = s.ReleaseUnsentClaim(ctx, claim)
				case "retry":
					err = s.Fail(ctx, claim, "retry", 3)
				case "terminal":
					err = s.Fail(ctx, claim, "terminal", 1)
				}
				if err == nil {
					t.Fatal("accepted historical reservation version mutation")
				}
				if err = s.Close(); err != nil {
					t.Fatal(err)
				}
				s, err = Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				var status string
				var gotVersion, retries int
				if err = s.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version,retry_count FROM requests WHERE id=?`, claim).Scan(&status, &gotVersion, &retries); err != nil {
					t.Fatal(err)
				}
				if status != "sending" || gotVersion != version || retries != 0 {
					t.Fatalf("rollback after restart: status=%q version=%d retries=%d", status, gotVersion, retries)
				}
			})
		}
	}
}

func TestLegacyUnsigned2885VersionPreservedOnValidExit(t *testing.T) {
	for _, version := range []int{0, 1} {
		for _, action := range []string{"release", "retry", "terminal"} {
			t.Run(action+"/version"+string(rune('0'+version)), func(t *testing.T) {
				ctx := context.Background()
				s := openTempStore(t)
				defer s.Close()
				const claim = "legacy-valid-2885"
				if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,'0x1234567890123456789012345678901234567890','100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',?)`, claim, version); err != nil {
					t.Fatal(err)
				}
				var err error
				switch action {
				case "release":
					err = s.ReleaseUnsentClaim(ctx, claim)
				case "retry":
					err = s.Fail(ctx, claim, "retry", 3)
				case "terminal":
					err = s.Fail(ctx, claim, "terminal", 1)
				}
				if err != nil {
					t.Fatal(err)
				}
				var got int
				if err = s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&got); err != nil || got != version {
					t.Fatalf("version=%d err=%v", got, err)
				}
			})
		}
	}
}

// Iter2886: after a legitimate v0 unsigned release the same claim can be
// reserved again, while a terminal v0 failure cannot be reserved again.
// Neither path may silently migrate the historical contract version.
func TestLegacyUnsigned2886RestartRequeueAndTerminalLifecycle(t *testing.T) {
	for _, terminal := range []bool{false, true} {
		label := "requeue"
		if terminal {
			label = "terminal"
		}
		t.Run(label, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "lifecycle.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			const claim = "legacy-lifecycle-2886"
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_type,status,created_at,updated_at,signed_payout_reservation_version) VALUES(?,'0x1234567890123456789012345678901234567890','100','native','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',0)`, claim)
			if err != nil {
				t.Fatal(err)
			}
			if terminal {
				err = s.Fail(ctx, claim, "terminal", 1)
			} else {
				err = s.ReleaseUnsentClaim(ctx, claim)
			}
			if err != nil {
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
			var status string
			var version int
			if err = s.db.QueryRowContext(ctx, `SELECT status,signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&status, &version); err != nil {
				t.Fatal(err)
			}
			expected := "queued"
			if terminal {
				expected = "failed"
			}
			if status != expected || version != 0 {
				t.Fatalf("status=%s version=%d", status, version)
			}
			batch, err := s.DequeueBatch(ctx, 1)
			if err != nil {
				t.Fatal(err)
			}
			if terminal && len(batch) != 0 {
				t.Fatalf("terminal v0 claim re-reserved: %d", len(batch))
			}
			if !terminal && (len(batch) != 1 || batch[0].ID != claim) {
				t.Fatalf("released v0 claim not re-reserved: %+v", batch)
			}
			if err = s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim).Scan(&version); err != nil || version != 0 {
				t.Fatalf("re-reservation upgraded v0: %d %v", version, err)
			}
		})
	}
}
