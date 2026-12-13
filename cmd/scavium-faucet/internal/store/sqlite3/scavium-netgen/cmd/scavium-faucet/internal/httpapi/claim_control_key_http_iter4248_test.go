package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestClaimControl4248HTTPPersistentReplay(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status domain.ClaimStatus
	}{{"retry", domain.ClaimStatusFailed}, {"cancel", domain.ClaimStatusQueued}} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := testfixture.Open(t, filepath.Join(t.TempDir(), "claim.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			claim := domain.Claim{ID: "claim4248", Address: common.HexToAddress("0xAb5801a7D398351b8bE11C439e05C5B3259aeC9B"), Status: tc.status, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
			if _, err := s.CreateClaim(context.Background(), claim); err != nil {
				t.Fatal(err)
			}
			svc := admin.NewSQLiteReadAdminService(s)
			h := handleAdminQueueDispatch(svc, nil, "", "/api/v1/admin/queue/")
			call := func(id, key string) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/queue/"+tc.name, strings.NewReader(`{"id":"`+id+`"}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Idempotency-Key", key)
				rec := httptest.NewRecorder()
				h(rec, req)
				return rec
			}
			for _, item := range []struct {
				id, key string
				want    int
			}{{"claim4248", "key4248", 200}, {"claim4248", "key4248", 200}, {"other", "key4248", 409}} {
				rec := call(item.id, item.key)
				if rec.Code != item.want {
					t.Fatalf("%s: %d %s", item.id, rec.Code, rec.Body.String())
				}
			}
		})
	}
}
