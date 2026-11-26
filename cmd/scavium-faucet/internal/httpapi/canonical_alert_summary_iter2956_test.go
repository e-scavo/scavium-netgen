package httpapi

import (
	"context"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"strings"
	"testing"
)

type summaryReader2956 struct {
	alertReader2952
	calls int
}

func (s *summaryReader2956) CanonicalAlertSummary2956(context.Context) (sqlite.CanonicalAlertSummary2956, error) {
	s.calls++
	return sqlite.CanonicalAlertSummary2956{Active: 2, Resolved: 3, Total: 5}, nil
}
func TestCanonicalAlertSummary2956AdminAuthenticationAndReadOnly(t *testing.T) {
	reader := &summaryReader2956{}
	handler := NewHandler(Dependencies{AdminToken: "valid-admin-token-2956", CanonicalAlertReader: reader})
	for _, tc := range []struct {
		method, auth string
		want         int
	}{
		{"GET", "", 401}, {"GET", "Bearer wrong", 401}, {"POST", "Bearer valid-admin-token-2956", 405}, {"GET", "Bearer valid-admin-token-2956", 200},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1/admin/canonical-alerts/summary", nil)
		if tc.auth != "" {
			req.Header.Set("Authorization", tc.auth)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("%s %s: %d want %d body %s", tc.method, tc.auth, w.Code, tc.want, w.Body.String())
		}
		if tc.want == 200 && !strings.Contains(w.Body.String(), `"active":2`) {
			t.Fatalf("summary body %s", w.Body.String())
		}
	}
	if reader.calls != 1 {
		t.Fatalf("unauthorized call reached store: %d", reader.calls)
	}
}
