package sqlite

import (
	"context"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

func TestRuntimePolicy4570RequiresLiveStoreAndContext(t *testing.T) {
	s := openTempStore(t)
	defer s.Close()
	var missing *Store
	for _, st := range []*Store{s, missing} {
		if err := st.SetRuntimePolicy(nil, domain.RuntimePolicy{}); err == nil {
			t.Fatal("set accepted nil context/store")
		}
		if err := st.ClearRuntimePolicy(nil); err == nil {
			t.Fatal("clear accepted nil context/store")
		}
	}
	if err := missing.SetRuntimePolicy(context.Background(), domain.RuntimePolicy{}); err == nil {
		t.Fatal("set accepted nil store")
	}
	if err := missing.ClearRuntimePolicy(context.Background()); err == nil {
		t.Fatal("clear accepted nil store")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.SetRuntimePolicy(canceled, domain.RuntimePolicy{}); err != context.Canceled {
		t.Fatalf("set canceled = %v", err)
	}
	if err := s.ClearRuntimePolicy(canceled); err != context.Canceled {
		t.Fatalf("clear canceled = %v", err)
	}
}
