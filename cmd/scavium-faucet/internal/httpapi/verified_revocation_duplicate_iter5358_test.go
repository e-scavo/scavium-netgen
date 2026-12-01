package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

func TestVerifiedRevocation5358RejectAmbiguousJSON(t *testing.T) {
	deps := Dependencies{AdminToken: "admin5358", AdminService: admin.NewInMemoryAdminService(), ExtraordinaryChainID: 31337}
	// The parser's duplicate-key rule applies recursively. Test it separately
	// from the disabled-key guard, which intentionally precedes request parsing.
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"root duplicate", `{"approval":{},"approval":{},"signature":"00"}`, false},
		{"nested nonce duplicate", `{"approval":{"nonce":"first","nonce":"second"},"signature":"00"}`, false},
		{"nested object", `{"approval":{"meta":{"x":1,"x":2}},"signature":"00"}`, false},
		{"array nested object", `{"approval":[{"x":1,"x":2}],"signature":"00"}`, false},
		{"escaped duplicate", `{"approval":{"nonce":1,"n\u006fnce":2}}`, false},
		{"valid", `{"approval":{"nonce":"n"},"signature":"00"}`, true},
		{"trailing", `{"approval":{}} {"signature":"00"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var raw json.RawMessage
			dec := json.NewDecoder(bytes.NewBufferString(tc.body))
			err := decodeNoTrailingTokens(dec, &raw)
			if err == nil {
				err = rejectDuplicateJSONMembers5358(raw)
			}
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v err=%v", tc.valid, err)
			}
		})
	}
	// Verify that an invalid request never reaches a configured but fake
	// durable store. The disabled setting must fail closed even before parsing.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewBufferString(`{"approval":{},"approval":{}}`))
	req.Header.Set("Authorization", "Bearer admin5358")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	NewHandler(deps).ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled status=%d", rec.Code)
	}
}
