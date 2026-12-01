package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
)

// verifyRecoveryDatabase5279 checks the on-disk database and minimally required
// Faucet schema BEFORE sqlite.Open can run migrations. Do not treat arbitrary
// existing SQLite files as recoverable Faucet databases.
func verifyRecoveryDatabase5279(ctx context.Context, path string) error {
	for dir := filepath.Dir(path); dir != "/"; dir = filepath.Dir(dir) {
		info, err := os.Lstat(dir)
		if err != nil {
			return fmt.Errorf("recovery parent directory: %w", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("recovery parent directory is symbolic link: %s", dir)
		}
		if !info.IsDir() {
			return fmt.Errorf("recovery parent path is not a directory: %s", dir)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("recovery database inspect: %w", err)
	}
	defer f.Close()
	header := make([]byte, 16)
	if _, err = io.ReadFull(f, header); err != nil {
		return fmt.Errorf("recovery database header: %w", err)
	}
	if string(header) != "SQLite format 3\x00" {
		return errors.New("recovery requires an existing SQLite database, not an arbitrary file")
	}
	// The read-only probe must not run schema migrations. SQLite will refuse
	// databases with an incompatible layout before any writable open occurs.
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() + "?mode=ro"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("recovery schema probe: %w", err)
	}
	defer db.Close()
	for _, table := range []string{"requests", "signed_transaction_attempts"} {
		var name string
		err = db.QueryRowContext(ctx, "SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("recovery schema missing required table %s (refusing migrations)", table)
		}
		if err != nil {
			return fmt.Errorf("recovery schema probe %s: %w", table, err)
		}
	}
	// Iter5281: homonymous tables are insufficient. Verify the journal and
	// request columns used by fenced recovery before writable migrations.
	for _, spec := range []struct {
		table, pragma string
		columns       []string
	}{
		{"requests", "PRAGMA table_info(requests)", []string{"id", "status", "address", "amount_wei"}},
		{"signed_transaction_attempts", "PRAGMA table_info(signed_transaction_attempts)", []string{"claim_id", "tx_hash", "signed_tx", "nonce", "sender_address", "chain_id", "prepared_at", "resolved_at"}},
	} {
		rows, err := db.QueryContext(ctx, spec.pragma)
		if err != nil {
			return fmt.Errorf("recovery schema columns %s: %w", spec.table, err)
		}
		found := map[string]bool{}
		for rows.Next() {
			var index, nonnull, pk int
			var name, typ string
			var defaultValue sql.NullString
			if err := rows.Scan(&index, &name, &typ, &nonnull, &defaultValue, &pk); err != nil {
				rows.Close()
				return fmt.Errorf("recovery schema columns %s: %w", spec.table, err)
			}
			found[name] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("recovery schema columns %s: %w", spec.table, err)
		}
		if err := rows.Close(); err != nil {
			return err
		}
		for _, required := range spec.columns {
			if !found[required] {
				return fmt.Errorf("recovery schema %s missing required column %s (refusing migrations)", spec.table, required)
			}
		}
	}
	return nil
}
