package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"net"

	"scavium-netgen/cmd/scavium-faucet/internal/abuse"
)

// blocklistLegacyIPKeys5895 locates historical IP entries which were stored
// before IP-address normalization. For ordinary canonical lookups the indexed
// lookup remains the fast path. Only an IP lookup miss needs this compatibility
// search; historical entries are deliberately not silently rewritten.
// Legacy valid IPv6 forms (including IPv4-mapped IPv6) contain a colon.
// Iter5938: the dedicated partial index prevents IPv4-only blocklists from
// forcing O(all IP rows) scans on each canonical IPv6 lookup miss.
type blocklistQueryer5895 interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func blocklistLegacyIPKeys5895(ctx context.Context, q blocklistQueryer5895, canonical string) ([]string, error) {
	if net.ParseIP(canonical) == nil {
		return nil, nil
	}
	rows, err := q.QueryContext(ctx, `SELECT key_value FROM admin_blocklist INDEXED BY idx_admin_blocklist_legacy_ipv6_5938 WHERE key_type = 'ip' AND instr(key_value, ':') > 0`)
	if err != nil {
		return nil, fmt.Errorf("inspect legacy IP blocklist: %w", err)
	}
	defer rows.Close()
	keys := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		if key != canonical && abuse.CanonicalizeBlocklistValue(abuse.KeyTypeIP, key) == canonical {
			keys = append(keys, key)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}

// removeBlocklistLegacyIPAliases5895 is called inside the same transaction
// as the ordinary removal, including audited and keyed administrative paths.
func removeBlocklistLegacyIPAliases5895(ctx context.Context, tx *sql.Tx, kt abuse.KeyType, canonical string) error {
	if kt != abuse.KeyTypeIP {
		return nil
	}
	keys, err := blocklistLegacyIPKeys5895(ctx, tx, canonical)
	if err != nil {
		return err
	}
	for _, key := range keys {
		if _, err := tx.ExecContext(ctx, `DELETE FROM admin_blocklist WHERE key_type='ip' AND key_value=?`, key); err != nil {
			return err
		}
	}
	return nil
}
