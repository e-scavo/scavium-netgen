package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"
)

type claimCancelAfterSuccess5551 struct {
	faucet.ReadService
	cancel context.CancelFunc
	calls  int
}

func (s *claimCancelAfterSuccess5551) CreateClaim(context.Context, faucet.ClaimRequest) (faucet.ClaimResponse, error) {
	s.calls++
	s.cancel()
	return faucet.ClaimResponse{ID: "committed5551"}, nil
}

func TestClaim5551CancellationBoundaryAndSignedRetry(t *testing.T) {
	now := time.Now().UTC()
	active := false
	calls := 0
	var cancel context.CancelFunc
	clock := func() time.Time {
		if active {
			calls++
			if calls == 2 {
				cancel()
			}
		}
		return now
	}
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4)}}}
	service := faucet.NewInMemoryReadServiceWithClock(cfg, clock)
	handler := NewHandler(Dependencies{ReadService: service})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	invoke := func(path string, body []byte, ctx context.Context) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	b, _ := json.Marshal(map[string]string{"address": address.Hex()})
	res := invoke("/api/v1/wallet/challenge", b, context.Background())
	if res.Code != http.StatusCreated {
		t.Fatalf("challenge status=%d body=%s", res.Code, res.Body.String())
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(res.Body.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]string{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig)})
	ctx, cancelFunc := context.WithCancel(context.Background())
	defer cancelFunc()
	cancel = cancelFunc
	active = true
	res = invoke("/api/v1/claim", body, ctx)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("canceled claim status=%d body=%s", res.Code, res.Body.String())
	}
	active = false
	res = invoke("/api/v1/claim", body, context.Background())
	if res.Code != http.StatusAccepted {
		t.Fatalf("valid retry status=%d body=%s", res.Code, res.Body.String())
	}
	res = invoke("/api/v1/claim", body, context.Background())
	if res.Code == http.StatusAccepted {
		t.Fatalf("replay accepted: %s", res.Body.String())
	}

	// A future read service may commit then cancel while returning a stale
	// success. An HTTP 202 response would falsely acknowledge a live caller.
	lateCtx, lateCancel := context.WithCancel(context.Background())
	defer lateCancel()
	permissive := &claimCancelAfterSuccess5551{ReadService: service, cancel: lateCancel}
	permissiveHandler := NewHandler(Dependencies{ReadService: permissive})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/claim", bytes.NewReader(b)).WithContext(lateCtx)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	permissiveHandler.ServeHTTP(rec, req)
	if permissive.calls != 1 || rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("late cancel calls=%d status=%d body=%s", permissive.calls, rec.Code, rec.Body.String())
	}
}
