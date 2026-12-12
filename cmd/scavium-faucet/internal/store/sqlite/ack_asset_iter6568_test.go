package sqlite

import (
	"context"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// This fixture intentionally uses only pre-6568 APIs, so the accepted ERC20
// case reproduces the original ACK failure when run against the 6567 source.
func ackAssetFixture6568(t *testing.T, asset domain.TokenType) (*Store, domain.Claim, domain.Transaction) {
	t.Helper()
	s := openTempStore(t)
	claim := testClaim("ack-asset-6568")
	claim.TokenID, claim.TokenSymbol, claim.TokenType, claim.TokenDecimals = "native", "SCV", asset, 18
	to, value := claim.Address, new(big.Int).Set(claim.AmountWei)
	var data []byte
	if asset == domain.TokenTypeERC20 {
		claim.TokenID, claim.TokenSymbol = "test-6568", "TEST"
		claim.TokenAddress = common.HexToAddress("0x6568000000000000000000000000000000000001")
		to, value = claim.TokenAddress, big.NewInt(0)
		data = make([]byte, 68)
		copy(data[:4], []byte{0xa9, 0x05, 0x9c, 0xbb})
		copy(data[16:36], claim.Address.Bytes())
		claim.AmountWei.FillBytes(data[36:68])
	}
	ctx := context.Background()
	if _, err := s.CreateClaimWithIdempotency(ctx, claim, "ack-key-6568"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DequeueBatch(ctx, 1); err != nil {
		t.Fatal(err)
	}
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	signed, err := types.SignTx(types.NewTx(&types.LegacyTx{Nonce: 2310, GasPrice: big.NewInt(1000), Gas: 100000, To: &to, Value: value, Data: data}), types.LatestSignerForChainID(big.NewInt(1987374788)), key)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := signed.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sender := crypto.PubkeyToAddress(key.PublicKey)
	if err := s.PrepareSignedTransaction(ctx, claim.ID, signed.Hash(), raw, signed.Nonce(), sender, 1987374788); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	return s, claim, domain.Transaction{Hash: signed.Hash(), From: sender, To: claim.Address,
		TokenID: claim.TokenID, TokenSymbol: claim.TokenSymbol, TokenType: claim.TokenType,
		TokenAddress: claim.TokenAddress, TokenDecimals: claim.TokenDecimals,
		ValueWei: new(big.Int).Set(claim.AmountWei), Status: domain.ClaimStatusSent, CreatedAt: now, UpdatedAt: now}
}

func TestIter6568AckERC20EconomicPayoutAndReadback(t *testing.T) {
	s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeERC20)
	ctx := context.Background()
	if err := s.Ack(ctx, claim.ID, evidence); err != nil {
		t.Fatalf("valid ERC20 economic ACK rejected after broadcast: %v", err)
	}
	ack, err := s.InspectDurableAck2749(ctx, claim.ID, evidence.Hash)
	if err != nil || !ack {
		t.Fatalf("ERC20 durable ACK readback=%v err=%v", ack, err)
	}
	var token, recipient, amount string
	if err := s.db.QueryRowContext(ctx, `SELECT token_id,to_address,value_wei FROM transactions WHERE request_id=?`, claim.ID).Scan(&token, &recipient, &amount); err != nil {
		t.Fatal(err)
	}
	if token != claim.TokenID || recipient != claim.Address.Hex() || amount != claim.AmountWei.String() {
		t.Fatalf("economic metadata lost: %s %s %s", token, recipient, amount)
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM signed_transaction_attempts WHERE claim_id=? AND resolved_at IS NOT NULL`, claim.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("signed evidence not resolved exactly once: %d %v", count, err)
	}
}

func TestIter6568AckERC20RejectsEnvelopeAndContradictoryPayout(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*domain.Transaction, domain.Claim)
	}{
		{"envelope_destination", func(e *domain.Transaction, c domain.Claim) { e.To = c.TokenAddress }},
		{"envelope_native_zero", func(e *domain.Transaction, _ domain.Claim) { e.ValueWei = big.NewInt(0) }},
		{"different_receiver", func(e *domain.Transaction, _ domain.Claim) { e.To = common.HexToAddress("0x1234") }},
		{"different_amount", func(e *domain.Transaction, _ domain.Claim) { e.ValueWei = big.NewInt(43) }},
		{"different_sender", func(e *domain.Transaction, _ domain.Claim) { e.From = common.HexToAddress("0x4321") }},
		{"native_token_type", func(e *domain.Transaction, _ domain.Claim) { e.TokenType = domain.TokenTypeNative }},
		{"different_contract", func(e *domain.Transaction, _ domain.Claim) { e.TokenAddress = common.HexToAddress("0x5678") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeERC20)
			valid := evidence
			tc.mutate(&evidence, claim)
			ctx := context.Background()
			if err := s.Ack(ctx, claim.ID, evidence); err == nil {
				t.Fatal("contradictory ERC20 ACK accepted")
			}
			current, err := s.GetClaim(ctx, claim.ID)
			if err != nil || current.Status != domain.ClaimStatusSending {
				t.Fatalf("rejected ACK mutated claim: %+v %v", current, err)
			}
			unresolved, err := s.UnresolvedSignedTransactionCount(ctx)
			if err != nil || unresolved != 1 {
				t.Fatalf("rejected ACK changed journal: %d %v", unresolved, err)
			}
			if err := s.Ack(ctx, claim.ID, valid); err != nil {
				t.Fatalf("valid ACK after refusal: %v", err)
			}
		})
	}
}

func TestIter6568AckNativeEconomicPayoutUnchanged(t *testing.T) {
	s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeNative)
	ctx := context.Background()
	if err := s.Ack(ctx, claim.ID, evidence); err != nil {
		t.Fatal(err)
	}
	ack, err := s.InspectDurableAck2749(ctx, claim.ID, evidence.Hash)
	if err != nil || !ack {
		t.Fatalf("native readback=%v err=%v", ack, err)
	}
}

func TestIter6568AckERC20ReservationDriftFailsClosed(t *testing.T) {
	s, claim, evidence := ackAssetFixture6568(t, domain.TokenTypeERC20)
	ctx := context.Background()
	// Isolated tamper fixture: simulate historical corruption after a damaged
	// database lost its defensive trigger. Production never removes triggers.
	if _, err := s.db.ExecContext(ctx, `DROP TRIGGER requests_signed_economic_immutable_2584`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE requests SET amount_wei='43' WHERE id=?`, claim.ID); err != nil {
		t.Fatal(err)
	}
	// This is an isolated corruption fixture, not an operator repair path.
	if err := s.Ack(ctx, claim.ID, evidence); err == nil {
		t.Fatal("modified reservation accepted despite signed calldata")
	}
	if ack, err := s.InspectDurableAck2749(ctx, claim.ID, evidence.Hash); err == nil || ack {
		t.Fatalf("pending corrupted reservation certified: %v %v", ack, err)
	}
}
