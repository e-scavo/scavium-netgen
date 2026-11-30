package admin

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestKeyed4741TokenCreationRejectsInvalidReplayKey(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	req := TokenRequest{ID: "keyed4741", Symbol: "TST", Name: "Test", Type: "erc20", Address: "0x3333333333333333333333333333333333333333", Decimals: 18, AmountWei: "100", Enabled: true}
	for _, key := range []string{"", " \t ", strings.Repeat("a", 129)} {
		if _, err := s.CreateTokenWithKey(context.Background(), req, "actor", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("key=%q: %v", key, err)
		}
	}
}

func TestKeyed4742RegistrationDecisionRequiresActorAndKey(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	req := RegistrationReviewRequest{Status: "approved"}
	for _, actor := range []string{"", " \t "} {
		if _, err := s.ReviewTokenRegistrationWithAuditKey4306(context.Background(), "registration", req, actor, "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("actor=%q: %v", actor, err)
		}
	}
	for _, key := range []string{"", " \t ", strings.Repeat("a", 129)} {
		if _, err := s.ReviewTokenRegistrationWithAuditKey4306(context.Background(), "registration", req, "actor", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("key=%q: %v", key, err)
		}
	}
}

func TestKeyed4743OwnerDisablePreflight(t *testing.T) {
	s := NewSQLiteReadAdminService(nil)
	owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
	for _, id := range []string{"", " \t "} {
		if err := s.DisableOwnerCampaignKey(context.Background(), owner, id, "actor", "key"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("id=%q: %v", id, err)
		}
	}
	for _, key := range []string{"", " \t ", strings.Repeat("a", 129)} {
		if err := s.DisableOwnerCampaignKey(context.Background(), owner, "campaign", "actor", key); !errors.Is(err, ErrAtomicAuditRequired) {
			t.Fatalf("key=%q: %v", key, err)
		}
	}
}
