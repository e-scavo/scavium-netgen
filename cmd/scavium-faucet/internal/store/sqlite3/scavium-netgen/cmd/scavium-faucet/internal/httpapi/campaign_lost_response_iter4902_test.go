package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

// Iter4902: the client never receives the successful response after a durable
// commit. A fresh OS process must recover the receipt with the same key,
// without repeating the mutation or its audit. This simulates transport loss,
// not a crash inside SQLite's commit implementation.
func TestCampaign4902LostResponseWorker(t *testing.T) {
	mode := os.Getenv("SCAVIUM_4902_MODE")
	if mode == "" {
		return
	}
	db, err := sqlite.Open(os.Getenv("SCAVIUM_4902_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	method, path, body, key := http.MethodPut, "/api/v1/admin/campaigns/lost4902", `{"id":"lost4902","name":"Changed","scope":"public","enabled":true}`, "lost4902-update"
	if mode == "disable" {
		method, path, body, key = http.MethodPost, path+"/disable", "", "lost4902-disable"
	}
	if os.Getenv("SCAVIUM_4903_REPLAY") == "1" {
		path = strings.Replace(path, "lost4902", "crash4903", 1)
		body = strings.ReplaceAll(body, "lost4902", "crash4903")
		key = strings.Replace(key, "lost4902", "crash4903", 1)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(idempotencyKeyHeader, key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s replay: %d %s", mode, rec.Code, rec.Body.String())
	}
}

func TestCampaign4902LostPostcommitResponsesRecoverAcrossProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lost-response.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"lost4902","name":"Original","scope":"public","enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	create.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	for _, mode := range []string{"update", "disable"} {
		method, endpoint, body, key := http.MethodPut, "/api/v1/admin/campaigns/lost4902", `{"id":"lost4902","name":"Changed","scope":"public","enabled":true}`, "lost4902-update"
		if mode == "disable" {
			method, endpoint, body, key = http.MethodPost, endpoint+"/disable", "", "lost4902-disable"
		}
		h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
		request := httptest.NewRequest(method, endpoint, strings.NewReader(body))
		if body != "" {
			request.Header.Set("Content-Type", "application/json")
		}
		request.Header.Set(idempotencyKeyHeader, key)
		// Deliberately discard the response: the caller sees an unknown outcome.
		lost := httptest.NewRecorder()
		h.ServeHTTP(lost, request)
		if lost.Code != http.StatusOK {
			t.Fatalf("%s commit: %d %s", mode, lost.Code, lost.Body.String())
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4902LostResponseWorker$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_4902_MODE="+mode, "SCAVIUM_4902_DB="+path)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s recovery: %v\n%s", mode, err, output)
		}
		db, err = sqlite.Open(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	defer db.Close()
	campaign, err := db.GetCampaign(context.Background(), "lost4902")
	if err != nil || campaign.Enabled || campaign.Name != "Changed" {
		t.Fatalf("unexpected durable campaign: %+v %v", campaign, err)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("expected exactly create/update/disable audits, got %d: %+v", len(audits), audits)
	}
}

// Iter4903: a worker process terminates immediately after its handler has
// committed, before reporting success to its caller. The parent starts a
// different process to replay the same key and verifies the durable audit.
func TestCampaign4903CommitThenExitWorker(t *testing.T) {
	mode := os.Getenv("SCAVIUM_4903_MODE")
	if mode == "" {
		return
	}
	db, err := sqlite.Open(os.Getenv("SCAVIUM_4903_DB"))
	if err != nil {
		t.Fatal(err)
	}
	h := handleAdminCampaignDispatch(admin.NewSQLiteReadAdminService(db), nil, "", "/api/v1/admin/campaigns/")
	method, endpoint, body, key := http.MethodPut, "/api/v1/admin/campaigns/crash4903", `{"id":"crash4903","name":"Changed","scope":"public","enabled":true}`, "crash4903-update"
	if mode == "disable" {
		method, endpoint, body, key = http.MethodPost, endpoint+"/disable", "", "crash4903-disable"
	}
	req := httptest.NewRequest(method, endpoint, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set(idempotencyKeyHeader, key)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("commit: %d %s", rec.Code, rec.Body.String())
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	os.Exit(0) // Simulate process death after the durable commit, before acknowledgment.
}

func TestCampaign4903ProcessExitAfterCommitAndReplay(t *testing.T) {
	path := filepath.Join(t.TempDir(), "process-crash.db")
	db, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	create := handleAdminCampaigns(admin.NewSQLiteReadAdminService(db), nil, "")
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/campaigns", strings.NewReader(`{"id":"crash4903","name":"Original","scope":"public","enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	create.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"update", "disable"} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign4903CommitThenExitWorker$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_4903_MODE="+mode, "SCAVIUM_4903_DB="+path)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s process exit: %v\n%s", mode, err, output)
		}
		// A fresh operating-system process recovers the committed receipt.
		cmd = exec.Command(os.Args[0], "-test.run=^TestCampaign4902LostResponseWorker$", "-test.v")
		cmd.Env = append(os.Environ(), "SCAVIUM_4902_MODE="+mode, "SCAVIUM_4902_DB="+path, "SCAVIUM_4903_REPLAY=1")
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s independent replay: %v\n%s", mode, err, output)
		}
	}
	db, err = sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	campaign, err := db.GetCampaign(context.Background(), "crash4903")
	if err != nil || campaign.Enabled || campaign.Name != "Changed" {
		t.Fatalf("durable state: %+v %v", campaign, err)
	}
	audits, err := db.ListAdminAudit(context.Background(), 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(audits) != 3 {
		t.Fatalf("expected 3 audits, got %d: %+v", len(audits), audits)
	}
}
