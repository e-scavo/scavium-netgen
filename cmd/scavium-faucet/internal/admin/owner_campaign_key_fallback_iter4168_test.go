package admin

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestOwnerCampaign4168MemoryRejectsKeyedCreateWithoutWriting(t *testing.T) {
	svc := NewInMemoryAdminService()
	req := CampaignRequest{ID: "campaign4168", Name: "campaign", TokenID: "token4168", Scope: "public", Enabled: true, RequestKey: "key4168"}
	_, err := svc.CreateOwnerCampaign(context.Background(), common.HexToAddress("0x1111111111111111111111111111111111111111"), req, "owner")
	if !errors.Is(err, ErrAtomicAuditRequired) {
		t.Fatalf("key silently ignored: %v", err)
	}
}
