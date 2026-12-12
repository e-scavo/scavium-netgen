package faucet

import (
	"context"
	"errors"
	"testing"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type recoveredBeforeEnqueue6568 struct{ *sqlite.Store }

func (q recoveredBeforeEnqueue6568) Enqueue(ctx context.Context, id string) error {
	// Deterministic worker interleaving between HTTP COMMIT and Enqueue.
	if _, err := q.RecoverReceivedClaims(ctx, 10); err != nil {
		return err
	}
	if _, err := q.DequeueBatch(ctx, 1); err != nil {
		return err
	}
	return q.Store.Enqueue(ctx, id)
}

func TestIter6568CommittedEnqueueRaceReturnsExistingSendingClaim(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := NewPersistentReadServiceWithClock(persistentTestConfig(), store, recoveredBeforeEnqueue6568{store}, store, persistentTestNow)
	service.SetCampaignStore(store)
	service.SetClaimIDGenerator(func() (string, error) { return "race-6568", nil })
	ctx := context.Background()
	request := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "race-key-6568"}
	result, err := service.CreateClaim(ctx, request)
	if err != nil || result.ID != "race-6568" || result.Status != domain.ClaimStatusSending || result.TxHash != "" {
		t.Fatalf("committed race failed acknowledgement: %+v %v", result, err)
	}
	if err := store.Enqueue(ctx, result.ID); err == nil {
		t.Fatal("result recovery weakened strict Enqueue transition")
	}
	recovered, found, err := service.GetClaimResultByKey6568(ctx, request)
	if err != nil || !found || recovered.ID != result.ID || recovered.Status != domain.ClaimStatusSending {
		t.Fatalf("read-only recovery: %+v %v %v", recovered, found, err)
	}
	claims, err := store.ListClaimsByAddress(ctx, request.Address, 100)
	if err != nil || len(claims) != 1 {
		t.Fatalf("duplicate intention: %d %v", len(claims), err)
	}
}

func TestIter6568UnrecoveredCommitExposesTypedIdentity(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := NewPersistentReadServiceWithClock(persistentTestConfig(), store, failingQueueStore{}, store, persistentTestNow)
	service.SetCampaignStore(store)
	service.SetClaimIDGenerator(func() (string, error) { return "pending-6568", nil })
	request := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "pending-key-6568"}
	_, err := service.CreateClaim(context.Background(), request)
	var committed *ClaimCommittedError6568
	if !errors.As(err, &committed) || committed.ClaimID != "pending-6568" || committed.Stage != "enqueue" {
		t.Fatalf("missing committed identity: %v", err)
	}
	claim, found, err := service.GetClaimResultByKey6568(context.Background(), request)
	if err != nil || !found || claim.ID != committed.ClaimID || claim.Status != domain.ClaimStatusReceived || claim.IdempotencyKey != "" {
		t.Fatalf("recoverable commitment: %+v %v %v", claim, found, err)
	}
	request.IdempotencyKey = "missing-key-6568"
	_, found, err = service.GetClaimResultByKey6568(context.Background(), request)
	if err != nil || found {
		t.Fatalf("missing key should remain absent: %v %v", found, err)
	}
	claims, err := store.ListClaimsByAddress(context.Background(), request.Address, 100)
	if err != nil || len(claims) != 1 || claims[0].Status != domain.ClaimStatusReceived {
		t.Fatalf("readonly recovery mutated queue/claim count: %+v %v", claims, err)
	}
}

type readbackFailure6568 struct{ *sqlite.Store }

func (s readbackFailure6568) GetClaim(context.Context, string) (domain.Claim, error) {
	return domain.Claim{}, errors.New("synthetic postcommit readback failure")
}

func TestIter6568ReadbackErrorPreservesCommittedIdentity(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := NewPersistentReadServiceWithClock(persistentTestConfig(), readbackFailure6568{store}, store, store, persistentTestNow)
	service.SetCampaignStore(store)
	service.SetClaimIDGenerator(func() (string, error) { return "readback-6568", nil })
	_, err := service.CreateClaim(context.Background(), ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "readback-key-6568"})
	var committed *ClaimCommittedError6568
	if !errors.As(err, &committed) || committed.ClaimID != "readback-6568" || committed.Stage != "readback" {
		t.Fatalf("unclassified readback failure: %v", err)
	}
	claim, err := store.GetClaim(context.Background(), committed.ClaimID)
	if err != nil || claim.Status != domain.ClaimStatusQueued {
		t.Fatalf("postcommit readback erased result: %+v %v", claim, err)
	}
}

func TestIter6568ClaimResultRequiresOriginalScopeAndHonorsCancellation(t *testing.T) {
	store := openPersistentTestStore(t, "")
	defer store.Close()
	service := newPersistentTestService(t, store, persistentTestConfig(), persistentTestNow())
	request := ClaimRequest{Address: persistentTestAddress(), IdempotencyKey: "scope-key-6568"}
	if _, err := service.CreateClaim(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*ClaimRequest){
		func(r *ClaimRequest) { r.Address = persistentSecondTestAddress() },
		func(r *ClaimRequest) { r.TokenID = "other" },
		func(r *ClaimRequest) { r.CampaignID = "other" },
		func(r *ClaimRequest) { r.InvitationCode = "other" },
	} {
		other := request
		mutate(&other)
		if _, found, err := service.GetClaimResultByKey6568(context.Background(), other); err != nil || found {
			t.Fatalf("cross-scope result disclosed: %v %v", found, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, found, err := service.GetClaimResultByKey6568(ctx, request); !errors.Is(err, context.Canceled) || found {
		t.Fatalf("canceled read answered: %v %v", found, err)
	}
}
