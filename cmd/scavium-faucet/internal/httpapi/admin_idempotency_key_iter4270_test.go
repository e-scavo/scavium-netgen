package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdmin4270RejectAmbiguousKeysBeforeMutation(t *testing.T) {
	for _, key := range []string{"first,second", "first second", "first\tsecond", "first\nsecond", "é", "a\x7fb", "  valid-4270  ", strings.Repeat("a", 129)} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/mode", strings.NewReader(`{"mode":"paused"}`))
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		_, present, valid := claimControlKey4247(rec, req)
		if !present || valid || rec.Code != http.StatusBadRequest {
			t.Fatalf("key=%q present=%v valid=%v status=%d", key, present, valid, rec.Code)
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/mode", nil)
	req.Header.Set("Idempotency-Key", "valid-4270")
	rec := httptest.NewRecorder()
	key, present, valid := claimControlKey4247(rec, req)
	if !present || !valid || key != "valid-4270" {
		t.Fatalf("valid key=%q present=%v valid=%v", key, present, valid)
	}
}
