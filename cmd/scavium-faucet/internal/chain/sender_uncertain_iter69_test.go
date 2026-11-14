package chain

import (
	"errors"
	"fmt"
	"github.com/ethereum/go-ethereum/common"
	"strings"
	"testing"
)

func TestBroadcastUncertainErrorWrapsCauseAndHash(t *testing.T) {
	cause := errors.New("rpc timeout")
	hash := common.HexToHash("0x1234")
	err := fmt.Errorf("outer: %w", &BroadcastUncertainError{Hash: hash, Cause: cause})
	if !IsBroadcastUncertain(err) || !errors.Is(err, cause) {
		t.Fatalf("lost uncertainty or cause: %v", err)
	}
	if IsBroadcastUncertain(errors.New("insufficient balance")) {
		t.Fatal("preflight failure must not be uncertain")
	}
	if !strings.Contains(err.Error(), hash.Hex()) {
		t.Fatalf("missing transaction hash: %v", err)
	}
}
