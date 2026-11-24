package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

// Iter2284: immutable, typed, lossless witness of all historical transaction
// rows. No SQL quote() because TEXT with embedded NUL is truncated by quote().
func snapshotAckTransactions2284(ctx context.Context, tx *sql.Tx) (map[string][16]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT
hex(CAST(id AS BLOB))||':'||typeof(id),
hex(CAST(request_id AS BLOB))||':'||typeof(request_id),
hex(CAST(tx_hash AS BLOB))||':'||typeof(tx_hash),
hex(CAST(from_address AS BLOB))||':'||typeof(from_address),
hex(CAST(to_address AS BLOB))||':'||typeof(to_address),
hex(CAST(value_wei AS BLOB))||':'||typeof(value_wei),
hex(CAST(status AS BLOB))||':'||typeof(status),
hex(CAST(block_number AS BLOB))||':'||typeof(block_number),
hex(CAST(gas_used AS BLOB))||':'||typeof(gas_used),
hex(CAST(created_at AS BLOB))||':'||typeof(created_at),
hex(CAST(updated_at AS BLOB))||':'||typeof(updated_at),
hex(CAST(token_id AS BLOB))||':'||typeof(token_id),
hex(CAST(token_symbol AS BLOB))||':'||typeof(token_symbol),
hex(CAST(token_type AS BLOB))||':'||typeof(token_type),
hex(CAST(token_address AS BLOB))||':'||typeof(token_address),
hex(CAST(token_decimals AS BLOB))||':'||typeof(token_decimals)
FROM transactions ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][16]string)
	for rows.Next() {
		var v [16]string
		if err := rows.Scan(&v[0], &v[1], &v[2], &v[3], &v[4], &v[5], &v[6], &v[7], &v[8], &v[9], &v[10], &v[11], &v[12], &v[13], &v[14], &v[15]); err != nil {
			return nil, err
		}
		if _, ok := out[v[0]]; ok {
			return nil, errors.New("duplicate typed transaction identity")
		}
		out[v[0]] = v
	}
	return out, rows.Err()
}
func equalAckTransactions2284(a, b map[string][16]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || v != w {
			return false
		}
	}
	return true
}
