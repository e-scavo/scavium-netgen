package walletproof

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestIter5885RecoverPersonalSignerCanonicalParity(t *testing.T) {
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	addr := crypto.PubkeyToAddress(key.PublicKey)
	msg := "wallet proof canonical test"
	sig, err := crypto.Sign(accounts.TextHash([]byte(msg)), key)
	if err != nil {
		t.Fatal(err)
	}
	legacy := append([]byte(nil), sig...)
	legacy[64] += 27
	high := append([]byte(nil), sig...)
	new(big.Int).Sub(crypto.S256().Params().N, new(big.Int).SetBytes(high[32:64])).FillBytes(high[32:64])
	high[64] ^= 1
	for _, tc := range []struct {
		name, sig string
		valid     bool
	}{
		{"canonical", "0x" + common.Bytes2Hex(sig), true},
		{"legacy-v", common.Bytes2Hex(legacy), true},
		{"whitespace", "  0x" + common.Bytes2Hex(sig) + "  ", true},
		{"high-s", "0x" + common.Bytes2Hex(high), false},
		{"bad-hex", "0xyz", false},
		{"empty", "", false},
		{"truncated", "0x" + common.Bytes2Hex(sig[:64]), false},
		{"zero-r", "0x" + common.Bytes2Hex(append(make([]byte, 32), sig[32:]...)), false},
		{"bad-v", "0x" + common.Bytes2Hex(append(append([]byte(nil), sig[:64]...), 29)), false},
		{"oversize", strings.Repeat("a", 132), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RecoverPersonalSigner(msg, tc.sig)
			if tc.valid {
				if err != nil || got != addr {
					t.Fatalf("valid signature: address=%s err=%v", got, err)
				}
			} else if !errors.Is(err, ErrInvalidSignature) {
				t.Fatalf("invalid signature accepted: %s %v", got, err)
			}
		})
	}
}
