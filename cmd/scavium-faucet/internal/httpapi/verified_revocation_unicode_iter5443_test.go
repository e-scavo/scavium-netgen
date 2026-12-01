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

func TestVerifiedRevocation5443UnicodeControlsNeverReachStore(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	good := revocationauthority.Authorization{
		TokenID: "token5443", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z", CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "approver5443", Reason: "security review", Nonce: "nonce5443", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	digest, err := revocationauthority.Digest(good)
	if err != nil {
		t.Fatal(err)
	}
	validSignature := hex.EncodeToString(ed25519.Sign(priv, digest[:]))
	store := &forbiddingRevocationStore5411{}
	handler := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5443", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	for _, tc := range []struct {
		name     string
		approval revocationauthority.Authorization
		want     int
	}{
		{"canonical", good, http.StatusOK},
		{"bidi-actor", func() revocationauthority.Authorization { a := good; a.Actor = "approver\u202e5443"; return a }(), http.StatusForbidden},
		{"zero-width-reason", func() revocationauthority.Authorization { a := good; a.Reason = "security\u200dreview"; return a }(), http.StatusForbidden},
		{"line-separator-nonce", func() revocationauthority.Authorization { a := good; a.Nonce = "nonce\u20285443"; return a }(), http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"approval": tc.approval, "signature": validSignature})
			if err != nil {
				t.Fatal(err)
			}
			before := store.calls
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer admin5443")
			req.Header.Set("Content-Type", "application/json")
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
				t.Fatalf("rejected signed control reached store %d times", delta)
			}
		})
	}
}
