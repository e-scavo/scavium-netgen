package httpapi

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"scavium-netgen/cmd/scavium-faucet/internal/revocationauthority"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/admin"
)

// A reader that exposes whether an already canceled request was processed.
type sentinelApprovalReader5457 struct{ reads int }

func (s *sentinelApprovalReader5457) Read(p []byte) (int, error) {
	s.reads++
	return 0, errors.New("body must not be read after cancellation")
}
func (s *sentinelApprovalReader5457) Close() error { return nil }

func TestVerifiedRevocation5457CanceledDoesNotConsumeBody(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5457", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	reader := &sentinelApprovalReader5457{}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", io.NopCloser(reader)).WithContext(ctx)
	r.Header.Set("Authorization", "Bearer admin5457")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || reader.reads != 0 || store.calls != 0 {
		t.Fatalf("status=%d reads=%d calls=%d body=%s", w.Code, reader.reads, store.calls, w.Body.String())
	}
}

func TestVerifiedRevocation5458NilBodyIsBadRequest(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5458", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", strings.NewReader(""))
	r.Body = nil
	r.Header.Set("Authorization", "Bearer admin5458")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest || store.calls != 0 {
		t.Fatalf("status=%d calls=%d body=%s", w.Code, store.calls, w.Body.String())
	}
}

// A body may cancel its context while decoding. The preflight check cannot
// replace the post-signature guard that prevents the store mutation.
type cancelOnReadApproval5459 struct {
	reader   io.Reader
	cancel   context.CancelFunc
	canceled bool
}

func (r *cancelOnReadApproval5459) Read(dst []byte) (int, error) {
	n, err := r.reader.Read(dst)
	if n > 0 && !r.canceled {
		r.cancel()
		r.canceled = true
	}
	return n, err
}
func (r *cancelOnReadApproval5459) Close() error { return nil }

func TestVerifiedRevocation5459CancellationDuringBodyRead(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	approval := revocationauthority.Authorization{
		TokenID: "cancel5459", ChainID: 31337, ExpectedVersion: "2026-01-01T00:00:00Z",
		CurrentAuthority: "0x1111111111111111111111111111111111111111", Actor: "security5459",
		Reason: "approved incident response", Nonce: "nonce5459", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Minute),
	}
	digest, err := revocationauthority.Digest(approval)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(map[string]any{"approval": approval, "signature": hex.EncodeToString(ed25519.Sign(priv, digest[:]))})
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5459", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &cancelOnReadApproval5459{reader: bytes.NewReader(payload), cancel: cancel}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", io.NopCloser(body)).WithContext(ctx)
	r.Header.Set("Authorization", "Bearer admin5459")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || !body.canceled || store.calls != 0 {
		t.Fatalf("status=%d canceled=%v calls=%d body=%s", w.Code, body.canceled, store.calls, w.Body.String())
	}
	// The failed request did not consume an approval in the fake store.
	retry := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", bytes.NewReader(payload))
	retry.Header.Set("Authorization", "Bearer admin5459")
	retry.Header.Set("Content-Type", "application/json")
	success := httptest.NewRecorder()
	h.ServeHTTP(success, retry)
	if success.Code != http.StatusOK || store.calls != 1 {
		t.Fatalf("retry status=%d calls=%d body=%s", success.Code, store.calls, success.Body.String())
	}
}

// A reader can cancel the request after returning just a partial body. The
// handler must not report it as a client JSON error or access the store.
func TestVerifiedRevocation5463CancelDuringTruncatedBody(t *testing.T) {
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	store := &forbiddingRevocationStore5411{}
	h := NewHandler(Dependencies{AdminService: admin.NewInMemoryAdminService(), AdminToken: "admin5463", ExtraordinaryApproverKey: pub, ExtraordinaryChainID: 31337, ExtraordinaryRevocationStore: store})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &cancelOnReadApproval5459{reader: strings.NewReader(`{"approval":{"actor":"partial`), cancel: cancel}
	r := httptest.NewRequest(http.MethodPost, "/api/v1/admin/verified-revocation", io.NopCloser(body)).WithContext(ctx)
	r.Header.Set("Authorization", "Bearer admin5463")
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusServiceUnavailable || !body.canceled || store.calls != 0 {
		t.Fatalf("status=%d canceled=%v calls=%d body=%s", w.Code, body.canceled, store.calls, w.Body.String())
	}
}
