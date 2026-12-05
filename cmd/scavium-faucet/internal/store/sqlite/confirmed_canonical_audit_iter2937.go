package sqlite

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// CanonicalConfirmationAudit2937 is an observation only. A noncanonical
// confirmation MUST NOT automatically reopen a payment or authorize a resend.
type CanonicalConfirmationAudit2937 struct {
	ClaimID             string
	TxHash              string
	RecordedBlockHash   string
	RecordedBlockNumber int64
	Status              string // canonical, missing_receipt, orphaned_receipt, changed_receipt, rpc_unavailable
}

type confirmationCanonicalReader2937 interface {
	TransactionReceipt(context.Context, common.Hash) (*types.Receipt, error)
	HeaderByNumber(context.Context, *big.Int) (*types.Header, error)
}

// AuditConfirmedCanonical2937 rechecks persisted confirmation proofs without
// changing payment state. RPC uncertainty is reported rather than interpreted
// as evidence of a reorg.
func validHash2937(s string) bool {
	return len(s) == 66 && strings.HasPrefix(s, "0x") && common.HexToHash(s).Hex() == s
}

func (s *Store) AuditConfirmedCanonical2937(ctx context.Context, rpc confirmationCanonicalReader2937, limit int) ([]CanonicalConfirmationAudit2937, error) {
	return s.AuditConfirmedCanonicalPage2939(ctx, rpc, "", limit)
}

// AuditConfirmedCanonicalPage2939 supports stable keyset pagination so a
// periodic operator can inspect more than the first limit confirmations.
// The cursor is the last ClaimID returned; no payment state is mutated.
func (s *Store) AuditConfirmedCanonicalPage2939(ctx context.Context, rpc confirmationCanonicalReader2937, afterClaimID string, limit int) ([]CanonicalConfirmationAudit2937, error) {
	if s == nil || s.db == nil || rpc == nil {
		return nil, errors.New("canonical audit requires store and RPC")
	}
	if limit < 1 || limit > 1000 {
		return nil, errors.New("canonical audit limit must be 1..1000")
	}
	// Iter2975: keyset pagination starts after the empty sentinel. A corrupt
	// durable confirmation with an empty claim ID would otherwise be skipped
	// forever and falsely appear fully audited. Fail closed before any RPC.
	var emptyClaims int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM reconciliation_confirmations WHERE claim_id=''`).Scan(&emptyClaims); err != nil {
		return nil, err
	}
	if emptyClaims != 0 {
		return nil, errors.New("canonical audit contains empty durable claim ID")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT claim_id,tx_hash,block_hash,block_number FROM reconciliation_confirmations WHERE claim_id > ? ORDER BY claim_id LIMIT ?`, afterClaimID, limit)
	if err != nil {
		return nil, err
	}
	out := make([]CanonicalConfirmationAudit2937, 0)
	for rows.Next() {
		var item CanonicalConfirmationAudit2937
		if err := rows.Scan(&item.ClaimID, &item.TxHash, &item.RecordedBlockHash, &item.RecordedBlockNumber); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		item := &out[i]
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if !validHash2937(item.TxHash) || !validHash2937(item.RecordedBlockHash) || item.RecordedBlockNumber < 0 {
			return nil, fmt.Errorf("invalid stored confirmation proof for claim %q", item.ClaimID)
		}
		receipt, err := rpc.TransactionReceipt(ctx, common.HexToHash(item.TxHash))
		// Iter2972: cancellation can arrive while an RPC returns a seemingly
		// valid receipt or NotFound. Never turn that into a durable reorg
		// observation, and never continue to another RPC after shutdown.
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if errors.Is(err, ethereum.NotFound) {
			// Iter3017: contradictory provider results (receipt plus NotFound)
			// are not reliable proof that a transaction disappeared.
			if receipt != nil {
				item.Status = "rpc_unavailable"
				continue
			}
			item.Status = "missing_receipt"
			continue
		}
		if err != nil || receipt == nil {
			item.Status = "rpc_unavailable"
			continue
		}
		// Iter3005: an incomplete RPC receipt is not evidence that a durable
		// confirmation changed. Fail closed and retain the audit cursor.
		if receipt.BlockNumber == nil || !receipt.BlockNumber.IsInt64() || receipt.BlockNumber.Sign() < 0 {
			item.Status = "rpc_unavailable"
			continue
		}
		// Iter3007-3009: incomplete or semantically impossible provider replies
		// are uncertainty, not affirmative evidence of a changed transaction.
		// A zero tx/block hash is an omitted RPC identity; unknown execution
		// status values are not valid Ethereum receipt outcomes.
		if receipt.TxHash == (common.Hash{}) || receipt.BlockHash == (common.Hash{}) || receipt.Status > types.ReceiptStatusSuccessful {
			item.Status = "rpc_unavailable"
			continue
		}
		// Iter3016: a response for another transaction is a provider identity
		// mismatch, not a change to the requested transaction.
		if receipt.TxHash != common.HexToHash(item.TxHash) {
			item.Status = "rpc_unavailable"
			continue
		}
		if receipt.BlockHash != common.HexToHash(item.RecordedBlockHash) || receipt.BlockNumber.Int64() != item.RecordedBlockNumber || receipt.Status != types.ReceiptStatusSuccessful {
			item.Status = "changed_receipt"
			continue
		}
		header, err := rpc.HeaderByNumber(ctx, receipt.BlockNumber)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil || header == nil {
			item.Status = "rpc_unavailable"
			continue
		}
		// Iter3010-3011: a header without a height, or a header for a
		// different height than the one explicitly requested, is a malformed
		// provider response. Neither proves a reorg. Keep the durable audit
		// cursor unchanged until the provider supplies coherent evidence.
		if header.Number == nil || header.Number.Cmp(receipt.BlockNumber) != 0 {
			item.Status = "rpc_unavailable"
		} else {
			match, publishedErr := chain.MatchCanonicalHeader6488_18(ctx, rpc, header, receipt.BlockNumber, receipt.BlockHash)
			if ctxErr := ctx.Err(); ctxErr != nil {
				return nil, ctxErr
			}
			switch {
			case publishedErr != nil:
				item.Status = "rpc_unavailable"
			case !match:
				item.Status = "orphaned_receipt"
			default:
				item.Status = "canonical"
			}
		}
	}
	return out, nil
}
