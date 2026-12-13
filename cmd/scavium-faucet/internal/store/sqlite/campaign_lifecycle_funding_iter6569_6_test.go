package sqlite

import (
	"context"
	"crypto/ecdsa"
	"math/big"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/funding"
)

// The historical lifecycle tests exercise activation, revocation and crash
// recovery. Wallet-registered ERC20 campaigns now also require owner funding.
// Give these fixtures a real signing key so deposits use the current wallet
// mutation API, while the independent activation/revocation checks stay intact.
func setupActivationTokenWithFundingSigner6569_6(t *testing.T, s *Store) (string, common.Address, common.Address, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := crypto.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	owner := crypto.PubkeyToAddress(key.PublicKey)
	contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
	now := time.Now().UTC()
	reg := domain.FaucetTokenRegistration{ID: "activation-reg", TokenID: "activation-token", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, CreatedAt: now, UpdatedAt: now}
	evidence := chain.AuthorityEvidence{ChainID: 31337, Block: 90, BlockHash: common.HexToHash("0x1016"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: "Example", Symbol: "EXM", Decimals: 18, VerifiedAt: now}
	if _, err := s.CreateVerifiedTokenRegistration(context.Background(), reg, evidence); err != nil {
		t.Fatal(err)
	}
	return reg.TokenID, contract, owner, key
}

func fundActivationCampaign6569_6(t *testing.T, s *Store, ctx context.Context, campaign domain.Campaign, key *ecdsa.PrivateKey) context.Context {
	t.Helper()
	owner := crypto.PubkeyToAddress(key.PublicKey)
	if campaign.OwnerAddress != owner {
		t.Fatal("lifecycle fixture campaign must belong to its funding signer")
	}
	for i, asset := range []string{"erc20", "scv"} {
		now := time.Now().UTC()
		id := campaign.ID + "-funding-6569-6-" + asset
		challenge := domain.WalletChallenge{ID: id, Address: owner, Nonce: id, Message: "SCAVIUM lifecycle fixture funding " + id, CreatedAt: now.Add(-time.Second), ExpiresAt: now.Add(4 * time.Minute)}
		if _, err := s.CreateWalletChallenge(ctx, challenge); err != nil {
			t.Fatal(err)
		}
		signature, err := crypto.Sign(accounts.TextHash([]byte(challenge.Message)), key)
		if err != nil {
			t.Fatal(err)
		}
		amount := big.NewInt(1000)
		if asset == "scv" {
			amount = big.NewInt(1000000)
		}
		evidence := funding.Evidence{TxHash: common.BigToHash(big.NewInt(int64(i + 1))), CampaignID: campaign.ID, TokenID: campaign.TokenID, Asset: asset, Amount: amount, Owner: owner, Distributor: common.HexToAddress("0x5555555555555555555555555555555555555555"), ChainID: 31337, BlockNumber: 90, BlockHash: common.HexToHash("0x1016")}
		if err := s.CreditVerifiedFunding(ctx, owner, id, "0x"+common.Bytes2Hex(signature), evidence); err != nil {
			t.Fatal(err)
		}
	}
	snapshot, err := s.FundingSnapshot(ctx, owner, campaign.ID)
	if err != nil || snapshot.TokenAvailableWei != "1000" || snapshot.GasAvailableWei != "1000000" {
		t.Fatalf("lifecycle fixture funding: %+v err=%v", snapshot, err)
	}
	// Keep enough credit for another claim so revocation rejection cannot be
	// explained by exhausted funds. The signed transactions use gas price 1.
	return funding.WithGasQuote(ctx, big.NewInt(100000))
}

// Funded reconciliation requires the exact Transfer event and receipt fee,
// in addition to the signed journal and confirmation-depth evidence. Construct
// that controlled receipt from the same signed ERC20 transfer used by the test.
func fundedCampaignReceipt6569_6(t *testing.T, tx *types.Transaction, header *types.Header, gasUsed uint64) *types.Receipt {
	t.Helper()
	data := tx.Data()
	if tx.To() == nil || len(data) != 68 || string(data[:4]) != string([]byte{0xa9, 0x05, 0x9c, 0xbb}) || gasUsed > tx.Gas() {
		t.Fatal("lifecycle fixture requires a valid signed ERC20 transfer")
	}
	sender, err := types.Sender(types.LatestSignerForChainID(tx.ChainId()), tx)
	if err != nil {
		t.Fatal(err)
	}
	recipient := common.BytesToAddress(data[16:36])
	blockHash := header.Hash()
	return &types.Receipt{
		Type: tx.Type(), Status: types.ReceiptStatusSuccessful, TxHash: tx.Hash(),
		BlockHash: blockHash, BlockNumber: new(big.Int).Set(header.Number),
		GasUsed: gasUsed, CumulativeGasUsed: gasUsed, EffectiveGasPrice: tx.GasPrice(),
		Logs: []*types.Log{{Address: *tx.To(), Topics: []common.Hash{crypto.Keccak256Hash([]byte("Transfer(address,address,uint256)")), common.BytesToHash(sender.Bytes()), common.BytesToHash(recipient.Bytes())}, Data: append([]byte(nil), data[36:68]...), TxHash: tx.Hash(), BlockHash: blockHash, BlockNumber: header.Number.Uint64()}},
	}
}
