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

func TestVerifiedRevocation5472LiteralSchemaKeys(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5472", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	cases := []struct {
		name, body string
		reject     bool
	}{
		{"escaped-root", `{"\u0061pproval":{},"signature":"00"}`, true},
		{"escaped-nested", `{"approval":{"\u0072eason":"x"},"signature":"00"}`, true},
		{"escaped-quote-key", `{"approval":{"reason\"x":"y"},"signature":"00"}`, true},
		{"literal-values-escaped", `{"approval":{"reason":"\u0061\"b"},"signature":"00"}`, false},
		{"literal-keys", `{"approval":{"reason":"x"},"signature":"00"}`, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scanErr := rejectEscapedJSONMemberNames5472([]byte(tc.body))
			if (scanErr != nil) != tc.reject {
				t.Fatalf("scan err=%v reject=%t", scanErr, tc.reject)
			}
			r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(tc.body))
			r.Header.Set("Authorization", "Bearer admin5472")
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if tc.reject && w.Code != http.StatusBadRequest {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if store.calls != 0 {
				t.Fatalf("unexpected store call: %d", store.calls)
			}
		})
	}
}
