package httpapi

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// A reader decorator can still verify and consume Wallet proofs but cannot
// attest to sharing SQLite's transaction. It must not silently downgrade an
// official SQLite campaign writer to the proof-first, non-atomic protocol.
type wrappedOwnerProof5832 struct {
	faucet.ReadService
	underlying *faucet.PersistentReadService
}

func (w wrappedOwnerProof5832) VerifyWalletProof(ctx context.Context, owner common.Address, challenge, signature string) error {
	return w.underlying.VerifyWalletProof(ctx, owner, challenge, signature)
}

// Embedding the admin interfaces forwards mutations but intentionally hides
// the atomic-store identity. This must not bypass proof/write transaction coupling.
type wrappedOwnerAdmin5833 struct {
	admin.AdminService
	admin.OwnerCampaignService
}

func TestIter5832SQLiteOwnerWrappedProofFailsClosed(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "wrapped-owner5832.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	_, err = db.CreateFaucetToken(ctx, domain.FaucetTokenCatalogEntry{
		ID: "token5832", Symbol: "T", Name: "Wrapped", Type: domain.TokenTypeERC20,
		Address:  common.HexToAddress("0x0000000000000000000000000000000000005832"),
		Decimals: 18, AmountWei: big.NewInt(1), DailyBudgetWei: big.NewInt(100),
		Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
	})
	if err != nil {
		t.Fatal(err)
	}
	proof := faucet.NewPersistentReadServiceWithClock(config.Config{}, db, db, db, func() time.Time { return time.Now().UTC() })
	ch, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"owner_address": owner.Hex(), "wallet_challenge_id": ch.ID,
		"wallet_signature": "0x" + common.Bytes2Hex(sig), "id": "campaign5832",
		"name": "Wrapped", "token_id": "token5832", "scope": "public", "budget_wei": "10", "enabled": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	writer := admin.NewSQLiteReadAdminService(db)
	wrapped := wrappedOwnerProof5832{ReadService: proof, underlying: proof}
	denied := sendOwner5500(t, wrapped, writer, http.MethodPost, "/api/v1/wallet/campaigns", string(body), nil)
	if denied.Code != http.StatusServiceUnavailable {
		t.Fatalf("unverified transactional coupling allowed: %d %s", denied.Code, denied.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); err != nil {
		t.Fatalf("wrapped reader consumed challenge without atomic transaction: %v", err)
	}
	if _, err := db.GetCampaign(ctx, "campaign5832"); err == nil {
		t.Fatal("wrapped reader wrote campaign without atomic proof")
	}
	accepted := sendOwner5500(t, proof, writer, http.MethodPost, "/api/v1/wallet/campaigns", string(body), nil)
	if accepted.Code != http.StatusCreated {
		t.Fatalf("proof not reusable after fixing configuration: %d %s", accepted.Code, accepted.Body)
	}

	// Iter5833: the opposite miswiring (a wrapped administrative writer)
	// is just as unsafe as a wrapped challenge reader.
	ch2, err := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
	if err != nil {
		t.Fatal(err)
	}
	sig2, err := crypto.Sign(accounts.TextHash([]byte(ch2.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	payload["wallet_challenge_id"] = ch2.ID
	payload["wallet_signature"] = "0x" + common.Bytes2Hex(sig2)
	payload["id"] = "campaign5833"
	body2, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	adminWrapper := wrappedOwnerAdmin5833{AdminService: writer, OwnerCampaignService: writer}
	deniedAdmin := sendOwner5500(t, proof, adminWrapper, http.MethodPost, "/api/v1/wallet/campaigns", string(body2), nil)
	if deniedAdmin.Code != http.StatusServiceUnavailable {
		t.Fatalf("wrapped admin bypassed SQLite proof atomicity: %d %s", deniedAdmin.Code, deniedAdmin.Body)
	}
	if _, err := db.GetWalletChallenge(ctx, ch2.ID, owner, time.Now()); err != nil {
		t.Fatalf("admin wrapper burned challenge: %v", err)
	}
	if _, err := db.GetCampaign(ctx, "campaign5833"); err == nil {
		t.Fatal("wrapped admin committed unpaired campaign")
	}
	acceptedAdmin := sendOwner5500(t, proof, writer, http.MethodPost, "/api/v1/wallet/campaigns", string(body2), nil)
	if acceptedAdmin.Code != http.StatusCreated {
		t.Fatalf("correct admin failed after wrapper rejection: %d %s", acceptedAdmin.Code, acceptedAdmin.Body)
	}

	// Iter5834: enforce the very same fail-closed boundary on UPDATE and
	// DISABLE; a decorator cannot be allowed to bypass it on a subroute.
	for _, tc := range []struct {
		name, method, path string
		fields             map[string]any
	}{
		{"update", http.MethodPut, "/api/v1/wallet/campaigns/campaign5832", map[string]any{
			"id": "campaign5832", "name": "Updated", "token_id": "token5832",
			"scope": "public", "budget_wei": "10", "enabled": true,
		}},
		{"disable", http.MethodPost, "/api/v1/wallet/campaigns/campaign5832/disable", map[string]any{
			"id": "campaign5832",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Both miswired adapters are rejected without touching campaign or proof.
			for _, variant := range []struct {
				name   string
				reader faucet.ReadService
				writer admin.AdminService
			}{
				{"wrapped_reader", wrapped, writer},
				{"wrapped_admin", proof, adminWrapper},
			} {
				t.Run(variant.name, func(t *testing.T) {
					ch, e := proof.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
					if e != nil {
						t.Fatal(e)
					}
					sig, e := crypto.Sign(accounts.TextHash([]byte(ch.Message)), key)
					if e != nil {
						t.Fatal(e)
					}
					fields := map[string]any{"owner_address": owner.Hex(), "wallet_challenge_id": ch.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig)}
					for k, v := range tc.fields {
						fields[k] = v
					}
					body, e := json.Marshal(fields)
					if e != nil {
						t.Fatal(e)
					}
					before, e := db.GetCampaign(ctx, "campaign5832")
					if e != nil {
						t.Fatal(e)
					}
					denied := sendOwner5500(t, variant.reader, variant.writer, tc.method, tc.path, string(body), nil)
					if denied.Code != http.StatusServiceUnavailable {
						t.Fatalf("incompatible %s accepted: %d %s", tc.name, denied.Code, denied.Body)
					}
					if _, e := db.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); e != nil {
						t.Fatalf("miswired %s burned proof: %v", tc.name, e)
					}
					after, e := db.GetCampaign(ctx, "campaign5832")
					if e != nil || after.Name != before.Name || after.Enabled != before.Enabled || !after.UpdatedAt.Equal(before.UpdatedAt) {
						t.Fatalf("miswired %s mutated campaign: before=%+v after=%+v err=%v", tc.name, before, after, e)
					}
				})
			}
		})
	}
}
