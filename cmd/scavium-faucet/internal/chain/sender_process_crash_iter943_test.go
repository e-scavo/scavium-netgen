package chain

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// fileJournal943 is a test-only durable witness. It does not replace the
// production SQLite journal; its purpose is to prove the real EthSender.Send
// reaches the broadcast boundary only after signed bytes are on disk.
type fileJournal943 struct{ path string }

func (j *fileJournal943) PrepareSignedTransaction(_ context.Context, _ string, hash common.Hash, raw []byte, _ uint64, _ common.Address, _ int64) error {
	tx := new(types.Transaction)
	if err := tx.UnmarshalBinary(raw); err != nil {
		return err
	}
	if tx.Hash() != hash {
		return errors.New("signed journal hash mismatch")
	}
	f, err := os.OpenFile(j.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if _, err = f.Write(raw); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

type crashAtBroadcast943 struct {
	*pendingNonceFixture504
	witness string
}

func (c *crashAtBroadcast943) SendTransaction(_ context.Context, tx *types.Transaction) error {
	raw, err := os.ReadFile(c.witness)
	if err != nil {
		os.Exit(71)
	}
	saved := new(types.Transaction)
	if saved.UnmarshalBinary(raw) != nil || saved.Hash() != tx.Hash() {
		os.Exit(72)
	}
	// This marker models the RPC boundary; no network transaction is submitted.
	if os.WriteFile(c.witness+".entered", []byte(tx.Hash().Hex()), 0600) != nil {
		os.Exit(73)
	}
	os.Exit(0) // hard termination inside the production sender call
	return nil
}

func TestSender943CrashInsideProductionSendAfterDurablePreparation(t *testing.T) {
	dir := t.TempDir()
	journalPath := filepath.Join(dir, "signed.tx")
	cmd := exec.Command(os.Args[0], "-test.run=^TestSender943ChildHelper$")
	cmd.Env = append(os.Environ(), "SCAVIUM_943_CHILD=yes", "SCAVIUM_943_DIR="+dir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child failed: %v: %s", err, output)
	}
	raw, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	tx := new(types.Transaction)
	if err := tx.UnmarshalBinary(raw); err != nil {
		t.Fatal(err)
	}
	marker, err := os.ReadFile(journalPath + ".entered")
	if err != nil {
		t.Fatal(err)
	}
	if string(marker) != tx.Hash().Hex() {
		t.Fatalf("RPC boundary hash differs from persisted tx: %s != %s", marker, tx.Hash())
	}
	if tx.Nonce() != 47 || !tx.Protected() || tx.ChainId().Int64() != 31337 {
		t.Fatalf("unexpected persisted transaction: nonce=%d chain=%s", tx.Nonce(), tx.ChainId())
	}
	// A fresh sender must not be started blindly while this evidence is unresolved.
	// The production startup reconciliation is exercised separately by SQLite tests.

}

func TestSender943ChildHelper(t *testing.T) {
	if os.Getenv("SCAVIUM_943_CHILD") != "yes" {
		return
	}
	path := filepath.Join(os.Getenv("SCAVIUM_943_DIR"), "signed.tx")
	client := &crashAtBroadcast943{pendingNonceFixture504: &pendingNonceFixture504{fakeClient: &fakeClient{chainID: 31337}, pending: 47}, witness: path}
	sender := NewEthSender(client, &fakeSigner{}, 31337, GasPolicy{})
	sender.SetJournal(&fileJournal943{path: path})
	sender.RequireDurableLiveSafety()
	_, _ = sender.Send(context.Background(), fakeClaim())
	os.Exit(74)
}
