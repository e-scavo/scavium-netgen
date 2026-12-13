package sqlite

import (
	"context"
	"path/filepath"
	"testing"
)

// A reader with a separate SQLite handle must see exactly the immutable
// original ERC20 identity; repairs cannot be inferred from mutable catalogs.
func TestHistorical5528AssetIdentityAcrossConnectionsAndRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "asset-crosshandle.db")
	writer, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	const tokenID = "historical-asset-5528"
	const contract = "0x1111111111111111111111111111111111111111"
	if _, err := writer.db.ExecContext(ctx, `INSERT INTO requests(id,address,amount_wei,token_id,token_type,token_address,token_decimals,status,created_at,updated_at) VALUES(?, '0x1234567890123456789012345678901234567890','123','asset','erc20',?,18,'queued','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, tokenID, contract); err != nil {
		t.Fatal(err)
	}
	reader, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	check := func(wantInvalid bool) {
		t.Helper()
		ev, err := reader.InspectHistoricalPolicyEvidence3297(ctx, tokenID)
		if wantInvalid {
			if err == nil {
				t.Fatalf("corrupt historical ERC20 evidence accepted: %+v", ev)
			}
			return
		}
		if err != nil || ev.TokenType != "erc20" || ev.TokenAddress != contract || ev.PolicyProvenanceAvailable {
			t.Fatalf("economic evidence: %+v %v", ev, err)
		}
	}
	check(false)
	for _, tc := range []struct {
		col    string
		bad    any
		repair any
	}{
		{"token_address", "", contract},
		{"token_address", "0x0000000000000000000000000000000000000000", contract},
		{"token_decimals", -1, 18},
		{"token_decimals", 256, 18},
	} {
		if _, err := writer.db.ExecContext(ctx, `UPDATE requests SET `+tc.col+`=? WHERE id=?`, tc.bad, tokenID); err != nil {
			t.Fatal(err)
		}
		check(true)
		if _, err := writer.db.ExecContext(ctx, `UPDATE requests SET `+tc.col+`=? WHERE id=?`, tc.repair, tokenID); err != nil {
			t.Fatal(err)
		}
		check(false)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	reader, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	check(false)
}
