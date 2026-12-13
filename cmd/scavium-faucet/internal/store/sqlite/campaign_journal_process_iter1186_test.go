package sqlite

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/ethereum/go-ethereum/core/types"
)

// Child checks the exact signed attempt from a separate OS process and resolves
// it using deterministic simulated chain evidence, without rebroadcasting.
func TestCampaign1186ChildRecoverSignedJournal(t *testing.T) {
	if os.Getenv("SCAVIUM_1186_CHILD") != "yes" {
		return
	}
	s, err := Open(os.Getenv("SCAVIUM_1186_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	id := os.Getenv("SCAVIUM_1186_CLAIM")
	var payload []byte
	if err := s.db.QueryRowContext(context.Background(), `SELECT signed_tx FROM signed_transaction_attempts WHERE claim_id=?`, id).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(payload); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SCAVIUM_1189_PAUSE") != "" {
		marker := os.Getenv("SCAVIUM_1189_PAUSE")
		if err := os.WriteFile(marker, []byte(tx.Hash().Hex()), 0600); err != nil {
			t.Fatal(err)
		}
		// Parent deliberately kills this process after it has read and decoded
		// the persisted signed attempt, but before any reconciliation writes.
		for {
			time.Sleep(time.Second)
		}
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpc := &reconciliationRPC86{chainID: 31337, height: 101, header: header, receipt: fundedCampaignReceipt6569_6(t, &tx, header, 65000)}
	if os.Getenv("SCAVIUM_1186_MODE") == "pending" {
		rpc.height = 100
		rpc.receiptErr = ethereum.NotFound
	}
	result, err := s.ReconcileConfirmedSignedTransactions(context.Background(), rpc, 2)
	if os.Getenv("SCAVIUM_1186_MODE") == "pending" {
		if err != nil || result.Resolved != 0 || result.Unresolved != 1 {
			t.Fatalf("pending child %+v %v", result, err)
		}
		return
	}
	if err != nil || result.Resolved != 1 || result.Unresolved != 0 {
		t.Fatalf("child reconciliation %+v: %v", result, err)
	}
	if rpc.sends != 0 {
		t.Fatalf("child rebroadcast %d", rpc.sends)
	}
	claim, err := s.GetClaim(context.Background(), id)
	if err != nil || string(claim.Status) != "confirmed" {
		t.Fatalf("child status %+v %v", claim, err)
	}
}

func recoverCampaign1186InChild(t *testing.T, s *Store, claimID string) {
	t.Helper()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SCAVIUM_1202_KILL_WRITE") == "yes" {
		killCampaign1202UncommittedWriter(t, s, path, claimID)
	}
	if os.Getenv("SCAVIUM_1196_CRASH_WRITE") == "yes" {
		crashCampaign1196UncommittedWriter(t, s, path, claimID)
	}
	if os.Getenv("SCAVIUM_1193_KILL_LEASE") == "yes" {
		killCampaign1193LeaseOwner(t, s, path, claimID)
	}
	if os.Getenv("SCAVIUM_1189_KILL_FIRST") == "yes" {
		killCampaign1189Child(t, s, path, claimID)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1186ChildRecoverSignedJournal$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1186_CHILD=yes", "SCAVIUM_1186_DB="+path, "SCAVIUM_1186_CLAIM="+claimID)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child failed %v: %s", err, output)
	}
	claim, err := s.GetClaim(context.Background(), claimID)
	if err != nil || string(claim.Status) != "confirmed" {
		t.Fatalf("parent status %+v %v", claim, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 0 {
		t.Fatalf("parent unresolved %d %v", count, err)
	}
	// An independent process has already resolved the journal; the original
	// process must see no remaining work and must not broadcast.
	rpc := &reconciliationRPC86{chainID: 31337, height: 101, header: &types.Header{Number: big.NewInt(100)}}
	result, err := s.ReconcileConfirmedSignedTransactions(context.Background(), rpc, 2)
	if err != nil || result.Inspected != 0 || rpc.sends != 0 {
		t.Fatalf("parent replay %+v err=%v sends=%d", result, err, rpc.sends)
	}
}

func TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	tokenID, tokenContract, owner, fundingKey := setupActivationTokenWithFundingSigner6569_6(t, first)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign1186", Name: "Claims lifecycle", TokenID: tokenID, Scope: domain.CampaignScopePublic, OwnerAddress: owner, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	ctx = fundActivationCampaign6569_6(t, first, ctx, campaign, fundingKey)
	makeClaim := func(id string) domain.Claim {
		c := testClaim(id)
		c.TokenID = tokenID
		c.TokenType = domain.TokenTypeERC20
		c.TokenAddress = tokenContract
		c.TokenSymbol = "EXM"
		c.TokenDecimals = 18
		c.CampaignID = campaign.ID
		c.AmountWei = big.NewInt(100)
		return c
	}
	submit := func(id string) (domain.Claim, string, error) {
		c := makeClaim(id)
		created, _, reason, err := second.CreateClaimWithCatalogBudget(ctx, c, "", tokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
		return created, reason, err
	}
	if c, reason, err := submit("claim1186-before"); err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("unverified campaign admitted claim: %+v reason=%q", c, reason)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := first.RevalidateAndEnableToken(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := first.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	created, reason, err := submit("claim1186-valid")
	if err != nil || reason != "" || created.ID != "claim1186-valid" {
		t.Fatalf("verified campaign claim: %+v reason=%q err=%v", created, reason, err)
	}
	revokeVerifiedCampaign5814(t, first, tokenID, campaign.ID)
	c, reason, err := submit("claim1186-revoked")
	if err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("revoked campaign admitted claim: %+v reason=%q", c, reason)
	}
	if _, err := second.GetClaim(ctx, "claim1186-revoked"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoked claim persisted: %v", err)
	}
	if _, err := second.GetClaim(ctx, "claim1186-valid"); err != nil {
		t.Fatalf("previously accepted claim disappeared: %v", err)
	}
	// The accepted queued claim is the only candidate for the payout reservation.
	reserved, err := first.DequeueOneForPayout(ctx)
	if err != nil {
		t.Fatalf("reserve accepted claim: %v", err)
	}
	if len(reserved) != 1 || reserved[0].ID != "claim1186-valid" {
		t.Fatalf("reserved claims: %+v", reserved)
	}
	again, err := second.DequeueOneForPayout(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("duplicate reservation after revocation: %+v err=%v", again, err)
	}

	// The reserved claim is now the exact durable journal owner, not an unrelated
	// manually inserted request. Recovery is performed by the other connection.
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signed := signedCampaign2809ERC20Tx(t, key, tokenContract, reserved[0].Address, reserved[0].AmountWei)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	if err := first.PrepareSignedTransaction(ctx, "claim1186-valid", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	if count, err := second.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
		t.Fatalf("journal not visible across connections: %d %v", count, err)
	}
	recoverCampaign1186InChild(t, first, "claim1186-valid")
}

func TestCampaign1187PendingProcessThenConfirmedProcess(t *testing.T) {
	first := openTempStore(t)
	defer first.Close()
	var path string
	if err := first.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	ctx := context.Background()
	tokenID, tokenContract, owner, fundingKey := setupActivationTokenWithFundingSigner6569_6(t, first)
	now := time.Now().UTC()
	campaign := domain.Campaign{ID: "campaign1187", Name: "Claims lifecycle", TokenID: tokenID, Scope: domain.CampaignScopePublic, OwnerAddress: owner, CreatedAt: now, UpdatedAt: now}
	if _, err := first.CreateCampaign(ctx, campaign); err != nil {
		t.Fatal(err)
	}
	ctx = fundActivationCampaign6569_6(t, first, ctx, campaign, fundingKey)
	makeClaim := func(id string) domain.Claim {
		c := testClaim(id)
		c.TokenID = tokenID
		c.TokenType = domain.TokenTypeERC20
		c.TokenAddress = tokenContract
		c.TokenSymbol = "EXM"
		c.TokenDecimals = 18
		c.CampaignID = campaign.ID
		c.AmountWei = big.NewInt(100)
		return c
	}
	submit := func(id string) (domain.Claim, string, error) {
		c := makeClaim(id)
		created, _, reason, err := second.CreateClaimWithCatalogBudget(ctx, c, "", tokenID, now.Add(-time.Hour), now.Add(time.Hour), nil, campaign.ID, nil, []domain.ClaimStatus{domain.ClaimStatusQueued}, false)
		return created, reason, err
	}
	if c, reason, err := submit("claim1187-before"); err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("unverified campaign admitted claim: %+v reason=%q", c, reason)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := first.RevalidateAndEnableToken(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := first.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	created, reason, err := submit("claim1187-valid")
	if err != nil || reason != "" || created.ID != "claim1187-valid" {
		t.Fatalf("verified campaign claim: %+v reason=%q err=%v", created, reason, err)
	}
	revokeVerifiedCampaign5814(t, first, tokenID, campaign.ID)
	c, reason, err := submit("claim1187-revoked")
	if err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("revoked campaign admitted claim: %+v reason=%q", c, reason)
	}
	if _, err := second.GetClaim(ctx, "claim1187-revoked"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoked claim persisted: %v", err)
	}
	if _, err := second.GetClaim(ctx, "claim1187-valid"); err != nil {
		t.Fatalf("previously accepted claim disappeared: %v", err)
	}
	// The accepted queued claim is the only candidate for the payout reservation.
	reserved, err := first.DequeueOneForPayout(ctx)
	if err != nil {
		t.Fatalf("reserve accepted claim: %v", err)
	}
	if len(reserved) != 1 || reserved[0].ID != "claim1187-valid" {
		t.Fatalf("reserved claims: %+v", reserved)
	}
	again, err := second.DequeueOneForPayout(ctx)
	if err != nil || len(again) != 0 {
		t.Fatalf("duplicate reservation after revocation: %+v err=%v", again, err)
	}

	// The reserved claim is now the exact durable journal owner, not an unrelated
	// manually inserted request. Recovery is performed by the other connection.
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signed := signedCampaign2809ERC20Tx(t, key, tokenContract, reserved[0].Address, reserved[0].AmountWei)
	payload, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	if err := first.PrepareSignedTransaction(ctx, "claim1187-valid", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	if count, err := second.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
		t.Fatalf("journal not visible across connections: %d %v", count, err)
	}
	runCampaign1187PendingChild(t, first, "claim1187-valid")
	recoverCampaign1186InChild(t, first, "claim1187-valid")
}

func runCampaign1187PendingChild(t *testing.T, s *Store, claimID string) {
	t.Helper()
	var path string
	if err := s.db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1186ChildRecoverSignedJournal$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1186_CHILD=yes", "SCAVIUM_1186_DB="+path, "SCAVIUM_1186_CLAIM="+claimID, "SCAVIUM_1186_MODE=pending")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("pending child %v: %s", err, out)
	}
	claim, err := s.GetClaim(context.Background(), claimID)
	if err != nil || string(claim.Status) == "confirmed" {
		t.Fatalf("prematurely confirmed %+v %v", claim, err)
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("pending journal %d %v", count, err)
	}
}

// TestCampaign1189 verifies OS-process death after reading a durable signed
// attempt cannot consume the journal or prevent a successor from reconciling.
func TestCampaign1189KilledRecoveryWorkerThenSuccessor(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix SIGKILL semantics")
	}
	t.Setenv("SCAVIUM_1189_KILL_FIRST", "yes")
	TestCampaign1186AuthorizedClaimRecoveredBySeparateProcess(t)
}

// TestCampaign1190 additionally proves a pending reconciliation by one process
// remains recoverable after a second process is killed during inspection.
func TestCampaign1190PendingThenKilledThenConfirmed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires Unix SIGKILL semantics")
	}
	t.Setenv("SCAVIUM_1189_KILL_FIRST", "yes")
	TestCampaign1187PendingProcessThenConfirmedProcess(t)
}

func killCampaign1189Child(t *testing.T, s *Store, path, claimID string) {
	t.Helper()
	marker := filepath.Join(t.TempDir(), "worker-ready")
	cmd := exec.Command(os.Args[0], "-test.run=^TestCampaign1186ChildRecoverSignedJournal$", "-test.v")
	cmd.Env = append(os.Environ(), "SCAVIUM_1186_CHILD=yes", "SCAVIUM_1186_DB="+path, "SCAVIUM_1186_CLAIM="+claimID, "SCAVIUM_1189_PAUSE="+marker)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child never reached signed-journal inspection")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("killed child unexpectedly exited cleanly")
	}
	count, err := s.UnresolvedSignedTransactionCount(context.Background())
	if err != nil || count != 1 {
		t.Fatalf("killed worker lost durable journal: count=%d err=%v", count, err)
	}
	claim, err := s.GetClaim(context.Background(), claimID)
	if err != nil || string(claim.Status) == "confirmed" {
		t.Fatalf("killed worker confirmed claim: %+v %v", claim, err)
	}
}

// signedCampaign2809ERC20Tx signs the exact economic reservation rather than
// reusing the historical native-transfer fixture for an ERC20 claim.
func signedCampaign2809ERC20Tx(t *testing.T, key *ecdsa.PrivateKey, contract, recipient common.Address, amount *big.Int) *types.Transaction {
	t.Helper()
	data := make([]byte, 68)
	copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
	copy(data[16:36], recipient.Bytes())
	amount.FillBytes(data[36:68])
	raw := types.NewTx(&types.LegacyTx{Nonce: 7, GasPrice: big.NewInt(1), Gas: 90000, To: &contract, Value: big.NewInt(0), Data: data})
	signed, err := types.SignTx(raw, types.NewEIP155Signer(big.NewInt(31337)), key)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}
