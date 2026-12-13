package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/canonicalrpc"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
	"scavium-netgen/cmd/scavium-faucet/internal/observability"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

type qbftFundingRPC6565 struct {
	*fundingRPCFake6562
	published common.Hash
	err       error
}

func (f *qbftFundingRPC6565) CanonicalRPCBlockByNumber6488_18(context.Context, *big.Int) (canonicalrpc.Block, error) {
	if f.err != nil {
		return canonicalrpc.Block{}, f.err
	}
	return canonicalrpc.Block{Hash: f.published, Header: f.header}, nil
}

func TestIter6565SignedFundingCanonicalCreditAndDuplicate(t *testing.T) {
	for _, asset := range []string{"erc20", "scv"} {
		t.Run(asset, func(t *testing.T) {
			ctx := context.Background()
			db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "funding6565.sqlite"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			key, err := crypto.GenerateKey()
			if err != nil {
				t.Fatal(err)
			}
			owner := crypto.PubkeyToAddress(key.PublicKey)
			distributor := common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4")
			contract := common.HexToAddress("0xE8169c2f1285302629a0a99cB852a9f9829047E9")
			amount := big.NewInt(2000000000000000000)
			token := domain.FaucetTokenCatalogEntry{
				ID: "sctest1", Symbol: "SCTEST1", Name: "Pilot", Type: domain.TokenTypeERC20,
				Address: contract, Decimals: 18, AmountWei: big.NewInt(1000000000000000000),
				DailyBudgetWei: amount, Enabled: true, OwnerAddress: owner, Source: "wallet_registration",
			}
			if _, err := db.CreateFaucetToken(ctx, token); err != nil {
				t.Fatal(err)
			}
			read := faucet.NewPersistentReadServiceWithClock(config.Config{ChainID: 1987374788}, db, db, db, func() time.Time { return time.Now().UTC() })
			privateValues := []string{"secret_RPC_credential_6565", "query_secret_6565", owner.Hex()}
			challenge := func() (string, string) {
				t.Helper()
				c, e := read.CreateWalletChallenge(ctx, faucet.WalletChallengeRequest{Address: owner})
				if e != nil {
					t.Fatal(e)
				}
				sig, e := crypto.Sign(accounts.TextHash([]byte(c.Message)), key)
				if e != nil {
					t.Fatal(e)
				}
				proof := "0x" + common.Bytes2Hex(sig)
				privateValues = append(privateValues, c.ID, proof)
				return c.ID, proof
			}
			cid, sig := challenge()
			campaign := domain.Campaign{ID: "sctest1-pilot-1", Name: "Pilot", TokenID: "sctest1", Scope: domain.CampaignScopePublic, BudgetWei: amount, Enabled: false}
			if err := db.RunOwnerCampaignWalletMutation(ctx, owner, cid, sig, func(c context.Context) error {
				_, e := db.CreateOwnerCampaignWithAudit(c, owner, campaign, owner.Hex())
				return e
			}); err != nil {
				t.Fatal(err)
			}
			data := make([]byte, 68)
			copy(data, []byte{0xa9, 0x05, 0x9c, 0xbb})
			copy(data[16:36], distributor.Bytes())
			copy(data[36:], common.LeftPadBytes(amount.Bytes(), 32))
			txData := &types.LegacyTx{Nonce: 1, To: &contract, Gas: 100000, GasPrice: big.NewInt(1000), Value: new(big.Int), Data: data}
			wantAmount := amount.String()
			if asset == "scv" {
				txData.To, txData.Data, txData.Value = &distributor, nil, big.NewInt(600000000)
				wantAmount = "600000000"
			}
			tx, err := types.SignTx(types.NewTx(txData), types.LatestSignerForChainID(big.NewInt(1987374788)), key)
			if err != nil {
				t.Fatal(err)
			}
			privateValues = append(privateValues, tx.Hash().Hex())
			header := &types.Header{Number: big.NewInt(100), Time: 1234}
			published := common.HexToHash("0x7ed73135eadaa2208048b9f46ffd299d377ebf98ef0ed1551c6dd57f515adac8")
			if header.Hash() == published {
				t.Fatal("test must reproduce divergent generic hash")
			}
			receipt := &types.Receipt{TxHash: tx.Hash(), Status: types.ReceiptStatusSuccessful, BlockHash: published, BlockNumber: big.NewInt(100)}
			if asset == "erc20" {
				receipt.Logs = []*types.Log{{Address: contract, Topics: []common.Hash{
					crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(common.LeftPadBytes(owner.Bytes(), 32)), common.BytesToHash(common.LeftPadBytes(distributor.Bytes(), 32)),
				}, Data: common.LeftPadBytes(amount.Bytes(), 32)}}
			}
			rpc := &qbftFundingRPC6565{fundingRPCFake6562: &fundingRPCFake6562{tx: tx, receipt: receipt, header: header, distributor: distributor}, published: published}
			p := funding.NewProcessor(db, rpc, rpc, distributor, 1987374788, 1, nil)
			var logs bytes.Buffer
			route := RequestIDMiddleware(routeWalletFunding6562(read, admin.NewSQLiteReadAdminService(db), "", nil, "/api/v1/wallet/campaigns/", p, observability.NewLogger(&logs)))
			path := "/api/v1/wallet/campaigns/sctest1-pilot-1/funding/deposits?hidden=query_secret_6565"
			send := func() (*httptest.ResponseRecorder, string, string) {
				t.Helper()
				c, proof := challenge()
				view, e := p.Read(ctx, owner, campaign.ID)
				if e != nil {
					t.Fatal(e)
				}
				body, e := json.Marshal(walletFundingDepositRequest6562{
					OwnerAddress: owner.Hex(), WalletChallengeID: c, WalletSignature: proof,
					TxHash: tx.Hash().Hex(), Asset: asset,
					PolicyRevision: view.DepositPolicy.Revision, PolicyExpiresAt: view.DepositPolicy.ExpiresAt,
				})
				if e != nil {
					t.Fatal(e)
				}
				r := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
				r.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				route.ServeHTTP(w, r)
				return w, c, proof
			}
			// Two failures must leave balances and one-shot proofs untouched.
			for _, fault := range []string{"mismatch", "rpc"} {
				logs.Reset()
				rpc.published, rpc.err = published, nil
				status, code, reason := 422, "funding_deposit_invalid", "canonical_hash_mismatch"
				if fault == "mismatch" {
					rpc.published = common.HexToHash("0x4321")
				} else {
					rpc.err = errors.New("https://rpc.invalid/?secret_RPC_credential_6565")
					status, code, reason = 503, "campaign_funding_unavailable", "canonical_unavailable"
				}
				w, c, proof := send()
				if w.Code != status || !strings.Contains(w.Body.String(), code) {
					t.Fatalf("fault=%s status=%d body=%s", fault, w.Code, w.Body.String())
				}
				var entry map[string]any
				if e := json.Unmarshal(logs.Bytes(), &entry); e != nil || entry["operation"] != "canonical.read" || entry["reason"] != reason || entry["request_id"] != w.Header().Get("X-Request-ID") {
					t.Fatalf("lost safe diagnostic: %s (%v)", logs.String(), e)
				}
				for _, private := range privateValues {
					if strings.Contains(logs.String(), private) || strings.Contains(w.Body.String(), private) {
						t.Fatal("private proof/RPC/input appeared in diagnostic or error")
					}
				}
				snap, e := db.FundingSnapshot(ctx, owner, campaign.ID)
				if e != nil || snap.TokenCreditedWei != "0" || snap.GasCreditedWei != "0" || snap.Enabled {
					t.Fatalf("rejected deposit mutated financial state: %+v %v", snap, e)
				}
				if e := read.CheckWalletProof(ctx, owner, c, proof); e != nil {
					t.Fatalf("failed canonical proof consumed challenge: %v", e)
				}
			}
			logs.Reset()
			rpc.published, rpc.err = published, nil
			w, c, proof := send()
			if w.Code != http.StatusCreated {
				t.Fatalf("canonical POST=%d %s", w.Code, w.Body.String())
			}
			if e := read.CheckWalletProof(ctx, owner, c, proof); e == nil {
				t.Fatal("successful credit failed to consume one-use proof")
			}
			w, _, _ = send()
			if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "funding_deposit_already_credited") {
				t.Fatalf("duplicate POST=%d %s", w.Code, w.Body.String())
			}
			var duplicateLog map[string]any
			if err := json.Unmarshal(logs.Bytes(), &duplicateLog); err != nil || duplicateLog["operation"] != "credit.commit" || duplicateLog["error_class"] != "already_credited" {
				t.Fatalf("duplicate credit diagnostic: %s %v", logs.String(), err)
			}
			snap, err := db.FundingSnapshot(ctx, owner, campaign.ID)
			credited := snap.TokenCreditedWei
			if asset == "scv" {
				credited = snap.GasCreditedWei
			}
			if err != nil || credited != wantAmount || snap.Enabled || snap.BudgetWei != amount.String() {
				t.Fatalf("exactly-once inactive campaign: %+v %v", snap, err)
			}
		})
	}
}
