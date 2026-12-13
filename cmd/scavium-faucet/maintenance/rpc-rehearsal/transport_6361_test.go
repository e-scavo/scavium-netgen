package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRPCRehearsalNeverFollowsRedirect6361(t *testing.T) {
	target := server6354(t, validFake6354())
	moved := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer moved.Close()
	_, err := runRehearsal(context.Background(), http.DefaultClient, moved.URL, "", 123, 3)
	if !errors.Is(err, ErrRPCUnavailable) {
		t.Fatalf("redirect was accepted or not reported unavailable: %v", err)
	}
}
