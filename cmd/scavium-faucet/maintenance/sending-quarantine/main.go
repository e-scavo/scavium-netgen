//go:build linux

// sending-quarantine is a deliberately gated OFFLINE operator workflow.
// A quarantine marks the outcome UNKNOWN; it cannot send or retry a payment.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ethereum/go-ethereum/common"
	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

type operatorResult6488_16 struct {
	Decision          string `json:"decision"`
	ClaimID           string `json:"claim_id"`
	Classification    string `json:"classification"`
	OriginalUpdatedAt string `json:"original_updated_at"`
	PayoutAuthorized  bool   `json:"payout_authorized"`
	RequeueAuthorized bool   `json:"requeue_authorized"`
	RecipientBlocked  bool   `json:"recipient_blocked"`
	EvidenceSHA256    string `json:"evidence_sha256,omitempty"`
	BackupSHA256      string `json:"backup_sha256,omitempty"`
}

func shaFile6488_16(path string, limit int64) (string, []byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", nil, err
	}
	if !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > limit {
		return "", nil, errors.New("evidence file must be regular, nonempty and within size limit")
	}
	h := sha256.New()
	var copyOut io.Writer = h
	var b strings.Builder
	if st.Size() <= 64*1024 {
		copyOut = io.MultiWriter(h, &b)
	}
	n, err := io.CopyN(copyOut, f, st.Size())
	if err != nil || n != st.Size() {
		return "", nil, errors.New("evidence file changed during hashing")
	}
	return hex.EncodeToString(h.Sum(nil)), []byte(b.String()), nil
}

func acquireExistingFileLock6488_16(path string) (*os.File, error) {
	// The live signer uses a permanent inode with no symlink and one hardlink.
	// Do not create/unlink/rewrite or accidentally lock a substituted inode.
	before, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, errors.New("unsafe lock file type")
	}
	f, err := os.OpenFile(path, os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	fail := func(e error) (*os.File, error) { _ = f.Close(); return nil, e }
	stat, err := f.Stat()
	if err != nil || !os.SameFile(stat, before) {
		return fail(errors.New("lock pathname changed"))
	}
	if info, ok := stat.Sys().(*syscall.Stat_t); !ok || info.Nlink != 1 {
		return fail(errors.New("unsafe lock inode"))
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fail(errors.New("lock held: service may be active"))
	}
	after, err := os.Lstat(path)
	if err != nil || !os.SameFile(stat, after) {
		return fail(errors.New("lock pathname changed during acquisition"))
	}
	return f, nil
}

func run6488_16(ctx context.Context, args []string, w io.Writer) error {
	fs := flag.NewFlagSet("sending-quarantine", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	database := fs.String("database", "", "existing SQLite database")
	claimID := fs.String("claim-id", "", "exact ambiguous sending claim ID")
	recipient := fs.String("recipient", "", "public recipient")
	sender := fs.String("sender", "", "public signing wallet")
	chainID := fs.Int64("chain-id", 0, "expected EVM chain ID")
	updated := fs.String("expected-updated-at", "", "original sending timestamp in RFC3339Nano")
	backup := fs.String("backup", "", "pre-existing independent SQLite .backup snapshot")
	evidence := fs.String("evidence-file", "", "operator-authored incident review (digest persisted)")
	actor := fs.String("operator", "", "operator identity")
	apply := fs.Bool("apply", false, "perform permanent recipient quarantine, NEVER a payout")
	authorize := fs.String("authorize", "", "exact QUARANTINE:<claim-id> acknowledgement")
	ackStopped := fs.Bool("ack-service-stopped", false, "operator certifies service is stopped")
	ackUnknown := fs.Bool("ack-network-outcome-unknown", false, "accept no negative proof of broadcast")
	ackNoResend := fs.Bool("ack-no-resend", false, "accept permanent no-requeue/no-resend containment")
	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			fmt.Fprintln(w, "sending-quarantine: offline Linux-only containment; NO payout or retry authorized")
			fmt.Fprintln(w, "Default: read-only inspect. --apply: irreversible paused/recipient block with backup, evidence and explicit approval.")
			fmt.Fprintln(w, "The operator evidence file must contain the claim ID, public recipient/sender, chain ID, and network_outcome_unknown.")
			fs.SetOutput(w)
			fs.PrintDefaults()
			return nil
		}
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *database == "" || *claimID == "" || *chainID <= 0 {
		return errors.New("--database, --claim-id and --chain-id required")
	}
	s, err := sqlite.OpenBroadcastRecoveryReadOnly6410(ctx, *database)
	if err != nil {
		return err
	}
	inventory, err := s.InspectSendingRecoveryEvidence(ctx)
	_ = s.Close()
	if err != nil {
		return err
	}
	if len(inventory) != 1 || inventory[0].ClaimID != *claimID || inventory[0].Classification != sqlite.SendingNoJournal {
		return errors.New("cannot authorize: require exactly one unknown-broadcast sending claim without journal")
	}
	snapshot := inventory[0].UpdatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00")
	result := operatorResult6488_16{Decision: "inspection_only", ClaimID: *claimID, Classification: inventory[0].Classification,
		OriginalUpdatedAt: snapshot, PayoutAuthorized: false, RequeueAuthorized: false}
	if !*apply {
		return json.NewEncoder(w).Encode(result)
	}
	if *authorize != "QUARANTINE:"+*claimID || !*ackStopped || !*ackUnknown || !*ackNoResend {
		return errors.New("missing exact operator authorization and three independent safety acknowledgements")
	}
	if !common.IsHexAddress(*sender) || !common.IsHexAddress(*recipient) || *updated != snapshot || *actor == "" {
		return errors.New("invalid sender/recipient/actor or changed original timestamp")
	}
	if *backup == "" || *evidence == "" {
		return errors.New("offline backup and separate evidence-file required")
	}
	dbAbs, err := filepath.Abs(*database)
	if err != nil {
		return err
	}
	backupAbs, err := filepath.Abs(*backup)
	if err != nil {
		return err
	}
	if backupAbs == dbAbs {
		return errors.New("backup must be independent of live database")
	}
	// Backup must contain the same unresolved sending reservation. This guards
	// against authorizing against an unrelated or obsolete backup file.
	bs, err := sqlite.OpenBroadcastRecoveryReadOnly6410(ctx, *backup)
	if err != nil {
		return fmt.Errorf("backup inspection: %w", err)
	}
	bi, berr := bs.InspectSendingRecoveryEvidence(ctx)
	_ = bs.Close()
	if berr != nil || len(bi) != 1 || bi[0].ClaimID != *claimID || bi[0].Classification != sqlite.SendingNoJournal || bi[0].UpdatedAt.UTC().Format("2006-01-02T15:04:05.999999999Z07:00") != snapshot {
		return errors.New("backup does not independently preserve same ambiguous reservation")
	}
	backupHash, _, err := shaFile6488_16(*backup, 1024*1024*1024)
	if err != nil {
		return fmt.Errorf("backup checksum: %w", err)
	}
	evidenceHash, review, err := shaFile6488_16(*evidence, 64*1024)
	if err != nil {
		return fmt.Errorf("operator evidence: %w", err)
	}
	// Require the independent operator narrative to identify the precise claim,
	// public parties and chain. It may be text or JSON, but must be specific.
	for _, needle := range []string{*claimID, *recipient, *sender, fmt.Sprint(*chainID), "network_outcome_unknown"} {
		if !strings.Contains(strings.ToLower(string(review)), strings.ToLower(needle)) {
			return errors.New("operator evidence must identify claim, sender, recipient, chain and network_outcome_unknown")
		}
	}
	// An active signer owns this file via flock. Do not remove the file; acquire
	// a non-blocking lock only while committing the quarantine.
	lockName := fmt.Sprintf("chain-%d-%s.lock", *chainID, common.HexToAddress(*sender).Hex())
	lockPath := filepath.Join(filepath.Dir(dbAbs), ".scavium-faucet-sender-locks", lockName)
	// Lock both the live sender DATABASE inode and the per-chain signer inode.
	// Merely observing systemd inactive is not proof no second process is live.
	dbLock, err := acquireExistingFileLock6488_16(dbAbs + ".sender.lock")
	if err != nil {
		return fmt.Errorf("exclusive live sender database lock required: %w", err)
	}
	defer dbLock.Close()
	lf, err := acquireExistingFileLock6488_16(lockPath)
	if err != nil {
		return fmt.Errorf("exclusive signer identity lock required: %w", err)
	}
	defer lf.Close()

	// The write-open applies any new migrations ONLY after all external evidence
	// gates succeeded. Its SQL CAS rechecks live state and network barriers.
	store, err := sqlite.Open(dbAbs)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.QuarantineUnknownSending6488_16(ctx, sqlite.OperatorSendingQuarantine6488_16{
		ClaimID: *claimID, Recipient: *recipient, SenderAddress: *sender, OperatorID: *actor, ChainID: *chainID,
		OriginalUpdatedAt: *updated, EvidenceSHA256: evidenceHash, BackupSHA256: backupHash,
	}); err != nil {
		return err
	}
	result.Decision = "quarantined_unknown_network_outcome"
	result.RecipientBlocked = true
	result.EvidenceSHA256 = evidenceHash
	result.BackupSHA256 = backupHash
	return json.NewEncoder(w).Encode(result)
}

func main() {
	if err := run6488_16(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sending-quarantine: refused:", err)
		os.Exit(1)
	}
}
