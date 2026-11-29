package admin

import (
	"context"
	"errors"
	"testing"
)

func TestAdmin4003ClaimReadCancellationAtReturnBoundary(t *testing.T) {
	s := NewInMemoryAdminService()
	for _, tc := range []struct {
		name string
		read func(context.Context) error
	}{
		{"list_empty", func(ctx context.Context) error {
			rows, err := s.ListClaims(ctx, 10, 100)
			if rows != nil {
				t.Fatalf("unexpected rows: %v", rows)
			}
			return err
		}},
		{"list_page", func(ctx context.Context) error {
			rows, err := s.ListClaims(ctx, 10, 0)
			if rows != nil {
				t.Fatalf("unexpected rows: %v", rows)
			}
			return err
		}},
		{"blocklist", func(ctx context.Context) error {
			rows, err := s.BlocklistList(ctx)
			if rows != nil {
				t.Fatalf("unexpected rows: %v", rows)
			}
			return err
		}},
		{"get_missing", func(ctx context.Context) error {
			_, ok, err := s.GetClaim(ctx, "missing")
			if ok {
				t.Fatal("unexpected claim")
			}
			return err
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := &cancelOnNthErr3987{Context: context.Background(), threshold: 2}
			if err := tc.read(ctx); !errors.Is(err, context.Canceled) {
				t.Fatalf("err=%v, checks=%d", err, ctx.count.Load())
			}
		})
	}
}
