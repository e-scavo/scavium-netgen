package frontend

import (
	"bytes"
	"crypto/sha256"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// The Phase30 public-asset gate pins the exact DEV faucet.js bytes.
// This test proves the embedded handler serves those bytes, not index.html
// or an alternate asset built from a different source tree.
func TestPhase30PublicFaucetJSMatchesSource6518(t *testing.T) {
	source, err := os.ReadFile("web/static/faucet.js")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/static/faucet.js", nil)
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	if !bytes.Equal(rec.Body.Bytes(), source) {
		t.Fatalf("embedded asset differs from repo source: embedded=%x source=%x", sha256.Sum256(rec.Body.Bytes()), sha256.Sum256(source))
	}
}
