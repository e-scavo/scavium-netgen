package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func baseAccountingArgs6568(path string) []string {
	return []string{"--database", path, "--claim-id", "claim-test-6568", "--tx-hash", "0x0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef", "--chain-id", "1987374788", "--rpc-primary", "https://first.example.invalid", "--rpc-secondary", "https://second.example.invalid"}
}

func TestIter6568AccountingCLIRequiresExplicitSafeInputs(t *testing.T) {
	for _, tc := range []struct {
		name string
		more []string
	}{
		{"same-node", []string{"--rpc-secondary", "https://first.example.invalid/another-path"}},
		{"credentials", []string{"--rpc-primary", "https://secret:password@first.example.invalid"}},
		{"fragment", []string{"--rpc-secondary", "https://second.example.invalid/#fragment"}},
		{"invalid-hash", []string{"--tx-hash", "0x01"}},
		{"zero-depth", []string{"--min-confirmations", "0"}},
		{"overflow-depth", []string{"--min-confirmations", "18446744073709551615"}},
		{"missing-operator", []string{"--apply-plan-sha256", strings.Repeat("a", 64)}},
		{"operator-without-apply", []string{"--operator", "test"}},
		{"invalid-digest", []string{"--apply-plan-sha256", strings.Repeat("z", 64), "--operator", "test"}},
		{"excessive-timeout", []string{"--timeout", "11m"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "absent.sqlite")
			calls := 0
			dial := func(context.Context, string) (readOnlyAccountingConnection6568, error) {
				calls++
				return nil, errors.New("must not dial")
			}
			args := append(baseAccountingArgs6568(path), tc.more...)
			var output bytes.Buffer
			if err := runAccounting6568(context.Background(), args, &output, dial); err == nil {
				t.Fatal("unsafe CLI input accepted")
			}
			if calls != 0 {
				t.Fatal("invalid arguments reached RPC")
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("invalid command created database", err)
			}
		})
	}
}

func TestIter6568AccountingCLIDefaultPlanNeverMigratesOrOverwritesReport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "current.sqlite")
	store, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.Close(); err != nil {
		t.Fatal(err)
	}
	report := filepath.Join(dir, "evidence.json")
	if err = os.WriteFile(report, []byte("preserve evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	calls := 0
	dial := func(context.Context, string) (readOnlyAccountingConnection6568, error) {
		calls++
		return nil, errors.New("endpoint contains private URL")
	}
	var output bytes.Buffer
	args := append(baseAccountingArgs6568(path), "--report-file", report)
	if err = runAccounting6568(context.Background(), args, &output, dial); err == nil {
		t.Fatal("existing report overwritten")
	}
	if calls != 0 {
		t.Fatal("report collision reached RPC")
	}
	contents, err := os.ReadFile(report)
	if err != nil || string(contents) != "preserve evidence" {
		t.Fatal("evidence changed", err)
	}
	err = runAccounting6568(context.Background(), baseAccountingArgs6568(path), &output, dial)
	if err == nil || calls != 1 || strings.Contains(err.Error(), "private URL") {
		t.Fatal("RPC failure was not sanitized", err)
	}
	// This verifies the default path selected the strict read-only open. The
	// store-level test exercises the same function and rejects UPDATE itself.
	readOnly, err := sqlite.OpenAccountingRepair6568(context.Background(), path, false)
	if err != nil {
		t.Fatal(err)
	}
	defer readOnly.Close()
	if err = readOnly.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestIter6568AccountingCLIHelpIsReadOnly(t *testing.T) {
	var output bytes.Buffer
	err := runAccounting6568(context.Background(), []string{"--help"}, &output, func(context.Context, string) (readOnlyAccountingConnection6568, error) {
		t.Fatal("help reached RPC")
		return nil, nil
	})
	if err != nil || !strings.Contains(output.String(), "apply-plan-sha256") {
		t.Fatal("help missing explicit apply contract", err)
	}
}
