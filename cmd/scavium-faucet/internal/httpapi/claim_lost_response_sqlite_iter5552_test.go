package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/faucet"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type cancelAfterDurableClaim5552 struct {
	faucet.ReadService
	cancel    context.CancelFunc
	committed faucet.ClaimResponse
	calls     int
}

func (s *cancelAfterDurableClaim5552) CreateClaim(ctx context.Context, req faucet.ClaimRequest) (faucet.ClaimResponse, error) {
	res, err := s.ReadService.CreateClaim(ctx, req)
	s.calls++
	if err == nil {
		s.committed = res
		s.cancel()
	}
	return res, err
}

// A lost HTTP response after a signed durable claim must not cause another
// payout: a replay with the same idempotency key returns the original claim,
// and an unrelated key cannot reuse the consumed wallet challenge.
func TestClaim5552SignedSQLiteCommitThenHTTPCancellationRecovery(t *testing.T) {
	ctx := context.Background()
	db, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim5552.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cfg := config.Config{FaucetMode: "active", DefaultTokenID: "native", Tokens: []config.TokenConfig{{ID: "native", Symbol: "SCAV", Type: domain.TokenTypeNative, Decimals: 18, AmountWei: big.NewInt(4), DailyBudgetWei: big.NewInt(100)}}, DailyBudgetWei: big.NewInt(100), RateLimitAddrPerDay: 100}
	svc := faucet.NewPersistentReadServiceWithClock(cfg, db, db, db, func() time.Time { return time.Now().UTC() })
	normal := NewHandler(Dependencies{ReadService: svc})
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	address := crypto.PubkeyToAddress(key.PublicKey)
	send := func(handler http.Handler, reqCtx context.Context, path string, body []byte, idem string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body)).WithContext(reqCtx)
		req.Header.Set("Content-Type", "application/json")
		if idem != "" {
			req.Header.Set(idempotencyKeyHeader, idem)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	addressJSON, _ := json.Marshal(map[string]string{"address": address.Hex()})
	rec := send(normal, ctx, "/api/v1/wallet/challenge", addressJSON, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("challenge=%d %s", rec.Code, rec.Body.String())
	}
	var challenge faucet.WalletChallengeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &challenge); err != nil {
		t.Fatal(err)
	}
	sig, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]string{"address": address.Hex(), "token_id": "native", "wallet_challenge_id": challenge.ID, "wallet_signature": "0x" + common.Bytes2Hex(sig)})
	reqCtx, cancel := context.WithCancel(context.Background())
	defer cancel()
	wrapped := &cancelAfterDurableClaim5552{ReadService: svc, cancel: cancel}
	rec = send(NewHandler(Dependencies{ReadService: wrapped}), reqCtx, "/api/v1/claim", payload, "signed-5552")
	if rec.Code != http.StatusServiceUnavailable || wrapped.calls != 1 || wrapped.committed.ID == "" {
		t.Fatalf("postcommit canceled HTTP=%d calls=%d claim=%+v body=%s", rec.Code, wrapped.calls, wrapped.committed, rec.Body.String())
	}
	claims, err := db.ListClaimsByAddress(ctx, address, 10)
	if err != nil || len(claims) != 1 || claims[0].ID != wrapped.committed.ID {
		t.Fatalf("committed claim lost: %+v %v", claims, err)
	}
	rec = send(normal, ctx, "/api/v1/faucet/claim", payload, "signed-5552")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("idempotent recovery status=%d body=%s", rec.Code, rec.Body.String())
	}
	var replay faucet.ClaimResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &replay); err != nil {
		t.Fatal(err)
	}
	if replay.ID != wrapped.committed.ID {
		t.Fatalf("replay changed payout %s -> %s", wrapped.committed.ID, replay.ID)
	}
	rec = send(normal, ctx, "/api/v1/claim", payload, "new-5552")
	if rec.Code == http.StatusAccepted {
		t.Fatalf("replayed signed proof with new key: %s", rec.Body.String())
	}
	claims, err = db.ListClaimsByAddress(ctx, address, 10)
	if err != nil || len(claims) != 1 {
		t.Fatalf("duplicate payout count=%d err=%v", len(claims), err)
	}
}
