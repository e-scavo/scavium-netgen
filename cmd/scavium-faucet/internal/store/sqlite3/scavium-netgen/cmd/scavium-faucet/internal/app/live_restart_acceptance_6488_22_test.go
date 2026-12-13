package app

import (
	"context"
	"database/sql"
	"math/big"
	"path/filepath"
	"scavium-netgen/cmd/scavium-faucet/internal/testfixture"
	"strings"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/config"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
	"scavium-netgen/cmd/scavium-faucet/internal/worker"

	"github.com/ethereum/go-ethereum/common"
)

// panicSender6488_22 makes any unintended post-restart payout a test failure.
// This sender is NEVER backed by an RPC client or a signer.
type panicSender6488_22 struct{}

func (panicSender6488_22) Send(context.Context, domain.Claim) (domain.Transaction, error) {
	panic("post-restart worker attempted to broadcast a historical payout")
}

// 6488.22 exercises the operationally observed combination on ONE real
// migrated SQLite database: two operator quarantines and a confirmed native
// payout. It simulates application restarts by closing/reopening the store and
// entering the actual startup + worker-poll recovery gates. No RPC broadcast,
// chain mutation, or live wallet is involved.
func TestLiveRestart6488_22ConfirmedPayoutWithTwoQuarantines(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart-6488-22.db")
	s, err := testfixture.Open(t, path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Hour)
	sender := common.HexToAddress("0x5FA808aD3C53c8b7554bcc033F0e10c2b039bBD4")
	recipients := []common.Address{
		common.HexToAddress("0xDd8889b868eDb8f11559f408AeCF923fbf78429A"),
		common.HexToAddress("0x17B7f716Ad269fA2aeCBBe0ED3fB858f892A0639"),
	}
	quarantinedIDs := []string{"restart-quarantine-first-6488-22", "restart-quarantine-second-6488-22"}
	for i, addr := range recipients {
		id := quarantinedIDs[i]
		claim := domain.Claim{ID: id, Address: addr, TokenID: "native", AmountWei: big.NewInt(1),
			Status: domain.ClaimStatusSending, CreatedAt: now, UpdatedAt: now}
		if _, err := s.CreateClaim(ctx, claim); err != nil {
			t.Fatalf("seed sending %s: %v", id, err)
		}
		if err := s.QuarantineUnknownSending6488_16(ctx, sqlite.OperatorSendingQuarantine6488_16{
			ClaimID: id, Recipient: addr.Hex(), SenderAddress: sender.Hex(), ChainID: 31337,
			OriginalUpdatedAt: now.Format(time.RFC3339Nano), OperatorID: "restart-test-operator",
			EvidenceSHA256: strings.Repeat("a", 64), BackupSHA256: strings.Repeat("b", 64),
		}); err != nil {
			t.Fatalf("quarantine %s: %v", id, err)
		}
	}

	const paidID = "restart-confirmed-native-6488-22"
	paidTo := common.HexToAddress("0xC59cb44013B6671fe4d11A4257053d944Caa5aBB")
	if _, err := s.CreateClaim(ctx, domain.Claim{ID: paidID, Address: paidTo, TokenID: "native",
		AmountWei: big.NewInt(42), Status: domain.ClaimStatusQueued, CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("seed queued payout: %v", err)
	}
	dequeued, err := s.DequeueBatch(ctx, 10)
	if err != nil || len(dequeued) != 1 || dequeued[0].ID != paidID {
		t.Fatalf("quarantined requests replayed by dequeue: batch=%+v err=%v", dequeued, err)
	}
	txHash := common.HexToHash("0x542a38850eba2c82058cb97d0bab18f06efc3982cb52d7491a81797293121497")
	txNow := time.Now().UTC()
	tx := domain.Transaction{Hash: txHash, From: sender, To: paidTo, ValueWei: big.NewInt(42),
		Status: domain.ClaimStatusSent, CreatedAt: txNow, UpdatedAt: txNow}
	if err := s.Ack(ctx, paidID, tx); err != nil {
		t.Fatalf("record payout: %v", err)
	}
	if err := s.ConfirmObservedTransaction642(ctx, paidID, txHash, 8980223, 21000); err != nil {
		t.Fatalf("confirm payout: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	for restart := 0; restart < 3; restart++ {
		reopened, err := sqlite.Open(path)
		if err != nil {
			t.Fatalf("restart=%d: %v", restart, err)
		}
		cfg := config.Defaults()
		cfg.ChainID, cfg.MinConfirmations = 31337, 3
		rpc := emptyCanonicalRPC474{}
		for _, enabled := range []bool{false, true} {
			cfg.WorkerEnabled = enabled
			if err := liveStartupRecovery475(ctx, cfg, reopened, rpc); err != nil {
				t.Fatalf("restart=%d worker=%v startup: %v", restart, enabled, err)
			}
		}
		cfg.WorkerEnabled = true
		canonical, err := liveRecoveryCallback472(cfg, reopened, rpc)
		if err != nil {
			t.Fatal(err)
		}
		if err := liveWorkerRecoveryPreflight2782(cfg, reopened, rpc, canonical)(ctx); err != nil {
			t.Fatalf("restart=%d recovery poll: %v", restart, err)
		}
		// Run the actual worker loop, but cancel only AFTER an entire durable
		// recovery preflight has finished. Cancelling by a tiny wall-clock test
		// timeout halfway through a SQLite transaction would create an artificial
		// fail-stop unrelated to restart or double-payment prevention.
		pollCtx, stopPoll := context.WithTimeout(ctx, 5*time.Second)
		polls := 0
		running := worker.New(reopened, panicSender6488_22{}, worker.Config{
			BatchSize: 10, MaxRetries: 3, PollInterval: 5 * time.Millisecond,
		}, nil).WithConfirmedRecovery422(func(c context.Context) error {
			if err := liveWorkerRecoveryPreflight2782(cfg, reopened, rpc, canonical)(c); err != nil {
				return err
			}
			polls++
			stopPoll()
			return nil
		})
		pollErr := running.Run(pollCtx)
		stopPoll()
		if pollErr != nil || polls != 1 {
			t.Fatalf("restart=%d worker live poll failed: err=%v completed=%d", restart, pollErr, polls)
		}
		if pending, err := reopened.DequeueBatch(ctx, 10); err != nil || len(pending) != 0 {
			t.Fatalf("restart=%d requeued a payout: pending=%+v err=%v", restart, pending, err)
		}
		count, err := reopened.OperatorQuarantineCount6488_16(ctx)
		if err != nil || count != 2 {
			t.Fatalf("restart=%d quarantine count=%d err=%v", restart, count, err)
		}
		for i, id := range quarantinedIDs {
			c, err := reopened.GetClaim(ctx, id)
			if err != nil || c.Status != domain.ClaimStatusPaused {
				t.Fatalf("restart=%d quarantine=%s status=%v err=%v", restart, id, c.Status, err)
			}
			blocked, err := reopened.RecipientQuarantined6488_16(ctx, recipients[i])
			if err != nil || !blocked {
				t.Fatalf("restart=%d recipient %s reopened: %v %v", restart, id, blocked, err)
			}
			if _, err := reopened.CreateClaim(ctx, domain.Claim{ID: id + "-replay", Address: recipients[i],
				TokenID: "native", AmountWei: big.NewInt(1), Status: domain.ClaimStatusQueued,
				CreatedAt: txNow, UpdatedAt: txNow}); err == nil {
				t.Fatalf("restart=%d quarantine recipient %s accepted new queued claim", restart, id)
			}
		}
		c, err := reopened.GetClaim(ctx, paidID)
		if err != nil || c.Status != domain.ClaimStatusConfirmed {
			t.Fatalf("restart=%d confirmed claim mutated status=%v err=%v", restart, c.Status, err)
		}
		db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
		if err != nil {
			t.Fatal(err)
		}
		var hash, state string
		var block int64
		err = db.QueryRowContext(ctx, `SELECT tx_hash,status,block_number FROM transactions WHERE request_id=?`, paidID).Scan(&hash, &state, &block)
		db.Close()
		if err != nil || !strings.EqualFold(hash, txHash.Hex()) || state != "confirmed" || block != 8980223 {
			t.Fatalf("restart=%d confirmed transaction changed: %s %s %d err=%v", restart, hash, state, block, err)
		}
		if err := reopened.Close(); err != nil {
			t.Fatal(err)
		}
	}

	// A NEW unsigned, ambiguous reservation is not covered by the two
	// previous operator decisions. A restarted process must stop rather than
	// treating those quarantines or a successful historic payout as permission
	// to reuse a nonce, requeue a claim, or perform a speculative broadcast.
	strandedID := "restart-new-unknown-sending-6488-22"
	withStranded, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := withStranded.CreateClaim(ctx, domain.Claim{
		ID: strandedID, Address: common.HexToAddress("0x1111111111111111111111111111111111111111"),
		TokenID: "native", AmountWei: big.NewInt(1), Status: domain.ClaimStatusSending,
		CreatedAt: txNow, UpdatedAt: txNow,
	}); err != nil {
		t.Fatalf("seed distinct stranded reservation: %v", err)
	}
	if err := withStranded.Close(); err != nil {
		t.Fatal(err)
	}
	blockedStore, err := sqlite.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer blockedStore.Close()
	cfg := config.Defaults()
	cfg.ChainID, cfg.MinConfirmations = 31337, 3
	rpc := emptyCanonicalRPC474{}
	for _, enabled := range []bool{false, true} {
		cfg.WorkerEnabled = enabled
		if err := liveStartupRecovery475(ctx, cfg, blockedStore, rpc); err == nil {
			t.Fatalf("enabled=%v: restart accepted NEW unknown sending reservation", enabled)
		}
	}
	cfg.WorkerEnabled = true
	canonical, err := liveRecoveryCallback472(cfg, blockedStore, rpc)
	if err != nil {
		t.Fatal(err)
	}
	if err := liveWorkerRecoveryPreflight2782(cfg, blockedStore, rpc, canonical)(ctx); err == nil {
		t.Fatal("worker poll accepted NEW unknown sending reservation")
	}
	if c, err := blockedStore.GetClaim(ctx, strandedID); err != nil || c.Status != domain.ClaimStatusSending {
		t.Fatalf("blocked restart mutated uncertain reservation: %+v %v", c, err)
	}
	if c, err := blockedStore.GetClaim(ctx, paidID); err != nil || c.Status != domain.ClaimStatusConfirmed {
		t.Fatalf("blocked restart mutated confirmed payout: %+v %v", c, err)
	}
	if count, err := blockedStore.OperatorQuarantineCount6488_16(ctx); err != nil || count != 2 {
		t.Fatalf("blocked restart changed previous quarantines: count=%d err=%v", count, err)
	}
}
