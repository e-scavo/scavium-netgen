package sqlite

import (
	"context"
	"errors"
	"math/big"
	"path/filepath"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

func TestIter6570RegistrationWriterReservation(t *testing.T) {
	for _, verified := range []bool{false, true} {
		name := "manual"
		if verified {
			name = "verified"
		}
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "registration6570.sqlite")
			s, err := openFreshDurableTestStore6569_6(t, path)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			other, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer other.Close()
			now := time.Now().UTC()
			owner := common.HexToAddress("0x1111111111111111111111111111111111111111")
			contract := common.HexToAddress("0x2222222222222222222222222222222222222222")
			ch := domain.WalletChallenge{ID: "challenge6570", Address: owner, Nonce: "nonce", Message: "signed", CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
			if _, err = s.CreateWalletChallenge(ctx, ch); err != nil {
				t.Fatal(err)
			}
			reg := domain.FaucetTokenRegistration{ID: "reg6570", TokenID: "token6570", Symbol: "EXM", Name: "Example", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(100), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: ch.ID, CreatedAt: now, UpdatedAt: now}
			ev := chain.AuthorityEvidence{ChainID: 1987374788, Block: 50, BlockHash: common.HexToHash("0x6570"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: reg.Name, Symbol: reg.Symbol, Decimals: 18, VerifiedAt: now}
			conn, err := s.db.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			if _, err = conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
				t.Fatal(err)
			}
			defer func() { _, _ = conn.ExecContext(ctx, "ROLLBACK") }()
			if _, err = conn.ExecContext(ctx, "UPDATE wallet_challenges SET nonce=nonce WHERE id=?", ch.ID); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				var e error
				if verified {
					_, e = other.CreateVerifiedTokenRegistrationWithChallenge(ctx, reg, ev, now)
				} else {
					_, e = other.CreateTokenRegistrationWithChallenge(ctx, reg, domain.AdminAuditEntry{Action: "token_registration_submit", Actor: owner.Hex(), Target: reg.ID, Detail: reg.TokenID, CreatedAt: now.Format(time.RFC3339)}, now)
				}
				done <- e
			}()
			select {
			case e := <-done:
				var code interface{ Code() int }
				if errors.As(e, &code) {
					t.Logf("SQLite extended=%d primary=%d", code.Code(), code.Code()&255)
				}
				if _, err = s.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); err != nil {
					t.Fatalf("challenge not preserved: %v", err)
				}
				t.Fatalf("writer returned before reservation released: %v", e)
			case <-time.After(300 * time.Millisecond):
			}
			if _, err = conn.ExecContext(ctx, "COMMIT"); err != nil {
				t.Fatal(err)
			}
			select {
			case e := <-done:
				if e != nil {
					t.Fatal(e)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("writer did not finish")
			}
			got, err := s.GetTokenRegistration(ctx, reg.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := domain.TokenRegistrationPending
			if verified {
				want = domain.TokenRegistrationApproved
			}
			if got.Status != want {
				t.Fatalf("status=%s", got.Status)
			}
			if _, err = s.GetWalletChallenge(ctx, ch.ID, owner, time.Now()); !errors.Is(err, domain.ErrWalletChallengeInvalid) {
				t.Fatalf("proof reused: %v", err)
			}
		})
	}
}
