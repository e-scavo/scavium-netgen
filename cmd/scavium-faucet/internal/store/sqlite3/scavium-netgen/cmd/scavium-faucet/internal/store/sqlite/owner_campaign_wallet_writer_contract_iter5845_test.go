package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// A valid owner proof must authorize exactly one completed owner-campaign
// writer on its originating SQLite transaction. A callback that silently
// skips, ignores a writer failure, or runs two writers must not burn the proof.
func TestIter5845WalletAtomicRequiresExactlyOneSuccessfulOwnerWriter(t *testing.T) {
	ctx := context.Background()
	s, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "contract5845.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	token := domain.FaucetTokenCatalogEntry{
		ID: "token5845", Symbol: "W", Name: "Wallet", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005845"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	}
	if _, err := s.CreateFaucetToken(ctx, token); err != nil {
		t.Fatal(err)
	}
	create := func(c context.Context, id string) error {
		_, e := s.CreateOwnerCampaignWithAudit(c, owner, domain.Campaign{
			ID: id, Name: id, TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true,
		}, owner.Hex())
		return e
	}
	seq := 0
	sign := func() (string, string) {
		t.Helper()
		seq++
		id := "challenge-5845-" + string(rune('a'+seq))
		now := time.Now().UTC()
		ch := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "Signed 5845 " + id,
			CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, ch); err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(sig)
	}
	cases := []struct {
		name      string
		attempted []string
		mutate    func(context.Context) error
	}{
		{"empty_callback", nil, func(context.Context) error { return nil }},
		{"two_successful_writers", []string{"a5845", "b5845"}, func(c context.Context) error {
			if err := create(c, "a5845"); err != nil {
				return err
			}
			return create(c, "b5845")
		}},
		{"swallowed_duplicate_error", []string{"dup5845"}, func(c context.Context) error {
			if err := create(c, "dup5845"); err != nil {
				return err
			}
			if err := create(c, "dup5845"); err == nil {
				t.Fatal("expected duplicate campaign to fail")
			}
			return nil // an adapter can accidentally lose the second failure
		}},
		{"swallowed_first_error", []string{"existing5845"}, func(c context.Context) error {
			if err := create(c, "existing5845"); err == nil {
				t.Fatal("expected duplicate campaign to fail")
			}
			return nil // the only writer did not complete successfully
		}},
	}
	if err := create(ctx, "existing5845"); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id, sig := sign()
			err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, tc.mutate)
			if err == nil {
				t.Fatal("invalid wallet mutation callback committed")
			}
			if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err != nil {
				t.Fatalf("rejected callback consumed signed proof: %v", err)
			}
			for _, campaignID := range tc.attempted {
				got, err := s.GetCampaign(ctx, campaignID)
				if campaignID == "existing5845" {
					if err != nil || got.Name != campaignID {
						t.Fatalf("existing campaign changed: %+v %v", got, err)
					}
				} else if err == nil {
					t.Fatalf("rejected callback persisted campaign %s", campaignID)
				}
			}
			// Exactly one authorized writer must succeed using the SAME proof.
			recovered := "recovered5845" + tc.name
			if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(txCtx context.Context) error {
				return create(txCtx, recovered)
			}); err != nil {
				t.Fatalf("valid retry after rejection: %v", err)
			}
			if _, err := s.GetCampaign(ctx, recovered); err != nil {
				t.Fatal(err)
			}
			if _, err := s.GetWalletChallenge(ctx, id, owner, time.Now()); err == nil {
				t.Fatal("accepted callback did not consume signed proof")
			}
			if err := s.RunOwnerCampaignWalletMutation(ctx, owner, id, sig, func(context.Context) error { return nil }); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("consumed proof replay: %v", err)
			}
		})
	}
	for _, id := range []string{"a5845", "b5845", "dup5845"} {
		var n int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM admin_audit_logs WHERE target=?`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("failed callback leaked %d audits for %s", n, id)
		}
	}
}
