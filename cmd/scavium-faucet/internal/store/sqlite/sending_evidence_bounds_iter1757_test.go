package sqlite

import (
	"context"
	"math/big"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
)

func TestSending1757RejectsCorruptEvidenceAcrossMutations(t *testing.T) {
	tooLarge := new(big.Int).Lsh(big.NewInt(1), 256).String()
	cases := []struct{ name, column, expr string }{
		{"overflow", "amount_wei", "'" + tooLarge + "'"},
		{"negative-decimals", "token_decimals", "-1"},
		{"large-decimals", "token_decimals", "256"},
		{"blob-amount", "amount_wei", "CAST(x'31' AS BLOB)"},
		{"blob-retries", "retry_count", "CAST(x'31' AS BLOB)"},
		{"blob-decimals", "token_decimals", "CAST(x'31' AS BLOB)"},
	}
	for _, tc := range cases {
		for _, action := range []string{"release", "ack"} {
			t.Run(tc.name+"/"+action, func(t *testing.T) {
				s := openTempStore(t)
				defer s.Close()
				if _, err := s.CreateClaim(context.Background(), testClaim("claim1757")); err != nil {
					t.Fatal(err)
				}
				if _, err := s.DequeueBatch(context.Background(), 1); err != nil {
					t.Fatal(err)
				}
				if _, err := s.db.Exec("UPDATE requests SET " + tc.column + "=" + tc.expr + " WHERE id='claim1757'"); err != nil {
					t.Fatal(err)
				}
				var err error
				if action == "release" {
					err = s.ReleaseUnsentClaim(context.Background(), "claim1757")
				} else {
					err = s.Ack(context.Background(), "claim1757", domain.Transaction{})
				}
				if err == nil {
					t.Fatal("corrupt sending evidence accepted")
				}
				var status string
				if e := s.db.QueryRow("SELECT status FROM requests WHERE id='claim1757'").Scan(&status); e != nil {
					t.Fatal(e)
				}
				if status != "sending" {
					t.Fatalf("mutation committed despite corruption: %s", status)
				}
			})
		}
	}
}
