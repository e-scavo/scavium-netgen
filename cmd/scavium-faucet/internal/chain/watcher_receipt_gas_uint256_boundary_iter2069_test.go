package chain

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

// Iter2069: the uint256 upper bound is inclusive. The guard must reject
// impossible quantities without introducing a false rejection at 2^256-1.
func TestWatcher2069GasPriceUint256Boundary(t *testing.T) {
	max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 256), big.NewInt(1))
	overflow := new(big.Int).Add(new(big.Int).Set(max), big.NewInt(1))
	for _, field := range []string{"effective", "blob"} {
		for _, status := range []uint64{types.ReceiptStatusSuccessful, types.ReceiptStatusFailed} {
			for _, tc := range []struct {
				name    string
				value   *big.Int
				wantErr bool
			}{{"max", max, false}, {"overflow", overflow, true}} {
				t.Run(field+"/"+string(rune('0'+status))+"/"+tc.name, func(t *testing.T) {
					r := successReceipt(90, 21000)
					r.Status = status
					if field == "effective" {
						r.EffectiveGasPrice = new(big.Int).Set(tc.value)
					} else {
						r.BlobGasPrice = new(big.Int).Set(tc.value)
					}
					err := validateReceiptEvidence676(r, "c2069")
					if (err != nil) != tc.wantErr {
						t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
					}
				})
			}
		}
	}
}
