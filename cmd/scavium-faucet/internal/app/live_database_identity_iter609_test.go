//go:build linux

package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLiveDatabaseIdentity607RejectsReplacementAndHardlink(t *testing.T) {
	for _, scenario := range []string{"replace", "hardlink", "remove"} {
		t.Run(scenario, func(t *testing.T) {
			dir := t.TempDir()
			db := filepath.Join(dir, "faucet.sqlite")
			if err := os.WriteFile(db, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			lock, err := acquireLiveSenderLock582(db)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			if err := lock.BindLiveDatabaseIdentity607(); err != nil {
				t.Fatal(err)
			}
			if err := lock.VerifyLiveDatabaseIdentity608(); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "replace":
				if err := os.Rename(db, db+".old"); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(db, []byte("replacement"), 0600); err != nil {
					t.Fatal(err)
				}
			case "hardlink":
				if err := os.Link(db, db+".alias"); err != nil {
					t.Fatal(err)
				}
			case "remove":
				if err := os.Remove(db); err != nil {
					t.Fatal(err)
				}
			}
			if err := lock.VerifyLiveDatabaseIdentity608(); err == nil {
				t.Fatal("accepted unsafe database identity")
			}
		})
	}
}

func TestLiveDatabaseIdentity608RequiresBinding(t *testing.T) {
	db := filepath.Join(t.TempDir(), "new.sqlite")
	lock, err := acquireLiveSenderLock582(db)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err := lock.VerifyLiveDatabaseIdentity608(); err == nil || !strings.Contains(err.Error(), "not bound") {
		t.Fatalf("unexpected: %v", err)
	}
	if err := os.WriteFile(db, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := lock.BindLiveDatabaseIdentity607(); err != nil {
		t.Fatal(err)
	}
	if err := lock.VerifyLiveDatabaseIdentity608(); err != nil {
		t.Fatal(err)
	}
}
