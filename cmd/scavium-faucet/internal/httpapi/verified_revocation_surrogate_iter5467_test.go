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

func TestVerifiedRevocation5467RejectsUnpairedSurrogateEscapes(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5467", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	cases := []struct {
		name, body string
		status     int
	}{
		{"high-alone", `{"approval":{"reason":"\ud800"},"signature":"00"}`, http.StatusBadRequest},
		{"low-alone", `{"approval":{"reason":"\udfff"},"signature":"00"}`, http.StatusBadRequest},
		{"high-followed-by-ascii", `{"approval":{"reason":"\ud800A"},"signature":"00"}`, http.StatusBadRequest},
		{"high-followed-by-high", `{"approval":{"reason":"\ud800\ud800"},"signature":"00"}`, http.StatusBadRequest},
		{"low-in-key", `{"approv\udc00al":{},"signature":"00"}`, http.StatusBadRequest},
		{"valid-pair", `{"approval":{"reason":"\ud83d\ude00"},"signature":"00"}`, http.StatusBadRequest},
		{"escaped-backslash", `{"approval":{"reason":"\\ud800"},"signature":"00"}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// The valid pair and escaped literal must pass the Unicode gate, but fail
			// the signature-format gate. All cases remain non-mutating.
			if err := rejectUnpairedJSONSurrogates5467([]byte(tc.body)); err != nil && (tc.name == "valid-pair" || tc.name == "escaped-backslash") {
				t.Fatalf("valid JSON escape rejected: %v", err)
			}
			if err := rejectUnpairedJSONSurrogates5467([]byte(tc.body)); err == nil && tc.name != "valid-pair" && tc.name != "escaped-backslash" {
				t.Fatal("invalid surrogate escape accepted")
			}
			r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(tc.body))
			r.Header.Set("Authorization", "Bearer admin5467")
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || store.calls != 0 {
				t.Fatalf("status=%d calls=%d body=%s", w.Code, store.calls, w.Body.String())
			}
		})
	}
}
