package sqlite

import (
	"context"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

// The caseless claim lookup is performed on every approval and status read.
// A full table/index scan would regress the existing address index on large
// histories, so the migration must provide a matching indexed predicate.
func TestIter5696AddressCaseInsensitiveQueryUsesIndex(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	addr := common.HexToAddress("0xabcdefabcdefabcdefabcdefabcdefabcdefabcd")
	for _, query := range []string{
		`EXPLAIN QUERY PLAN SELECT id FROM requests WHERE address = ? COLLATE NOCASE`,
		`EXPLAIN QUERY PLAN SELECT id FROM requests WHERE address = ? COLLATE NOCASE AND token_id = 'native'`,
	} {
		rows, err := s.db.QueryContext(context.Background(), query, addr.Hex())
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for rows.Next() {
			var id, parent, notused int
			var detail string
			if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
				rows.Close()
				t.Fatal(err)
			}
			if strings.Contains(detail, "SEARCH requests") && strings.Contains(detail, "idx_requests_address_nocase_5696") {
				found = true
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		rows.Close()
		if !found {
			t.Fatalf("non-indexed address predicate: %s", query)
		}
	}
}
