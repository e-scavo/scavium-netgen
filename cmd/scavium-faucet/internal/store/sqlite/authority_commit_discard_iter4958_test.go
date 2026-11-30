package sqlite

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
)

// Iter4958: exercise the failure path that cannot be reliably produced with
// SQLite triggers: both COMMIT and its connection-pinned ROLLBACK fail.
// A poisoned connection must be evicted rather than returned to the pool.
type commitFailureConnector4958 struct {
	opened        atomic.Int32
	rollbackFails bool
}

func (c *commitFailureConnector4958) Connect(context.Context) (driver.Conn, error) {
	c.opened.Add(1)
	return &commitFailureConn4958{rollbackFails: c.rollbackFails}, nil
}
func (*commitFailureConnector4958) Driver() driver.Driver { return commitFailureDriver4958{} }

type commitFailureDriver4958 struct{}

func (commitFailureDriver4958) Open(string) (driver.Conn, error) {
	return nil, errors.New("use connector")
}

type commitFailureConn4958 struct{ rollbackFails bool }

func (*commitFailureConn4958) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("not supported")
}
func (*commitFailureConn4958) Close() error              { return nil }
func (*commitFailureConn4958) Begin() (driver.Tx, error) { return commitFailureTx4958{}, nil }
func (c *commitFailureConn4958) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	if query != "ROLLBACK" {
		return nil, errors.New("unexpected SQL")
	}
	if c.rollbackFails {
		return nil, errors.New("injected rollback failure")
	}
	return driver.RowsAffected(0), nil
}

type commitFailureTx4958 struct{}

func (commitFailureTx4958) Commit() error   { return errors.New("injected commit failure") }
func (commitFailureTx4958) Rollback() error { return nil }

func TestAuthority4958CommitRollbackFailureDiscardsConnection(t *testing.T) {
	for _, tc := range []struct {
		name          string
		rollbackFails bool
		wantDiscard   bool
	}{
		{"rollback_success", false, false}, {"rollback_failure", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			connector := &commitFailureConnector4958{rollbackFails: tc.rollbackFails}
			db := sql.OpenDB(connector)
			defer db.Close()
			db.SetMaxIdleConns(1)
			conn, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			tx, err := conn.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			err = commitVerifiedActivation4941(conn, tx)
			if err == nil || !strings.Contains(err.Error(), "injected commit failure") {
				t.Fatalf("unexpected commit result: %v", err)
			}
			if tc.rollbackFails && (!strings.Contains(err.Error(), "injected rollback failure") || !strings.Contains(err.Error(), "connection discarded")) {
				t.Fatalf("rollback failure not reported: %v", err)
			}
			_ = conn.Close()
			next, err := db.Conn(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			_ = next.Close()
			want := int32(1)
			if tc.wantDiscard {
				want = 2
			}
			if got := connector.opened.Load(); got != want {
				t.Fatalf("connections opened=%d, want %d (discard=%v)", got, want, tc.wantDiscard)
			}
		})
	}
}
