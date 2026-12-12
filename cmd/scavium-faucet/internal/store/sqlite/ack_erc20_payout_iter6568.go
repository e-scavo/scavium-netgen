package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"math/big"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// validateERC20AckPayout6568 separates economic payout metadata from the EVM
// envelope without relaxing either binding. Both direct ACK and its durable
// readback use this gate; a contract/zero-value envelope must never be reported
// as the recipient/token amount. No RPC, journal mutation or retransmission is
// performed here, and all values are read under the caller's SQLite snapshot.
func validateERC20AckPayout6568(ctx context.Context, tx *sql.Tx, claimID string, signed *types.Transaction, evidence domain.Transaction) error {
	var recipient, amountText, contract string
	var recipientType, amountType, contractType string
	if err := tx.QueryRowContext(ctx, `SELECT address,typeof(address),amount_wei,typeof(amount_wei),token_address,typeof(token_address) FROM requests WHERE id=?`, claimID).
		Scan(&recipient, &recipientType, &amountText, &amountType, &contract, &contractType); err != nil {
		return fmt.Errorf("%w: read ERC20 acknowledgement reservation: %v", ErrUnresolvedSignedTransaction, err)
	}
	amount, ok := new(big.Int).SetString(amountText, 10)
	if recipientType != "text" || amountType != "text" || contractType != "text" ||
		!common.IsHexAddress(recipient) || common.HexToAddress(recipient) == (common.Address{}) ||
		!common.IsHexAddress(contract) || common.HexToAddress(contract) == (common.Address{}) ||
		!ok || amount.Sign() <= 0 || amount.BitLen() > 256 || amount.String() != amountText {
		return fmt.Errorf("%w: invalid ERC20 acknowledgement reservation", ErrUnresolvedSignedTransaction)
	}
	if err := validateReservedSignedPayout2580(signed, string(domain.TokenTypeERC20), recipient, amountText, contract); err != nil {
		return fmt.Errorf("%w: ERC20 acknowledgement contradicts signed payout: %v", ErrUnresolvedSignedTransaction, err)
	}
	if evidence.To != (common.Address{}) && evidence.To != common.HexToAddress(recipient) {
		return fmt.Errorf("%w: acknowledgement recipient differs from ERC20 payout", ErrUnresolvedSignedTransaction)
	}
	if evidence.ValueWei != nil && evidence.ValueWei.Cmp(amount) != 0 {
		return fmt.Errorf("%w: acknowledgement value differs from ERC20 payout", ErrUnresolvedSignedTransaction)
	}
	return nil
}
