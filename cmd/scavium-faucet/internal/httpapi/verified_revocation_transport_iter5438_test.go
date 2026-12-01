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

func TestVerifiedRevocation5438TransportHeadersNeverReachStore(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "token5438", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "approver5438", Reason: "review", Nonce: "nonce5438", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	digest, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	signed, err := json.Marshal(map[string]any{"approval": a, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	fake := &forbiddingRevocationStore5411{}
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5438", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: fake})
	for _, tc := range []struct {
		name    string
		headers http.Header
		want    int
	}{
		{"canonical", http.Header{"Content-Type": {"application/json"}}, http.StatusOK},
		{"lowercase-only", http.Header{"content-type": {"application/json"}}, http.StatusOK},
		{"conflicting-type", http.Header{"Content-Type": {"application/json"}, "content-type": {"text/plain"}}, http.StatusUnsupportedMediaType},
		{"repeated-type", http.Header{"Content-Type": {"application/json", "application/json"}}, http.StatusUnsupportedMediaType},
		{"gzip", http.Header{"Content-Type": {"application/json"}, "Content-Encoding": {"gzip"}}, http.StatusUnsupportedMediaType},
		{"conflicting-encoding", http.Header{"Content-Type": {"application/json"}, "Content-Encoding": {"identity"}, "content-encoding": {"gzip"}}, http.StatusUnsupportedMediaType},
		{"identity", http.Header{"Content-Type": {"application/json"}, "Content-Encoding": {"identity"}}, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := fake.calls
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(signed))
			req.Header = tc.headers
			req.Header.Set("Authorization", "Bearer admin5438")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status=%d want=%d response=%s", rec.Code, tc.want, rec.Body.String())
			}
			delta := fake.calls - before
			if tc.want == http.StatusOK && delta != 1 {
				t.Fatalf("valid request reached store %d times", delta)
			}
			if tc.want != http.StatusOK && delta != 0 {
				t.Fatalf("ambiguous request reached store %d times", delta)
			}
		})
	}
}
