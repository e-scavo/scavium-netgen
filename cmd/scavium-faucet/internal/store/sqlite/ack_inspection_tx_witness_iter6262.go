package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// inspectAckTxWitness6262 reads the row under the *same* snapshot as the
// journal. SQLite's database/sql scanner silently converts BLOB into strings;
// inspect the actual SQLite storage classes before trusting optional metadata.
// A zero address and zero transfer value are legacy "unspecified" metadata,
// not evidence that the RLP used those values.
func inspectAckTxWitness6262(ctx context.Context, tx *sql.Tx, claimID string, hash common.Hash, signed bool) (domain.Transaction, error) {
	evidence := domain.Transaction{Hash: hash}
	var from, to, value, fromType, toType, valueType, blockType, gasType string
	var block, gas int64
	err := tx.QueryRowContext(ctx, `SELECT from_address,typeof(from_address),to_address,typeof(to_address),
  value_wei,typeof(value_wei),block_number,typeof(block_number),gas_used,typeof(gas_used)
  FROM transactions WHERE request_id=?`, claimID).Scan(&from, &fromType, &to, &toType, &value, &valueType, &block, &blockType, &gas, &gasType)
	if err != nil {
		return evidence, fmt.Errorf("inspect durable ACK transaction witness: %w", err)
	}
	if fromType != "text" || toType != "text" || valueType != "text" || blockType != "integer" || gasType != "integer" || block < 0 || gas < 0 {
		return evidence, fmt.Errorf("durable ACK transaction has incompatible field storage or negative chain counters")
	}
	// The old unsigned/hash-only path did not bind metadata cryptographically.
	// Do not retroactively require a canonical Ethereum address from those rows.
	// Timestamp storage is checked for both hash-only and signed histories.
	if err := verifyAckTxChronology6266(ctx, tx, claimID); err != nil {
		return evidence, err
	}
	if !signed {
		return evidence, nil
	}
	if !common.IsHexAddress(from) || !common.IsHexAddress(to) {
		return evidence, fmt.Errorf("durable ACK transaction has malformed signed address metadata")
	}
	fromAddress, toAddress := common.HexToAddress(from), common.HexToAddress(to)
	if fromAddress != (common.Address{}) {
		evidence.From = fromAddress
	}
	if toAddress != (common.Address{}) {
		evidence.To = toAddress
	}
	valueInt, ok := new(big.Int).SetString(value, 10)
	if !ok || valueInt.Sign() < 0 || valueInt.BitLen() > 256 || valueInt.String() != value {
		return evidence, fmt.Errorf("durable ACK transaction has invalid signed value metadata")
	}
	if valueInt.Sign() != 0 {
		evidence.ValueWei = valueInt
	}
	return evidence, nil
}
