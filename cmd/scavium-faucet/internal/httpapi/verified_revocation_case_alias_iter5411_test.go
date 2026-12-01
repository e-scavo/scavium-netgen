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
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
)

type forbiddingRevocationStore5411 struct{ calls int }

func (s *forbiddingRevocationStore5411) RevokeVerifiedTokenWithApproval5343(_ context.Context, _ uint64, _ ed25519.PublicKey, _ revocationauthority.Authorization, _ []byte, _ time.Time) error {
	s.calls++
	return nil
}

// A valid independent signature cannot make ambiguous field aliases safe.
// The handler must reject them before any durable store invocation.
func TestVerifiedRevocation5411SignedAliasesNeverReachStore(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "token5411", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "approver5411", Reason: "security review", Nonce: "nonce5411", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
	d, err := revocationauthority.Digest(a)
	if err != nil {
		t.Fatal(err)
	}
	sig := hex.EncodeToString(ed25519.Sign(priv, d[:]))
	original, err := json.Marshal(map[string]any{"approval": a, "signature": sig})
	if err != nil {
		t.Fatal(err)
	}
	fake := &forbiddingRevocationStore5411{}
	deps := Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5411", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: fake}
	handler := NewHandler(deps)
	for _, tc := range []struct{ name, body string }{
		{"signed token alias", strings.Replace(string(original), `"token_id":"token5411"`, `"token_id":"wrong","TOKEN_ID":"token5411"`, 1)},
		{"signed nonce alias", strings.Replace(string(original), `"nonce":"nonce5411"`, `"nonce":"wrong","NONCE":"nonce5411"`, 1)},
		{"signed signature alias", strings.Replace(string(original), `"signature":"`+sig+`"`, `"signature":"wrong","SIGNATURE":"`+sig+`"`, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.body == string(original) {
				t.Fatal("fixture did not change")
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(tc.body))
			req.Header.Set("Authorization", "Bearer admin5411")
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
	if fake.calls != 0 {
		t.Fatalf("ambiguous approvals reached durable store: %d", fake.calls)
	}
}
