package chain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"

	"github.com/ethereum/go-ethereum/common"
)

// SignedAttemptSource is implemented by durable journals. It deliberately
// exposes no mutation methods to the inspection pipeline.
type SignedAttemptSource interface {
	ListUnresolvedSignedAttempts(context.Context) ([]DurableAttemptRecord, error)
}

// DurableAttemptRecord contains both the signed transaction and its journal
// metadata. Inspection validates all metadata before trusting chain evidence.
type DurableAttemptRecord struct {
	ClaimID string
	Hash    common.Hash
	Signed  []byte
	Nonce   uint64
	Sender  common.Address
	ChainID int64
}

// InspectJournal reads and validates durable evidence, then inspects each
// transaction. It never acknowledges, retries, or rebroadcasts a payout.
func InspectJournal(ctx context.Context, source SignedAttemptSource, client ChainClient, confirmations uint64) ([]SignedAttemptReport, error) {
	if ctx == nil {
		return nil, fmt.Errorf("missing inspection context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if source == nil {
		return nil, fmt.Errorf("missing durable attempt source")
	}
	records, err := source.ListUnresolvedSignedAttempts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read durable signed attempts: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Iter718: the source owns its returned slices. An RPC callback or another
	// goroutine must not be able to mutate signed evidence midway through a
	// journal inspection. Freeze every signed envelope before inspecting any.
	frozen := make([]DurableAttemptRecord, len(records))
	for i, a := range records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		frozen[i] = a
		frozen[i].Signed = append([]byte(nil), a.Signed...)
	}
	records = frozen
	if err := ValidateJournalIdentities726(ctx, records); err != nil {
		return nil, err
	}
	// Iter719: validate every immutable envelope before the first RPC call.
	// Preserve the established per-claim error reporting contract: malformed
	// records remain individual report errors, not global snapshot errors.
	preflight := make([]error, len(records))
	for i, a := range records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if a.Sender == (common.Address{}) || len(a.Signed) == 0 || a.ChainID <= 0 {
			preflight[i] = fmt.Errorf("invalid durable attempt metadata for claim %q", a.ClaimID)
		} else {
			preflight[i] = validateSignedAttemptMetadata(a)
		}
	}
	reports := make([]SignedAttemptReport, 0, len(records))
	for i, a := range records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		report := SignedAttemptReport{ClaimID: a.ClaimID}
		report.Err = preflight[i]
		if report.Err == nil {
			report.Inspection, report.Err = InspectSignedAttempt(ctx, client, a.ChainID, a.Hash, a.Signed, confirmations)
		}
		// Iter710: cancellation during an RPC observation invalidates the
		// complete report rather than returning a misleading partial snapshot.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func validateSignedAttemptMetadata(a DurableAttemptRecord) error {
	// Iter716: reject forged journal metadata locally, before consulting RPC.
	// This also keeps malformed chain IDs away from signer construction.
	if a.ChainID <= 0 || a.Hash == (common.Hash{}) || len(a.Signed) == 0 || len(a.Signed) > 128*1024 {
		return fmt.Errorf("invalid signed attempt envelope for claim %q", a.ClaimID)
	}
	var tx types.Transaction
	if err := tx.UnmarshalBinary(a.Signed); err != nil {
		return fmt.Errorf("decode signed attempt metadata: %w", err)
	}
	if tx.Nonce() != a.Nonce {
		return fmt.Errorf("nonce mismatch for claim %q", a.ClaimID)
	}
	if tx.Hash() != a.Hash {
		return fmt.Errorf("signed hash mismatch for claim %q", a.ClaimID)
	}
	if !tx.Protected() || tx.ChainId() == nil || tx.ChainId().Cmp(big.NewInt(a.ChainID)) != 0 {
		return fmt.Errorf("signed chain mismatch for claim %q", a.ClaimID)
	}
	signer := types.LatestSignerForChainID(big.NewInt(a.ChainID))
	sender, err := types.Sender(signer, &tx)
	if err != nil {
		return fmt.Errorf("recover signed attempt sender: %w", err)
	}
	if sender != a.Sender {
		return fmt.Errorf("sender mismatch for claim %q", a.ClaimID)
	}
	return nil
}

// ValidateJournalIdentities726 rejects conflicting durable identities without
// contacting RPC. Reconciliation must repeat this check on its fresh precommit
// journal snapshot, not only during the initial inspection.
func ValidateJournalIdentities726(ctx context.Context, records []DurableAttemptRecord) error {
	if ctx == nil {
		return fmt.Errorf("missing journal validation context")
	}
	// Iter703-705: validate the complete journal snapshot before making any RPC
	// observation. Duplicate identities indicate corrupted or non-atomic durable
	// evidence; inspecting only one of them could give a misleading recovery report.
	seenClaims := make(map[string]struct{}, len(records))
	seenHashes := make(map[common.Hash]string, len(records))
	// Iter709: two distinct signed transactions from the same sender and nonce
	// cannot both represent independent durable payouts. Detect the collision
	// across the complete snapshot before any RPC inspection.
	type nonceIdentity struct {
		chainID int64
		sender  common.Address
		nonce   uint64
	}
	seenNonces := make(map[nonceIdentity]string, len(records))
	for _, a := range records {
		if err := ctx.Err(); err != nil {
			return err
		}
		if a.ClaimID == "" || a.Hash == (common.Hash{}) {
			return fmt.Errorf("invalid journal snapshot identity: claim %q hash %s", a.ClaimID, a.Hash.Hex())
		}
		if _, exists := seenClaims[a.ClaimID]; exists {
			return fmt.Errorf("duplicate claim %q in durable journal snapshot", a.ClaimID)
		}
		seenClaims[a.ClaimID] = struct{}{}
		if previous, exists := seenHashes[a.Hash]; exists {
			return fmt.Errorf("duplicate signed hash %s in durable journal snapshot (claims %q and %q)", a.Hash.Hex(), previous, a.ClaimID)
		}
		seenHashes[a.Hash] = a.ClaimID
		if a.ChainID > 0 && a.Sender != (common.Address{}) {
			identity := nonceIdentity{chainID: a.ChainID, sender: a.Sender, nonce: a.Nonce}
			if previous, exists := seenNonces[identity]; exists {
				return fmt.Errorf("duplicate signer nonce in durable journal snapshot (claims %q and %q, chain %d nonce %d)", previous, a.ClaimID, a.ChainID, a.Nonce)
			}
			seenNonces[identity] = a.ClaimID
		}
	}
	return ctx.Err()
}

// ValidateJournalEnvelopes729 checks every signed payload in a frozen journal
// snapshot before a recovery commit. Unlike the reporting-only preflight in
// InspectJournal, reconciliation must fail closed when any record is corrupt.
func ValidateJournalEnvelopes729(ctx context.Context, records []DurableAttemptRecord) error {
	if err := ValidateJournalIdentities726(ctx, records); err != nil {
		return err
	}
	for _, record := range records {
		if err := ctx.Err(); err != nil {
			return err
		}
		if record.Sender == (common.Address{}) {
			return fmt.Errorf("invalid journal sender for claim %q", record.ClaimID)
		}
		if err := validateSignedAttemptMetadata(record); err != nil {
			return fmt.Errorf("invalid journal signed envelope for claim %q: %w", record.ClaimID, err)
		}
	}
	return ctx.Err()
}
