package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync/atomic"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/walletproof"

	"github.com/ethereum/go-ethereum/common"
)

// The transaction key is private to SQLite. Only the authenticated wrapper
// can supply a writer transaction; ordinary admin calls open their own.
type ownerCampaignWalletTransactionKey5801 struct{}

// A transaction carried in a Wallet mutation context is valid ONLY for its
// originating Store. Reusing an unrelated Store's sql.Tx could otherwise
// write to the wrong SQLite database while consuming the original challenge.
type ownerCampaignWalletTransaction5837 struct {
	store   *Store
	tx      *sql.Tx
	writers *ownerCampaignWalletWriterState5845
}

// A signed Wallet challenge authorizes one COMPLETED owner-campaign writer.
// Attempts and completion are distinct: a caller swallowing an SQL error must
// not accidentally commit only the challenge consumption. Atomic counters
// also prevent a callback from launching concurrent writers with one proof.
type ownerCampaignWalletWriterState5845 struct {
	attempts  atomic.Int32
	completed atomic.Int32
}

var errOwnerCampaignWalletTransactionStoreMismatch5837 = errors.New("owner campaign wallet transaction store mismatch")
var errOwnerCampaignWalletNestedTransaction5840 = errors.New("nested owner campaign wallet transaction")
var errOwnerCampaignWalletWriterContract5845 = errors.New("wallet challenge requires exactly one completed owner campaign writer")

// The stage is intentionally fixed metadata. Never include a challenge, signer,
// request body or SQL error string in HTTP diagnostics.
type ownerCampaignStageError6561 struct {
	stage string
	cause error
}

func (e *ownerCampaignStageError6561) Error() string                  { return "owner campaign transaction failed" }
func (e *ownerCampaignStageError6561) Unwrap() error                  { return e.cause }
func (e *ownerCampaignStageError6561) OwnerCampaignStage6561() string { return e.stage }

func ownerCampaignStage6561(stage string, err error) error {
	if err == nil {
		return nil
	}
	return &ownerCampaignStageError6561{stage: stage, cause: err}
}

func (s *Store) ownerCampaignTx5801(ctx context.Context) (*sql.Tx, bool, error) {
	if linkedValue := ctx.Value(ownerCampaignWalletTransactionKey5801{}); linkedValue != nil {
		linked, ok := linkedValue.(ownerCampaignWalletTransaction5837)
		if !ok || linked.store != s || linked.tx == nil || linked.writers == nil {
			return nil, false, errOwnerCampaignWalletTransactionStoreMismatch5837
		}
		if linked.writers.attempts.Add(1) != 1 {
			return nil, false, errOwnerCampaignWalletWriterContract5845
		}
		return linked.tx, false, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	return tx, true, err
}
func ownerCampaignRollback5801(tx *sql.Tx, own bool) {
	if own {
		_ = tx.Rollback()
	}
}
func ownerCampaignCommit5801(ctx context.Context, tx *sql.Tx, own bool) error {
	if own {
		return tx.Commit()
	}
	// The writer's success must be recorded before the Wallet runner can
	// commit challenge, mutation, audit and receipt in the same sql.Tx.
	linked, ok := ctx.Value(ownerCampaignWalletTransactionKey5801{}).(ownerCampaignWalletTransaction5837)
	if !ok || linked.tx != tx || linked.writers == nil || linked.writers.attempts.Load() != 1 || linked.writers.completed.Add(1) != 1 {
		return errOwnerCampaignWalletWriterContract5845
	}
	return nil
}

// RunOwnerCampaignWalletMutation atomically consumes a cryptographically
// authenticated challenge and runs one SQLite owner campaign mutation and its
// audit/receipt on the SAME sql.Tx. Any failure rolls both back. It must only
// be called with a mutation using the same Store's owner campaign writers.
// This entrypoint revalidates the signature and challenge under the transaction
// rather than trusting an earlier HTTP read-only proof check.
func (s *Store) RunOwnerCampaignWalletMutation(ctx context.Context, owner common.Address, challengeID, signature string, mutate func(context.Context) error) error {
	if s == nil || s.db == nil || ctx == nil || mutate == nil || owner == (common.Address{}) || challengeID == "" || challengeID != strings.TrimSpace(challengeID) {
		return domain.ErrWalletChallengeInvalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Never start an independent Wallet transaction inside an existing one:
	// a second Store could commit while the outer challenge/mutation rolls back.
	// This guard covers the supported propagation of the transaction context;
	// callbacks must not discard that context when invoking owner writers.
	if ctx.Value(ownerCampaignWalletTransactionKey5801{}) != nil {
		return errOwnerCampaignWalletNestedTransaction5840
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ownerCampaignStage6561("tx.begin", err)
	}
	defer tx.Rollback()
	var addr, nonce, message, expiry, created string
	// Iter6561: read-then-UPDATE inside a deferred WAL transaction can fail
	// immediately with SQLITE_BUSY_SNAPSHOT if another writer commits after
	// the SELECT. Reserve the unconsumed challenge with one UPDATE RETURNING
	// statement, BEFORE any other read in this transaction. Invalid proofs,
	// malformed data, callback failures and canceled requests all roll back
	// the tentative update together with the campaign mutation.
	now := time.Now().UTC()
	err = tx.QueryRowContext(ctx, `
		UPDATE wallet_challenges SET consumed_at=?
		WHERE id=? AND consumed_at IS NULL
		  AND typeof(id)='text' AND typeof(address)='text'
		  AND typeof(nonce)='text' AND typeof(message)='text'
		  AND typeof(expires_at)='text' AND typeof(created_at)='text'
		RETURNING address,nonce,message,expires_at,created_at
	`, formatTime(now), challengeID).Scan(&addr, &nonce, &message, &expiry, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrWalletChallengeInvalid
	}
	if err != nil {
		return ownerCampaignStage6561("challenge.reserve", err)
	}
	if !common.IsHexAddress(addr) || common.HexToAddress(addr) != owner || nonce == "" || message == "" {
		return domain.ErrWalletChallengeInvalid
	}
	createdAt, err := parseTime(created)
	if err != nil {
		return domain.ErrWalletChallengeInvalid
	}
	expiresAt, err := parseTime(expiry)
	if err != nil {
		return domain.ErrWalletChallengeInvalid
	}
	if createdAt.IsZero() || !expiresAt.After(createdAt) || now.Before(createdAt) || !now.Before(expiresAt) {
		return domain.ErrWalletChallengeInvalid
	}
	recovered, err := walletproof.RecoverPersonalSigner(message, signature)
	if err != nil || recovered != owner {
		return domain.ErrWalletChallengeInvalid
	}
	writers := &ownerCampaignWalletWriterState5845{}
	nested := context.WithValue(ctx, ownerCampaignWalletTransactionKey5801{}, ownerCampaignWalletTransaction5837{store: s, tx: tx, writers: writers})
	if err := mutate(nested); err != nil {
		return ownerCampaignStage6561("campaign.write", err)
	}
	if writers.attempts.Load() != 1 || writers.completed.Load() != 1 {
		return errOwnerCampaignWalletWriterContract5845
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	final := time.Now().UTC()
	if final.Before(createdAt) || !final.Before(expiresAt) {
		return domain.ErrWalletChallengeInvalid
	}
	return ownerCampaignStage6561("tx.commit", tx.Commit())
}
