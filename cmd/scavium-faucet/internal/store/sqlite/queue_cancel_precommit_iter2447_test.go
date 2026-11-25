package sqlite

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Iter2447-2449: both sides of the unsent reservation transition retain
// recoverability when cancellation arrives after SQL and before commit.
func TestQueue2447CancelReleaseAndEnqueueRollback(t *testing.T) {
	for _, scenario := range []struct {
		name, initial, final string
		release              bool
	}{
		{"release", "sending", "queued", true},
		{"enqueue", "received", "queued", false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			id := "queue-cancel-2447-" + scenario.name
			now := formatTime(time.Now().UTC().Add(-time.Minute))
			_, err := s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, "0x0000000000000000000000000000000000001234", "1", scenario.initial, now, now)
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			reached := false
			callback := func() { reached = true; cancel() }
			if scenario.release {
				ctx = context.WithValue(ctx, releasePrecommitCheckpointKey2447{}, callback)
			} else {
				ctx = context.WithValue(ctx, enqueuePrecommitCheckpointKey2448{}, callback)
			}
			apply := func(ctx context.Context) error {
				if scenario.release {
					return s.ReleaseUnsentClaim(ctx, id)
				}
				return s.Enqueue(ctx, id)
			}
			err = apply(ctx)
			if !reached || !errors.Is(err, context.Canceled) {
				t.Fatalf("checkpoint=%v err=%v", reached, err)
			}
			var status string
			if err = s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != scenario.initial {
				t.Fatalf("partial transition: %s", status)
			}
			if err = apply(context.Background()); err != nil {
				t.Fatalf("successor: %v", err)
			}
			if err = s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
				t.Fatal(err)
			}
			if status != scenario.final {
				t.Fatalf("recovered status=%s want %s", status, scenario.final)
			}
		})
	}
}

// Iter2449: even a no-op replay of an already queued claim must not report
// success if its caller is canceled at the final transaction boundary.
func TestQueue2449CanceledIdempotentEnqueue(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	id := "queue-idempotent-2449"
	now := formatTime(time.Now().UTC().Add(-time.Minute))
	if _, err := s.db.Exec(`INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,?,?,?,?)`, id, "0x0000000000000000000000000000000000001234", "1", "queued", now, now); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reached := false
	ctx = context.WithValue(ctx, enqueuePrecommitCheckpointKey2448{}, func() { reached = true; cancel() })
	err := s.Enqueue(ctx, id)
	if !reached || !errors.Is(err, context.Canceled) {
		t.Fatalf("checkpoint=%v err=%v", reached, err)
	}
	if err := s.Enqueue(context.Background(), id); err != nil {
		t.Fatalf("successor replay: %v", err)
	}
	var status string
	if err := s.db.QueryRow(`SELECT status FROM requests WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "queued" {
		t.Fatalf("unexpected status %s", status)
	}
}
