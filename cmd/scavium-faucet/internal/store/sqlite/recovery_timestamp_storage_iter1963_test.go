package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
	"time"
)

// Iter1963: Go's SQLite driver can coerce BLOB to string on Scan. Recovery
// must check the original SQLite storage class before trusting the timestamp.
func TestStuckSending1963RejectsTimestampBlobOutsidePage(t *testing.T) {
	for _, column := range []string{"created_at", "updated_at"} {
		t.Run(column, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			for _, id := range []string{"a-valid", "z-corrupt"} {
				_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,status,created_at,updated_at) VALUES(?,?,'1','sending','2026-01-01T00:00:00Z','2026-01-02T00:00:00Z')`, id, common.HexToAddress("0x1234").Hex())
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err := s.db.ExecContext(ctx, `UPDATE requests SET `+column+`=CAST(`+column+` AS BLOB) WHERE id='z-corrupt'`)
			if err != nil {
				t.Fatal(err)
			}
			claims, err := s.ListStuckSending(ctx, time.Hour, 1)
			if err == nil || !strings.Contains(err.Error(), "invalid SQLite storage types") || claims != nil {
				t.Fatalf("accepted BLOB timestamp: claims=%v err=%v", claims, err)
			}
		})
	}
}
