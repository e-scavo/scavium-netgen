package sqlite

import (
	"context"
	"testing"
	"time"
)

func TestFence1854RenewAfterWriterContention(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "renew-1854", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { time.Sleep(90 * time.Millisecond); _, e := conn.ExecContext(ctx, "ROLLBACK"); done <- e }()
	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	renewed, err := s.RenewReconciliationFence(wait, *token, 8*time.Second)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	if renewed.Generation != token.Generation || !renewed.ExpiresAt.After(token.ExpiresAt) {
		t.Fatalf("invalid renewal: old=%+v new=%+v", token, renewed)
	}
	if err = s.ReleaseReconciliationFence(ctx, *renewed); err != nil {
		t.Fatal(err)
	}
}

func TestFence1855ReleaseAfterWriterContention(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	token, err := s.AcquireReconciliationFence(ctx, "release-1855", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := s.db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { time.Sleep(90 * time.Millisecond); _, e := conn.ExecContext(ctx, "ROLLBACK"); done <- e }()
	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	err = s.ReleaseReconciliationFence(wait, *token)
	if e := <-done; e != nil {
		t.Fatal(e)
	}
	if err != nil {
		t.Fatal(err)
	}
	successor, err := s.AcquireReconciliationFence(ctx, "successor-1855", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if successor.Generation != token.Generation+1 {
		t.Fatalf("generation not advanced: %+v", successor)
	}
}

func TestFence1856RenewReleaseCancellationUnderContention(t *testing.T) {
	for _, operation := range []string{"renew", "release"} {
		t.Run(operation, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			token, err := s.AcquireReconciliationFence(ctx, "cancel-1856", 5*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			conn, err := s.db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
				t.Fatal(err)
			}
			wait, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
			defer cancel()
			if operation == "renew" {
				_, err = s.RenewReconciliationFence(wait, *token, 8*time.Second)
			} else {
				err = s.ReleaseReconciliationFence(wait, *token)
			}
			if err == nil {
				t.Fatal("cancelled operation unexpectedly succeeded")
			}
			if _, err = conn.ExecContext(ctx, "ROLLBACK"); err != nil {
				t.Fatal(err)
			}
			if err = s.ReleaseReconciliationFence(ctx, *token); err != nil {
				t.Fatalf("original authority lost: %v", err)
			}
		})
	}
}
