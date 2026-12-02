package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strings"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"
)

// Dynamic catalog metadata is part of the promised payout. The public
// Faucet writer must not approve a claim using a token identity/amount read
// before an administrator's catalog edit. This runs inside BEGIN IMMEDIATE.
func validateDynamicPayoutSnapshot5707(ctx context.Context, conn *sql.Conn, claim domain.Claim) (bool, error) {
	var symbol, kind, address, amount sql.NullString
	var decimals sql.NullInt64
	err := conn.QueryRowContext(ctx, `SELECT symbol,token_type,token_address,decimals,amount_wei
   FROM faucet_tokens WHERE id = ? AND enabled = 1`, claim.TokenID).
		Scan(&symbol, &kind, &address, &decimals, &amount)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !symbol.Valid || !kind.Valid || !address.Valid || !decimals.Valid || !amount.Valid || claim.AmountWei == nil {
		return false, nil
	}
	currentAmount, ok := new(big.Int).SetString(strings.TrimSpace(amount.String), 10)
	if !ok || currentAmount.Sign() <= 0 {
		return false, nil
	}
	if symbol.String != claim.TokenSymbol || kind.String != string(claim.TokenType) ||
		!strings.EqualFold(address.String, tokenAddressHex(claim.TokenAddress)) ||
		decimals.Int64 != int64(claim.TokenDecimals) || currentAmount.Cmp(claim.AmountWei) != 0 {
		return false, nil
	}
	return true, nil
}
