package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"testing"
)

// Iter1837: SQL REAL fractional sorting collapses adjacent nanoseconds and
// incorrectly slices paginated history before Go can decode timestamps.
func TestClaimPagination1837AdjacentNanoseconds(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := common.HexToAddress("0x1234")
	cases := []struct{ id, created string }{
		{"a_late1837", "2026-11-22T10:00:00.123456790Z"},
		{"z_early1837", "2026-11-22T11:00:00.123456788+01:00"},
		{"m_middle1837", "2026-11-22T10:00:00.123456789Z"},
	}
	for _, c := range cases {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','queued',?,?)`, c.id, addr.Hex(), c.created, c.created); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		name string
		run  func() ([]string, error)
	}{
		{"address", func() ([]string, error) {
			claims, err := s.ListClaimsByAddressPage(ctx, addr, 2, 0)
			if err != nil {
				return nil, err
			}
			ids := []string{}
			for _, c := range claims {
				ids = append(ids, c.ID)
			}
			return ids, nil
		}},
		{"admin", func() ([]string, error) {
			claims, err := s.ListAdminClaims(ctx, 2, 0)
			if err != nil {
				return nil, err
			}
			ids := []string{}
			for _, c := range claims {
				ids = append(ids, c.ID)
			}
			return ids, nil
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ids, err := test.run()
			if err != nil {
				t.Fatal(err)
			}
			if len(ids) != 2 || ids[0] != "a_late1837" || ids[1] != "m_middle1837" {
				t.Fatalf("wrong nanosecond page: %v", ids)
			}
		})
	}
}

// Iter1838: the admin queue is LIMIT-bounded; a REAL tie can hide the newest
// request when the identifier tie-breaker points in the opposite direction.
func TestAdminQueue1838NanosecondLimit(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	addr := common.HexToAddress("0x1234")
	for _, tc := range []struct{ id, stamp string }{
		{"z_older1838", "2026-11-22T11:00:00.123456788+01:00"},
		{"a_newer1838", "2026-11-22T10:00:00.123456789Z"},
	} {
		if _, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES (?,?,'1','queued',?,?)`, tc.id, addr.Hex(), tc.stamp, tc.stamp); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ListAdminQueueClaims(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "a_newer1838" {
		t.Fatalf("wrong bounded admin queue: %+v", got)
	}
}
