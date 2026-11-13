package sqlite

import (
	"context"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestVerifiedActivationRejectsMissingTrustedReader(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	if err := s.RevalidateAndEnableToken(context.Background(), "unknown", "operator", nil, 1, 2, common.Hash{}); err == nil {
		t.Fatal("missing trusted reader accepted")
	}
	if err := s.RevalidateAndEnableCampaign(context.Background(), "unknown", "operator", nil, 1, 2, common.Hash{}); err == nil {
		t.Fatal("missing trusted reader accepted for campaign")
	}
}
