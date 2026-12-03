package walletproof

import (
	"encoding/hex"
	"errors"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var ErrInvalidSignature = errors.New("invalid canonical wallet signature")

// RecoverPersonalSigner returns the Ethereum personal_sign address, requiring
// the same canonical low-S encoding at read-only preflight and SQLite commit.
// v=0/1 and legacy v=27/28 are accepted, as are 0x-prefixed signatures.
// The recovered signer must still be compared with the authorized address.
func RecoverPersonalSigner(message, signature string) (common.Address, error) {
	raw, err := hex.DecodeString(strings.TrimPrefix(strings.TrimSpace(signature), "0x"))
	if err != nil || len(raw) != 65 {
		return common.Address{}, ErrInvalidSignature
	}
	if raw[64] >= 27 {
		raw[64] -= 27
	}
	if raw[64] > 1 || !crypto.ValidateSignatureValues(raw[64], new(big.Int).SetBytes(raw[:32]), new(big.Int).SetBytes(raw[32:64]), true) {
		return common.Address{}, ErrInvalidSignature
	}
	public, err := crypto.SigToPub(accounts.TextHash([]byte(message)), raw)
	if err != nil || public == nil {
		return common.Address{}, ErrInvalidSignature
	}
	return crypto.PubkeyToAddress(*public), nil
}
