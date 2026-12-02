package httpapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type revocationConflictCancel5550 struct {
	cancel context.CancelFunc
	called int
}

func (s *revocationConflictCancel5550) RevokeVerifiedTokenWithApproval5343(context.Context, uint64, ed25519.PublicKey, revocationauthority.Authorization, []byte, time.Time) error {
	s.called++
	s.cancel()
	return sqlite.ErrExtraordinaryRevocationConflict
}

// A storage adapter that returns a durable conflict concurrently with HTTP
// cancellation does not provide a reliable response to a disconnected caller.
// This must not be announced as a normal live 409; no retry is attempted.
func TestVerifiedRevocation5550CancellationWinsOverConflictResponse(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{TokenID: "verified5550", ChainID: 31337, ExpectedVersion: "v1", CurrentAuthority: "officer", Actor: "officer5550", Reason: "emergency", Nonce: "nonce5550", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := &revocationConflictCancel5550{cancel: cancel}
	deps := Dependencies{AdminToken: "admin5550", ExtraordinaryRevocationStore: store, ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body)).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer admin5550")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	NewHandler(deps).ServeHTTP(rec, req)
	if store.called != 1 {
		t.Fatalf("store calls=%d", store.called)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
