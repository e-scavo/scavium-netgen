package sqlite

import (
	"context"
	"errors"
	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"
)

func TestCampaign4564AccountingAndAllowlistRequireLiveContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	addr := common.HexToAddress("0x0000000000000000000000000000000000004564")
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for _, run := range []func() error{
		func() error {
			return s.AddCampaignAllowlistEntry(canceled, domain.CampaignAllowlistEntry{CampaignID: "campaign4564", Address: addr})
		},
		func() error { _, err := s.IsAddressAllowlisted(canceled, "campaign4564", addr); return err },
		func() error { return s.RemoveCampaignAllowlistEntry(canceled, "campaign4564", addr) },
		func() error { _, err := s.CampaignUsage(canceled, "campaign4564", nil); return err },
	} {
		if err := run(); !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation: %v", err)
		}
	}
	for i, run := range []func() error{
		func() error {
			return s.AddCampaignAllowlistEntry(nil, domain.CampaignAllowlistEntry{CampaignID: "campaign4564", Address: addr})
		},
		func() error { _, err := s.IsAddressAllowlisted(nil, "campaign4564", addr); return err },
		func() error { return s.RemoveCampaignAllowlistEntry(nil, "campaign4564", addr) },
		func() error { _, err := s.CampaignUsage(nil, "campaign4564", nil); return err },
		func() error {
			var missing *Store
			_, err := missing.CampaignUsage(context.Background(), "campaign4564", nil)
			return err
		},
		func() error {
			_, err := s.DailyClaimAmountWeiForToken(nil, "token4564", time.Now().Add(-time.Hour), time.Now(), nil)
			return err
		},
	} {
		if err := run(); err == nil {
			t.Fatalf("missing context/store accepted case %d", i)
		}
	}
}
