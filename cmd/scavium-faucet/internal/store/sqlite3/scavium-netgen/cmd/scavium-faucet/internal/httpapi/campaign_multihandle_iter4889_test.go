package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"sync"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4889: independent SQLite connections and admin service instances must
// converge on a single durable keyed campaign update, not one audit per worker.
func TestCampaign4889IndependentHandlesConcurrentKeyedUpdate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared4889.db")
	first, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(first), nil, "")
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"shared4889","name":"Original","scope":"public","enabled":true}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	create.ServeHTTP(w, r)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	handlers := []http.HandlerFunc{
		handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(first), nil, "", "/api/v1/admin/campaigns/"),
		handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(second), nil, "", "/api/v1/admin/campaigns/"),
	}
	statuses := make([]int, len(handlers))
	bodies := make([]string, len(handlers))
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i, h := range handlers {
		wg.Add(1)
		go func(i int, h http.HandlerFunc) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/campaigns/shared4889", strings.NewReader(`{"id":"shared4889","name":"Updated","scope":"public","enabled":true}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set(idempotencyKeyHeader, "shared4889-key")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			statuses[i] = rec.Code
			bodies[i] = rec.Body.String()
		}(i, h)
	}
	close(start)
	wg.Wait()
	for i, status := range statuses {
		if status != http.StatusOK && (status != http.StatusServiceUnavailable || !strings.Contains(bodies[i], "campaign_update_uncertain")) {
			t.Fatalf("worker %d unexpected status=%d body=%s", i, status, bodies[i])
		}
		if status == http.StatusServiceUnavailable {
			// A concurrent SQLite writer can make the outcome temporarily uncertain.
			// The contract is safe recovery using exactly the original request key.
			recovered := false
			for attempt := 0; attempt < 10; attempt++ {
				time.Sleep(10 * time.Millisecond)
				req := httptest.NewRequest(http.MethodPut, "/api/v1/admin/campaigns/shared4889", strings.NewReader(`{"id":"shared4889","name":"Updated","scope":"public","enabled":true}`))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set(idempotencyKeyHeader, "shared4889-key")
				rec := httptest.NewRecorder()
				handlers[i].ServeHTTP(rec, req)
				if rec.Code == http.StatusOK {
					recovered = true
					break
				}
				if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "campaign_update_uncertain") {
					t.Fatalf("retry %d: %d %s", i, rec.Code, rec.Body.String())
				}
			}
			if !recovered {
				t.Fatalf("worker %d did not recover keyed replay", i)
			}
		}
	}
	stored, err := second.GetCampaign(context.Background(), "shared4889")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Name != "Updated" {
		t.Fatalf("persisted: %+v", stored)
	}
	audits, err := second.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 2 {
		t.Fatalf("expected create and one update audit, got %d: %+v", len(audits), audits)
	}
}

// Iter4890: after a commit by another service instance, an old update receipt
// must not resurrect a disabled campaign. The final state and audit count
// remain durable across a third independent SQLite connection.
func TestCampaign4890CrossHandleStaleUpdateAfterDisable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shared4890.db")
	a, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	b, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	svcA := admin.NewSQLiteReadAdminService(a)
	svcB := admin.NewSQLiteReadAdminService(b)
	collection := handleAdminCampaigns(svcA, nil, "")
	itemA := handleAdminCampaignDispatch(svcA, nil, "", "/api/v1/admin/campaigns/")
	itemB := handleAdminCampaignDispatch(svcB, nil, "", "/api/v1/admin/campaigns/")
	send := func(h http.HandlerFunc, method, url, body, key string, want int, code string) {
		t.Helper()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			r.Header.Set(idempotencyKeyHeader, key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || (code != "" && !strings.Contains(w.Body.String(), code)) {
			t.Fatalf("%s %s: %d %s want %d %s", method, url, w.Code, w.Body.String(), want, code)
		}
	}
	send(collection, "POST", "/api/v1/admin/campaigns", `{"id":"shared4890","name":"Original","scope":"public","enabled":true}`, "", 201, "")
	url := "/api/v1/admin/campaigns/shared4890"
	updated := `{"id":"shared4890","name":"Updated","scope":"public","enabled":true}`
	send(itemA, "PUT", url, updated, "update4890", 200, "")
	send(itemB, "POST", url+"/disable", "", "disable4890", 200, "")
	send(itemA, "PUT", url, updated, "update4890", 409, "campaign_update_superseded")
	send(itemB, "POST", url+"/disable", "", "disable4890", 200, "")
	c, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	got, err := c.GetCampaign(context.Background(), "shared4890")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Name != "Updated" {
		t.Fatalf("stale replay changed persisted campaign: %+v", got)
	}
	audits, err := c.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("expected create/update/disable only, got %d: %+v", len(audits), audits)
	}
}
