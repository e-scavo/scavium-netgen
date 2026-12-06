package frontend

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The deployed Go binary must embed the exact public historical-claim controls.
// This is an offline file-server check; it never submits a faucet claim.
func TestPublicExistingClaimEmbeddedHTML6524(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("public index HTTP %d", rec.Code)
	}
	for _, needle := range [][]byte{
		[]byte(`id="existing-claim-id"`),
		[]byte(`id="btn-existing-claim"`),
		[]byte(`id="address-history-list"`),
		[]byte(`id="claim-result"`),
		[]byte(`tabindex="-1"`),
	} {
		if !bytes.Contains(rec.Body.Bytes(), needle) {
			t.Fatalf("public embedded page missing %s", needle)
		}
	}
}
