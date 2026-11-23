package chain

import (
	"context"
	"testing"
)

// Iter2128-2129: direct authority checks and receipt-fence preflight must
// reject absent receivers/stores rather than panic or accept a typed-nil
// interface. The production Run path has independent dependency checks.
func TestWatcher2129DirectAuthorityRejectsNilReceiver(t *testing.T) {
	var w *Watcher
	if err := w.verifySafety612(context.Background()); err == nil {
		t.Fatal("nil receiver accepted by ownership guard")
	}
	if err := w.requireReceiptStore2074(); err == nil {
		t.Fatal("nil receiver accepted by receipt preflight")
	}
}

func TestWatcher2129ReceiptFenceRejectsNilStore(t *testing.T) {
	w := &Watcher{}
	if err := w.requireReceiptStore2074(); err == nil {
		t.Fatal("nil store accepted by receipt preflight")
	}
	w.requireReceiptFence642 = true
	if err := w.requireReceiptStore2074(); err == nil {
		t.Fatal("nil store accepted with required receipt fence")
	}
}
