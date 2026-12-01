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

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

// A valid independent signature does not supersede cancellation. In particular,
// an alternate store adapter must not receive a canceled mutation request.
func TestVerifiedRevocation5452CanceledBeforeStore(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{
		TokenID: "canceled5452", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z",
		CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "security5452",
		Reason: "approved incident response", Nonce: "nonce5452", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5452", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	request := func(ctx context.Context) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body)).WithContext(ctx)
		r.Header.Set("Authorization", "Bearer admin5452")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	response := request(canceled)
	if response.Code != http.StatusServiceUnavailable || store.calls != 0 {
		t.Fatalf("canceled status=%d calls=%d body=%s", response.Code, store.calls, response.Body.String())
	}
	response = request(context.Background())
	if response.Code != http.StatusOK || store.calls != 1 {
		t.Fatalf("valid status=%d calls=%d body=%s", response.Code, store.calls, response.Body.String())
	}
}
