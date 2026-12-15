package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A Wallet transaction may not be lent across two SQLite Store instances.
// Without a store-bound context, the second Store silently executes its writes
// on the first Store's sql.Tx, even when it points at a different database.
func TestIter5837WalletMutationRejectsCrossStoreTransaction(t *testing.T) {
	ctx := context.Background()
	proof, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "proof.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer proof.Close()
	other, err := openFreshDurableTestStore6569_6(t, filepath.Join(t.TempDir(), "other.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	token := domain.FaucetTokenCatalogEntry{ID: "token5837", Symbol: "TS", Name: "Owner", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x0000000000000000000000000000000000005837"), Decimals: 18,
		AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true,
		OwnerAddress: owner, Source: "wallet_registration"}
	for _, s := range []*Store{proof, other} {
		if _, err := s.CreateFaucetToken(ctx, token); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "c5837", Name: "Original", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex()); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name      string
		mutate    func(context.Context, *Store) error
		inspectID string
	}{
		{"create", func(c context.Context, s *Store) error {
			_, e := s.CreateOwnerCampaignWithAudit(c, owner, domain.Campaign{ID: "added5837", Name: "Added", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex())
			return e
		}, "added5837"},
		{"update", func(c context.Context, s *Store) error {
			_, e := s.UpdateOwnerCampaignWithAudit(c, owner, domain.Campaign{ID: "c5837", Name: "Changed", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex())
			return e
		}, "c5837"},
		{"disable", func(c context.Context, s *Store) error {
			return s.DisableOwnerCampaignWithAudit(c, owner, "c5837", owner.Hex())
		}, "c5837"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Now().UTC()
			challenge := domain.WalletChallenge{ID: "challenge5837-" + tc.name, Address: owner, Nonce: "nonce-" + tc.name,
				Message: "Wallet proof for " + tc.name, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
			if _, err := proof.CreateWalletChallenge(ctx, challenge); err != nil {
				t.Fatal(err)
			}
			sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
			if err != nil {
				t.Fatal(err)
			}
			signature := "0x" + common.Bytes2Hex(sig)

			err = proof.RunOwnerCampaignWalletMutation(ctx, owner, challenge.ID, signature, func(txCtx context.Context) error {
				return tc.mutate(txCtx, other)
			})
			if !errors.Is(err, errOwnerCampaignWalletTransactionStoreMismatch5837) {
				t.Fatalf("other Store accepted Wallet transaction or gave wrong error: %v", err)
			}
			if _, err := proof.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err != nil {
				t.Fatalf("cross-store rejection consumed proof: %v", err)
			}
			for _, s := range []*Store{proof, other} {
				c, err := s.GetCampaign(ctx, tc.inspectID)
				if tc.name == "create" {
					if err == nil {
						t.Fatal("cross-store create persisted")
					}
				} else if err != nil || c.Name != "Original" || !c.Enabled {
					t.Fatalf("cross-store %s modified campaign: %+v %v", tc.name, c, err)
				}
			}
			// Same signed challenge can be used once after fixing the Store binding.
			if err := proof.RunOwnerCampaignWalletMutation(ctx, owner, challenge.ID, signature, func(txCtx context.Context) error {
				return tc.mutate(txCtx, proof)
			}); err != nil {
				t.Fatalf("correct Store failed after rejection: %v", err)
			}
			if _, err := proof.GetWalletChallenge(ctx, challenge.ID, owner, time.Now()); err == nil {
				t.Fatal("successful mutation left challenge reusable")
			}
			if err := proof.RunOwnerCampaignWalletMutation(ctx, owner, challenge.ID, signature, func(txCtx context.Context) error { return nil }); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("replayed proof accepted: %v", err)
			}
			if tc.name == "update" {
				// Restore the campaign to isolate the next subcase.
				_, err = proof.UpdateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "c5837", Name: "Original", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex())
				if err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// A nested Wallet runner on another SQLite database is not part of the outer
// transaction. Without this guard, the inner campaign/challenge can commit
// even if the outer mutation later fails and rolls back.
func TestIter5840NestedWalletTransactionsFailClosed(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	first, err := openFreshDurableTestStore6569_6(t, filepath.Join(root, "first.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := openFreshDurableTestStore6569_6(t, filepath.Join(root, "second.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	token := domain.FaucetTokenCatalogEntry{ID: "token5840", Symbol: "N", Name: "Nested", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x0000000000000000000000000000000000005840"), Decimals: 18,
		AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true,
		OwnerAddress: owner, Source: "wallet_registration"}
	signedProof := func(s *Store, id string) (string, string) {
		t.Helper()
		now := time.Now().UTC()
		challenge := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "Wallet signed proof: " + id,
			CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
			t.Fatal(err)
		}
		sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		return id, "0x" + common.Bytes2Hex(sig)
	}
	for _, s := range []*Store{first, second} {
		if _, err := s.CreateFaucetToken(ctx, token); err != nil {
			t.Fatal(err)
		}
		if _, err := s.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{ID: "c5840", Name: "Before", TokenID: token.ID, Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex()); err != nil {
			t.Fatal(err)
		}
	}
	firstID, firstSig := signedProof(first, "first5840")
	secondID, secondSig := signedProof(second, "second5840")
	err = first.RunOwnerCampaignWalletMutation(ctx, owner, firstID, firstSig, func(txCtx context.Context) error {
		if err := second.RunOwnerCampaignWalletMutation(txCtx, owner, secondID, secondSig, func(innerCtx context.Context) error {
			return second.DisableOwnerCampaignWithAudit(innerCtx, owner, "c5840", owner.Hex())
		}); err != nil {
			return err
		}
		return errors.New("outer must not commit after inner")
	})
	if !errors.Is(err, errOwnerCampaignWalletNestedTransaction5840) {
		t.Fatalf("nested transaction not rejected: %v", err)
	}
	for _, tc := range []struct {
		s  *Store
		id string
	}{{first, firstID}, {second, secondID}} {
		if _, err := tc.s.GetWalletChallenge(ctx, tc.id, owner, time.Now()); err != nil {
			t.Fatalf("nested failure consumed %s proof: %v", tc.id, err)
		}
		campaign, err := tc.s.GetCampaign(ctx, "c5840")
		if err != nil || campaign.Name != "Before" || !campaign.Enabled {
			t.Fatalf("nested failure mutated %s: %+v %v", tc.id, campaign, err)
		}
	}
	// Both independent transactions remain usable with their own contexts.
	for _, tc := range []struct {
		s       *Store
		id, sig string
	}{{first, firstID, firstSig}, {second, secondID, secondSig}} {
		if err := tc.s.RunOwnerCampaignWalletMutation(ctx, owner, tc.id, tc.sig, func(txCtx context.Context) error {
			return tc.s.DisableOwnerCampaignWithAudit(txCtx, owner, "c5840", owner.Hex())
		}); err != nil {
			t.Fatalf("independent mutation %s failed: %v", tc.id, err)
		}
	}
}

// Even two handles opened on the same path are distinct transaction owners;
// a callback must never rely on a filename match to borrow the other handle's tx.
func TestIter5841WalletCrossHandleSameFileRequiresStoreIdentity(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shared5841.db")
	first, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = first.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5841", Symbol: "W", Name: "Shared", Type: domain.TokenTypeERC20,
		Address: common.HexToAddress("0x0000000000000000000000000000000000005841"), Decimals: 18,
		AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100), Enabled: true,
		OwnerAddress: owner, Source: "wallet_registration"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = first.CreateOwnerCampaignWithAudit(ctx, owner, domain.Campaign{
		ID: "c5841", Name: "Initial", TokenID: "token5841", Scope: "public", BudgetWei: big.NewInt(10), Enabled: true}, owner.Hex())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	ch := domain.WalletChallenge{ID: "wallet5841", Address: owner, Nonce: "nonce5841", Message: "Wallet signed proof 5841", CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(5 * time.Minute)}
	if _, err := first.CreateWalletChallenge(ctx, ch); err != nil {
		t.Fatal(err)
	}
	sigBytes, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	signature := "0x" + common.Bytes2Hex(sigBytes)

	denied := first.RunOwnerCampaignWalletMutation(ctx, owner, ch.ID, signature, func(txCtx context.Context) error {
		return second.DisableOwnerCampaignWithAudit(txCtx, owner, "c5841", owner.Hex())
	})
	if !errors.Is(denied, errOwnerCampaignWalletTransactionStoreMismatch5837) {
		t.Fatalf("separate handles to same file borrowed transaction: %v", denied)
	}
	if _, err := first.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); err != nil {
		t.Fatalf("proof consumed: %v", err)
	}
	before, err := second.GetCampaign(ctx, "c5841")
	if err != nil || !before.Enabled {
		t.Fatalf("failure mutated SQLite: %+v %v", before, err)
	}
	if err := first.RunOwnerCampaignWalletMutation(ctx, owner, ch.ID, signature, func(txCtx context.Context) error {
		return first.DisableOwnerCampaignWithAudit(txCtx, owner, "c5841", owner.Hex())
	}); err != nil {
		t.Fatalf("matched Store did not commit: %v", err)
	}
	after, err := second.GetCampaign(ctx, "c5841")
	if err != nil || after.Enabled {
		t.Fatalf("other handle did not observe committed change: %+v %v", after, err)
	}
}
