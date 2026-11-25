package sqlite

import (
	"context"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"math/big"
	"strings"
	"testing"
)

func TestPrepareSigned2581BindsVersionedReservation(t *testing.T) {
	for _, tc := range []struct {
		name, kind string
		erc20      bool
	}{
		{"native", "native", false}, {"erc20", "erc20", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTempStore(t)
			defer s.Close()
			ctx := context.Background()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			sender := crypto.PubkeyToAddress(key.PublicKey)
			recipient := common.HexToAddress("0x1234567890123456789012345678901234567890")
			contract := common.HexToAddress("0x9876543210987654321098765432109876543210")
			_, err = s.db.ExecContext(ctx, `INSERT INTO requests (id,address,token_id,token_type,token_address,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES ('claim-2581',?,?,?,?,?,'sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, recipient.Hex(), "catalog-2581", tc.kind, contract.Hex(), "123")
			if err != nil {
				t.Fatal(err)
			}
			for _, invalid := range []bool{true, false} {
				to := recipient
				value := big.NewInt(123)
				var data []byte
				if tc.erc20 {
					to = contract
					value = big.NewInt(0)
					data = make([]byte, 68)
					copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
					copy(data[16:36], recipient.Bytes())
					big.NewInt(123).FillBytes(data[36:68])
				}
				if invalid {
					if tc.erc20 {
						data[67] = 124
					} else {
						value = big.NewInt(124)
					}
				}
				unsigned := types.NewTx(&types.LegacyTx{Nonce: 17, GasPrice: big.NewInt(2), Gas: 100000, To: &to, Value: value, Data: data})
				signed, e := types.SignTx(unsigned, types.LatestSignerForChainID(big.NewInt(31337)), key)
				if e != nil {
					t.Fatal(e)
				}
				raw, e := signed.MarshalBinary()
				if e != nil {
					t.Fatal(e)
				}
				e = s.PrepareSignedTransaction(ctx, "claim-2581", signed.Hash(), raw, 17, sender, 31337)
				if invalid {
					if e == nil || !strings.Contains(e.Error(), "contradicts versioned claim reservation") {
						t.Fatalf("expected semantic rejection, got %v", e)
					}
					var n int
					if e = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM signed_transaction_attempts`).Scan(&n); e != nil || n != 0 {
						t.Fatalf("journal after reject: %d %v", n, e)
					}
				} else if e != nil {
					t.Fatalf("valid reserved payout rejected: %v", e)
				}
			}
		})
	}
}

// A migration never upgrades historical claims based on token_id alone; new
// claims created by the store carry the version explicitly. Downgrade is not
// an authorized escape hatch after a reservation has been created.
func TestReservationVersion2581LegacyAndNew(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	ctx := context.Background()
	recipient := common.HexToAddress("0x1234567890123456789012345678901234567890")
	_, err := s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_type,amount_wei,status,created_at,updated_at) VALUES('legacy-2581',?,'catalog','native','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if err := s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id='legacy-2581'`).Scan(&version); err != nil || version != 0 {
		t.Fatalf("legacy version: %d %v", version, err)
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO requests(id,address,token_id,token_type,amount_wei,status,created_at,updated_at,signed_payout_reservation_version) VALUES('new-2581',?,'catalog','native','1','sending','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z',1)`, recipient.Hex())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.db.QueryRowContext(ctx, `SELECT signed_payout_reservation_version FROM requests WHERE id='new-2581'`).Scan(&version); err != nil || version != 1 {
		t.Fatalf("new version: %d %v", version, err)
	}
}

func TestReservationVersion2581StoreInsertIsVersioned(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	claim := testClaim("versioned-2581")
	claim.ID = "versioned-2581"
	if _, err := s.CreateClaim(context.Background(), claim); err != nil {
		t.Fatal(err)
	}
	var version int
	if err := s.db.QueryRowContext(context.Background(), `SELECT signed_payout_reservation_version FROM requests WHERE id=?`, claim.ID).Scan(&version); err != nil || version != 1 {
		t.Fatalf("store-created claim version: %d %v", version, err)
	}
}
