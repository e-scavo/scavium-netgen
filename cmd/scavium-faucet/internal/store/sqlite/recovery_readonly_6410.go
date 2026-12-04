package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
)

// OpenBroadcastRecoveryReadOnly6410 opens an EXISTING SQLite file strictly for
// operator inspection. Unlike Open it never changes journal mode, applies migrations,
// or obtains any broadcast/sender lock. It is not a recovery authorization.
func OpenBroadcastRecoveryReadOnly6410(ctx context.Context, path string) (*Store, error) {
	if ctx == nil {
		return nil, errors.New("recovery inspection requires context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if path == "" {
		return nil, errors.New("recovery inspection requires database file")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve recovery database: %w", err)
	}
	stat, err := os.Stat(abs)
	if err != nil {
		return nil, fmt.Errorf("stat existing recovery database: %w", err)
	}
	if !stat.Mode().IsRegular() {
		return nil, errors.New("recovery inspection requires regular database file")
	}
	escaped := (&url.URL{Path: abs}).EscapedPath()
	db, err := sql.Open("sqlite", "file:"+escaped+"?mode=ro&_pragma=query_only(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open read-only recovery database: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("read-only recovery database: %w", err)
	}
	return New(db), nil
}
