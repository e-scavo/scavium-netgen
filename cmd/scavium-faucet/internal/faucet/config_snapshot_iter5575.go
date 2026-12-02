package faucet

import "scavium-netgen/cmd/scavium-faucet/internal/config"

// A constructed faucet service owns its configuration snapshot. In particular,
// no external holder of a TokenConfig or *big.Int may change an accepted payout
// amount or budget by mutating a value passed at startup. Runtime policy and
// catalog changes must still pass through their explicit administrative paths.
func copyFaucetConfig5575(cfg config.Config) config.Config {
	cfg.AmountWei = copyBigIntOrNil(cfg.AmountWei)
	cfg.DailyBudgetWei = copyBigIntOrNil(cfg.DailyBudgetWei)
	cfg.RPCSecondaryURLs = append([]string(nil), cfg.RPCSecondaryURLs...)
	cfg.CORSAllowedOrigins = append([]string(nil), cfg.CORSAllowedOrigins...)
	cfg.WalletAllowedOrigins = append([]string(nil), cfg.WalletAllowedOrigins...)
	if cfg.Tokens != nil {
		tokens := make([]config.TokenConfig, len(cfg.Tokens))
		for i, token := range cfg.Tokens {
			token.AmountWei = copyBigIntOrNil(token.AmountWei)
			token.DailyBudgetWei = copyBigIntOrNil(token.DailyBudgetWei)
			tokens[i] = token
		}
		cfg.Tokens = tokens
	}
	return cfg
}
