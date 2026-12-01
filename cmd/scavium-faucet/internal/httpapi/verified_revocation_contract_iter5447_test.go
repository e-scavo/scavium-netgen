package httpapi

import (
	"bytes"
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

// The bearer authorizes the endpoint but never overrides the signed request
// schema or the deployment's independently configured chain identity.
func TestVerifiedRevocation5447StrictTransportAndTrustedChain(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	good := revocationauthority.Authorization{
		TokenID: "token5447", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z",
		CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "approver5447",
		Reason: "review", Nonce: "nonce5447", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	store := &forbiddingRevocationStore5411{}
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5447", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	for _, tc := range []struct {
		name, contentType string
		chainID           uint64
		want              int
	}{
		{"canonical", "application/json", 31337, http.StatusOK},
		{"explicit-utf8", "application/json; charset=UTF-8", 31337, http.StatusOK},
		{"missing-type", "", 31337, http.StatusUnsupportedMediaType},
		{"wrong-charset", "application/json; charset=iso-8859-1", 31337, http.StatusUnsupportedMediaType},
		{"unknown-param", "application/json; x-test=1", 31337, http.StatusUnsupportedMediaType},
		{"wrong-signed-chain", "application/json", 1, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			approval := good
			approval.ChainID = tc.chainID
			digest, err := revocationauthority.Digest(approval)
			if err != nil {
				t.Fatal(err)
			}
			signed, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(signed))
			req.Header.Set("Authorization", "Bearer admin5447")
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			before := store.calls
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.want, rec.Body.String())
			}
			delta := store.calls - before
			if tc.want == http.StatusOK && delta != 1 {
				t.Fatalf("valid request reached store %d times", delta)
			}
			if tc.want != http.StatusOK && delta != 0 {
				t.Fatalf("rejected request reached store %d times", delta)
			}
		})
	}
}
