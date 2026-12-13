package sqlite

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// openFreshDurableTestStore6569_6 is only for the explicitly reviewed first
// opening of an empty behavioral fixture. Migration, upgrade, DSN and first-open
// tests retain Open directly. A second handle and every reopen also retain Open.
// The schema image has run the real migrations once; every fixture receives an
// independent durable copy and the unmodified production Open validations.
func openFreshDurableTestStore6569_6(t *testing.T, path string) (*Store, error) {
	t.Helper()
	created, err := cloneDurableTestSchema6568_1(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, err
	}
	s, err := Open(created)
	if err != nil {
		return nil, err
	}
	if err := durableFixturePragmas6568_1(s.db); err != nil {
		_ = s.Close()
		return nil, err
	}
	t.Cleanup(func() { _ = s.Close() })
	return s, nil
}

func TestFreshDurableFixture6569_6IndependentFilesAndRuntimeReopen(t *testing.T) {
	pathA := filepath.Join(t.TempDir(), "schema.sqlite")
	pathB := filepath.Join(t.TempDir(), "schema.sqlite")
	a, err := openFreshDurableTestStore6569_6(t, pathA)
	if err != nil {
		t.Fatal(err)
	}
	b, err := openFreshDurableTestStore6569_6(t, pathB)
	if err != nil {
		t.Fatal(err)
	}
	infoA, err := os.Stat(pathA)
	if err != nil {
		t.Fatal(err)
	}
	infoB, err := os.Stat(pathB)
	if err != nil || os.SameFile(infoA, infoB) {
		t.Fatalf("fixtures do not own independent files: %v", err)
	}
	claim := testClaim("fixture6569-6")
	if _, err := a.CreateClaim(context.Background(), claim); err != nil {
		t.Fatal(err)
	}
	if _, err := b.GetClaim(context.Background(), claim.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("fixture data leaked to independent schema copy: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(pathA)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if err := durableFixturePragmas6568_1(reopened.db); err != nil {
		t.Fatal(err)
	}
	if got, err := reopened.GetClaim(context.Background(), claim.ID); err != nil || got.ID != claim.ID {
		t.Fatalf("real reopen lost committed fixture state: %+v %v", got, err)
	}
}

func TestFreshDurableFixture6569_6RefusesOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.sqlite")
	s, err := openFreshDurableTestStore6569_6(t, path)
	if err != nil {
		t.Fatal(err)
	}
	claim := testClaim("existing6569-6")
	if _, err := s.CreateClaim(context.Background(), claim); err != nil {
		t.Fatal(err)
	}
	if _, err := openFreshDurableTestStore6569_6(t, path); !errors.Is(err, os.ErrExist) {
		t.Fatalf("existing database must never be replaced: %v", err)
	}
	if got, err := s.GetClaim(context.Background(), claim.ID); err != nil || got.ID != claim.ID {
		t.Fatalf("refused clone modified original fixture: %+v %v", got, err)
	}
}
