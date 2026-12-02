package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A wire-valid UTF-8 scalar may still be a Unicode noncharacter and must not
// reach the mutation adapter through an independently signed approval.
func TestVerifiedRevocation5469NoncharactersNeverReachStore(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5469", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	signature := hex.EncodeToString(make([]byte, ed25519.SignatureSize))
	for _, bad := range []string{"\\ufdd0", "\\ufffe", "\\ud83f\\udffe"} {
		t.Run(bad, func(t *testing.T) {
			body := fmt.Sprintf(`{"approval":{"token_id":"token-1","chain_id":31337,"expected_version":"version-5","current_authority":"0xabc123","actor":"officer%s","reason":"compromise","nonce":"nonce-1","issued_at":"2030-01-01T00:00:00Z","expires_at":"2030-01-01T00:10:00Z"},"signature":"%s"}`, bad, signature)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(body))
			req.Header.Set("Authorization", "Bearer admin5469")
			req.Header.Set("Content-Type", "application/json")
			res := httptest.NewRecorder()
			h.ServeHTTP(res, req)
			if res.Code != http.StatusForbidden || store.calls != 0 {
				t.Fatalf("status=%d calls=%d body=%s", res.Code, store.calls, res.Body.String())
			}
		})
	}
}
