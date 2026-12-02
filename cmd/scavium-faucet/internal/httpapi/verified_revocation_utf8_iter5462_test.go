package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// Invalid UTF-8 is accepted with replacement by encoding/json. In the
// independent-approval endpoint, even an unsigned actor or reason must not
// admit a wire representation different from its decoded value.
func TestVerifiedRevocation5462RejectsMalformedUTF8Transport(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5462", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	cases := []struct {
		name string
		body []byte
	}{
		{"invalid-string-byte", []byte("{\"approval\":{\"actor\":\"x\xffy\"},\"signature\":\"00\"}")},
		{"invalid-string-continuation", []byte("{\"approval\":{\"reason\":\"\xc3(\"},\"signature\":\"00\"}")},
		{"malformed-utf8-key", []byte("{\"approv\xffal\":{},\"signature\":\"00\"}")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(tc.body))
			r.Header.Set("Authorization", "Bearer admin5462")
			r.Header.Set("Content-Type", "application/json; charset=utf-8")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusBadRequest || store.calls != 0 {
				t.Fatalf("status=%d calls=%d body=%s", w.Code, store.calls, w.Body.String())
			}
		})
	}
}
