package admin

import (
	"context"
	"errors"
	"testing"
)

func TestToken4735ActorRequiredForMutations(t *testing.T) {
	ctx := context.Background()
	token := TokenRequest{ID: "actor4735", Symbol: "ACT", Name: "Actor", Type: "native", Decimals: 18, AmountWei: "1", Enabled: true}
	svc := NewInMemoryAdminService()
	if _, err := svc.CreateToken(ctx, token, " \t"); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("create empty actor: %v", err)
	}
	if _, err := svc.CreateToken(ctx, token, "operator"); err != nil {
		t.Fatal(err)
	}
	token.Name = "Changed"
	if _, err := svc.UpdateToken(ctx, token.ID, token, " "); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("update empty actor: %v", err)
	}
	if err := svc.DisableToken(ctx, token.ID, ""); !errors.Is(err, ErrInvalidCampaign) {
		t.Fatalf("disable empty actor: %v", err)
	}
	entries, err := svc.ListTokens(ctx, false, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "Actor" || !entries[0].Enabled {
		t.Fatalf("rejected mutations changed state: %+v", entries)
	}
}

func TestToken4736SQLiteFacadeRejectsMissingActorBeforeAdapter(t *testing.T) {
	ctx := context.Background()
	svc := NewSQLiteReadAdminService(nil)
	req := TokenRequest{ID: "actor4736", Symbol: "ACT", Name: "Actor", Type: "native", Decimals: 18, AmountWei: "1", Enabled: true}
	for _, actor := range []string{"", "  \t "} {
		if _, err := svc.CreateToken(ctx, req, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("create actor=%q: %v", actor, err)
		}
		if _, err := svc.CreateTokenWithKey(ctx, req, actor, "key4736"); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("keyed create actor=%q: %v", actor, err)
		}
		if _, err := svc.UpdateToken(ctx, req.ID, req, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("update actor=%q: %v", actor, err)
		}
		if err := svc.DisableToken(ctx, req.ID, actor); !errors.Is(err, ErrInvalidCampaign) {
			t.Fatalf("disable actor=%q: %v", actor, err)
		}
	}
}
