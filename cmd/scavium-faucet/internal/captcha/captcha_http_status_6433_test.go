package captcha

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPVerifier6433NeverAcceptsFailureHTTPStatus(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusTooManyRequests, http.StatusServiceUnavailable} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"success":true}`))
			}))
			defer provider.Close()
			decision, err := NewHTTPVerifier(provider.URL, "fixture-secret").Verify(context.Background(), "fixture-token", "198.51.100.40")
			if err == nil || decision.Passed {
				t.Fatalf("HTTP %d improperly accepted: decision=%+v err=%v", status, decision, err)
			}
		})
	}
}
