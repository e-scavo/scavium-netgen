package faucet

import (
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
)

func TestWallet5534ChallengeGeneratorRejectsZeroAddress(t *testing.T) {
	if challenge, err := newWalletChallenge(common.Address{}, time.Now()); err == nil {
		t.Fatalf("zero-address challenge generated: %+v", challenge)
	}
	good := common.HexToAddress("0x1111111111111111111111111111111111111111")
	if challenge, err := newWalletChallenge(good, time.Now()); err != nil || challenge.Address != good {
		t.Fatalf("valid challenge rejected: %+v %v", challenge, err)
	}
}
