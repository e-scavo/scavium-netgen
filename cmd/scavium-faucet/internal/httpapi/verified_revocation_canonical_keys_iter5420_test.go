package httpapi

import (
	"bytes"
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

// A lone case alias is accepted by encoding/json's struct matching even when
// no duplicate field exists. The signed administrative schema must reject it.
func TestVerifiedRevocation5420CanonicalMemberSpelling(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"canonical", `{"approval":{"token_id":"a","chain_id":31337,"nonce":"n"},"signature":"deadbeef"}`, true},
		{"root uppercase", `{"Approval":{"token_id":"a"},"signature":"deadbeef"}`, false},
		{"root mixed", `{"approval":{},"Signature":"deadbeef"}`, false},
		{"nested uppercase", `{"approval":{"TOKEN_ID":"a"},"signature":"deadbeef"}`, false},
		{"nested mixed", `{"approval":{"Chain_ID":31337},"signature":"deadbeef"}`, false},
		{"escaped uppercase", `{"appr\u004fval":{},"signature":"deadbeef"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := rejectDuplicateJSONMembers5358([]byte(tc.body))
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
}

func TestVerifiedRevocation5420SignedCanonicalHTTP(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := revocationauthority.Authorization{TokenID: "t5420", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "approver5420", Reason: "review", Nonce: "nonce5420", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute)}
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
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5420", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: fake})
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"signed canonical", string(original), http.StatusOK},
		{"signed token alias", strings.Replace(string(original), `"token_id":"t5420"`, `"TOKEN_ID":"t5420"`, 1), http.StatusBadRequest},
		{"signed root alias", strings.Replace(string(original), `"approval":`, `"Approval":`, 1), http.StatusBadRequest},
		{"signed signature alias", strings.Replace(string(original), `"signature":`, `"SIGNATURE":`, 1), http.StatusBadRequest},
		{"signed unicode escape alias", strings.Replace(string(original), `"token_id":`, `"token_\u0049d":`, 1), http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.status != http.StatusOK && tc.body == string(original) {
				t.Fatal("fixture did not change")
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer admin5420")
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, req)
			if response.Code != tc.status {
				t.Fatalf("status=%d want=%d body=%s", response.Code, tc.status, response.Body.String())
			}
		})
	}
	if fake.calls != 1 {
		t.Fatalf("store invoked %d times, expected only canonical request", fake.calls)
	}
}
