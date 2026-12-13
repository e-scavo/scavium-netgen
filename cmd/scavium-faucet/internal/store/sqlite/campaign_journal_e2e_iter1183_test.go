package sqlite

import (
	"context"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// A verified ERC20 activation must admit the original claim. An independently
// signed extraordinary revocation (never an ordinary admin disable) must be
// observed by other SQLite connections during subsequent claim admission.
func TestCampaign1183AuthorizedClaimSignedJournalReconciliation(t *testing.T) {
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
	campaign := domain.Campaign{ID: "campaign1183", Name: "Claims lifecycle", TokenID: tokenID, Scope: domain.CampaignScopePublic, OwnerAddress: owner, CreatedAt: now, UpdatedAt: now}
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
	if c, reason, err := submit("claim1183-before"); err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("unverified campaign admitted claim: %+v reason=%q", c, reason)
	}
	rpc := activationRPC{owner: owner, chainID: 31337}
	if err := first.RevalidateAndEnableToken(ctx, tokenID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	if err := first.RevalidateAndEnableCampaign(ctx, campaign.ID, "operator", rpc, 31337, 2, common.Hash{}); err != nil {
		t.Fatal(err)
	}
	created, reason, err := submit("claim1183-valid")
	if err != nil || reason != "" || created.ID != "claim1183-valid" {
		t.Fatalf("verified campaign claim: %+v reason=%q err=%v", created, reason, err)
	}
	revokeVerifiedCampaign5814(t, first, tokenID, campaign.ID)
	c, reason, err := submit("claim1183-revoked")
	if err == nil && (reason == "" || c.ID != "") {
		t.Fatalf("revoked campaign admitted claim: %+v reason=%q", c, reason)
	}
	if _, err := second.GetClaim(ctx, "claim1183-revoked"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("revoked claim persisted: %v", err)
	}
	if _, err := second.GetClaim(ctx, "claim1183-valid"); err != nil {
		t.Fatalf("previously accepted claim disappeared: %v", err)
	}
	// The accepted queued claim is the only candidate for the payout reservation.
	reserved, err := first.DequeueOneForPayout(ctx)
	if err != nil {
		t.Fatalf("reserve accepted claim: %v", err)
	}
	if len(reserved) != 1 || reserved[0].ID != "claim1183-valid" {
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
	if err := first.PrepareSignedTransaction(ctx, "claim1183-valid", signed.Hash(), payload, signed.Nonce(), sender, 31337); err != nil {
		t.Fatal(err)
	}
	if count, err := second.UnresolvedSignedTransactionCount(ctx); err != nil || count != 1 {
		t.Fatalf("journal not visible across connections: %d %v", count, err)
	}
	header := &types.Header{Number: big.NewInt(100)}
	rpcJournal := &reconciliationRPC86{chainID: 31337, height: 100, receiptErr: ethereum.NotFound}
	pending, err := second.ReconcileConfirmedSignedTransactions(ctx, rpcJournal, 2)
	if err != nil || pending.Unresolved != 1 || pending.Resolved != 0 {
		t.Fatalf("pending journal %+v %v", pending, err)
	}
	rpcJournal.receiptErr = nil
	rpcJournal.header = header
	rpcJournal.receipt = fundedCampaignReceipt6569_6(t, signed, header, 65000)
	rpcJournal.height = 101
	resolved, err := second.ReconcileConfirmedSignedTransactions(ctx, rpcJournal, 2)
	if err != nil || resolved.Resolved != 1 {
		t.Fatalf("resolved journal %+v %v", resolved, err)
	}
	final, err := first.GetClaim(ctx, "claim1183-valid")
	if err != nil || string(final.Status) != "confirmed" {
		t.Fatalf("claim after reconciliation %+v %v", final, err)
	}
	if rpcJournal.sends != 0 {
		t.Fatalf("unexpected retransmission %d", rpcJournal.sends)
	}
	if count, err := first.UnresolvedSignedTransactionCount(ctx); err != nil || count != 0 {
		t.Fatalf("unresolved journal %d %v", count, err)
	}
}
