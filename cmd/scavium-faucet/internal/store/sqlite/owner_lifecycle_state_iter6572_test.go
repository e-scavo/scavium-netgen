package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"testing"
	"time"

	"scavium-netgen/cmd/scavium-faucet/internal/chain"
	"scavium-netgen/cmd/scavium-faucet/internal/domain"
	"scavium-netgen/cmd/scavium-faucet/internal/ownerintent"

	"github.com/ethereum/go-ethereum/common"
)

func createManagedApproval6572(t *testing.T, s *Store, id string, contract common.Address) domain.FaucetTokenRegistration {
	t.Helper()
	ctx := context.Background()
	i := intentFixture6572(t, "token_enable_verified")
	owner := common.HexToAddress(i["owner_address"])
	// The actual 6571 writer creates the complete original evidence, without
	// manually forging approval/audit rows in this regression fixture.
	now := time.Now().UTC()
	ch := domain.WalletChallenge{ID: "wch-original-" + id, Address: owner, Nonce: "nonce-" + id, Message: "original proof " + id, CreatedAt: now, ExpiresAt: now.Add(time.Minute)}
	if _, e := s.CreateWalletChallenge(ctx, ch); e != nil {
		t.Fatal(e)
	}
	r := domain.FaucetTokenRegistration{ID: "reg-" + id, TokenID: id, Symbol: "MOCK", Name: "Example Token", Type: domain.TokenTypeERC20, Address: contract, Decimals: 18, AmountWei: big.NewInt(1000000000000000000), DailyBudgetWei: big.NewInt(2000000000000000000), OwnerAddress: owner, Status: domain.TokenRegistrationPending, WalletChallengeID: ch.ID, CreatedAt: now, UpdatedAt: now}
	ev := chain.AuthorityEvidence{ChainID: 31337, Block: 50, BlockHash: common.HexToHash("0x1234"), Contract: contract, Signer: owner, Owner: owner, Mechanism: "owner()", Name: r.Name, Symbol: r.Symbol, Decimals: 18, VerifiedAt: now}
	r, e := s.CreateVerifiedTokenRegistrationWithChallenge(ctx, r, ev, now)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func readManagedTokenFixture6572(t *testing.T, s *Store, id string, owner common.Address) lifecycleToken6572 {
	t.Helper()
	ctx := context.Background()
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	v, e := readLifecycleToken6572(ctx, tx, id, owner, "31337", common.Hash{})
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func TestIter6572LifecycleProvenanceBootstrap(t *testing.T) {
	ctx := context.Background()
	s, path, e := openDurableTestFixture6568_1(t, "managed-lifecycle.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	good := createManagedApproval6572(t, s, "managed-preparation", common.HexToAddress("0x1234"))
	bad := createManagedApproval6572(t, s, "managed-ambiguous", common.HexToAddress("0x2345"))
	if _, e = s.db.Exec(`INSERT INTO admin_audit_logs(action,actor,target,detail,created_at) VALUES('token_disable','admin',?,'historical',?)`, bad.TokenID, formatTime(time.Now().UTC())); e != nil {
		t.Fatal(e)
	}
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	a := readManagedTokenFixture6572(t, s, good.TokenID, good.OwnerAddress)
	if a.mode != "managed" || a.state != "preparation" || a.effective || !a.eligible || a.generation != 1 || a.token.Enabled || a.reg.ID != good.ID || !validIntentVersion6572(a.version) {
		t.Fatalf("good: %+v", a.projection())
	}
	b := readManagedTokenFixture6572(t, s, bad.TokenID, bad.OwnerAddress)
	if b.mode != "blocked" || b.eligible || b.effective {
		t.Fatalf("ambiguous: %+v", b.projection())
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	a2 := readManagedTokenFixture6572(t, s, good.TokenID, good.OwnerAddress)
	if a2.version != a.version {
		t.Fatal("bootstrap changed committed version")
	}
	tx, e := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if _, e = readLifecycleToken6572(ctx, tx, good.TokenID, common.HexToAddress("0x9876"), "31337", common.Hash{}); !errors.Is(e, ErrNotFound) {
		t.Fatal("foreign owner", e)
	}
	wrong, e := readLifecycleToken6572(ctx, tx, good.TokenID, good.OwnerAddress, "31338", common.Hash{})
	if e != nil || wrong.eligible || wrong.effective || wrong.state != "blocked" {
		t.Fatal("wrong chain", wrong.projection(), e)
	}
}
func TestIter6572LifecycleSchemaTamper(t *testing.T) {
	s, _, e := openDurableTestFixture6568_1(t, "managed-guard.sqlite")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	ctx := context.Background()
	if e = s.bootstrapLifecycle6572(ctx); e != nil {
		t.Fatal(e)
	}
	if _, e = s.db.Exec(`DROP TRIGGER owner_lifecycle_token_transition_6572`); e != nil {
		t.Fatal(e)
	}
	if e = s.bootstrapLifecycle6572(ctx); e == nil {
		t.Fatal("schema drift accepted")
	}
}
func TestIter6572LifecycleAuditParser(t *testing.T) {
	// Actual 6571 reverify detail layout including quoted metadata and nanos.
	raw := `token=example chain=31337 block=50 block_hash=0x0000000000000000000000000000000000000000000000000000000000001234 contract=0x0000000000000000000000000000000000001234 owner=0x0000000000000000000000000000000000004321 mechanism=owner() name="Example \"Token\"" symbol="MOCK" decimals=18 verified_at=2026-12-14T19:30:39.123456789Z recovery=6571 challenge_id=wch_example`
	a, e := parseApprovalEvidence6572("token_registration_auto_reverified_6571", raw)
	if e != nil || a.name != "Example \"Token\"" || a.challenge != "wch_example" {
		t.Fatal(a, e)
	}
	if _, e = parseApprovalEvidence6572("token_registration_auto_reverified_6571", raw+" extra"); !errors.Is(e, errLifecycleAuthority6572) {
		t.Fatal("extra evidence accepted", e)
	}
	_ = ownerintent.Protocol
}
