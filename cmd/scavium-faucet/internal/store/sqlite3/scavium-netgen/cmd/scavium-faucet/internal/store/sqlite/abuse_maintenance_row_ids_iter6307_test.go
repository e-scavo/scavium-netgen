package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// The cursor starts after ID zero. An out-of-band inserted nonpositive ID
// would be invisible to preview, apply and postcheck unless preflight fails.
func TestMaintenance6307RejectsNonPositiveHistoricalIDs(t *testing.T) {
	for _, id := range []int64{0, -9} {
		t.Run(map[bool]string{true: "zero", false: "negative"}[id == 0], func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "nonpositive-id.db")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			_, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(id,kind,remote_ip,created_at) VALUES (?,'captcha_failed','2001:0DB8:0:0:0:0:0:0044','2026-01-01T00:00:00Z')`, id)
			if err != nil {
				t.Fatal(err)
			}
			// Supply a legitimate positive row so AUTOINCREMENT sequence metadata
			// is valid, isolating the previously unobserved nonpositive ID.
			_, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,remote_ip,created_at) VALUES ('captcha_failed','192.0.2.1','2026-01-01T00:00:00Z')`)
			if err != nil {
				t.Fatal(err)
			}
			if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err == nil {
				t.Fatalf("preflight certified unreachable ID %d", id)
			}
		})
	}
}

func TestMaintenance6307AllowsLegitimatePositiveIdentityAndDeletedHighWater(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "positive-only.db")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err = s.db.ExecContext(ctx, `INSERT INTO abuse_signals(kind,created_at) VALUES ('captcha_failed','2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.db.ExecContext(ctx, `DELETE FROM abuse_signals`); err != nil {
		t.Fatal(err)
	}
	if err = VerifyExistingAbuseIPMaintenanceContext(ctx, path); err != nil {
		t.Fatal(err)
	}
}
