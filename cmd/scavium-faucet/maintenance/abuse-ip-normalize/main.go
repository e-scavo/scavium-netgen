// Command abuse-ip-normalize is an operator-only, bounded maintenance tool.
// It is never invoked by faucet startup and does not run unless both --apply
// and --backup-confirmed are provided. Take a consistent SQLite backup first.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"scavium-netgen/cmd/scavium-faucet/internal/store/sqlite"
)

func run(ctx context.Context, args []string, output io.Writer) error {
	flags := flag.NewFlagSet("abuse-ip-normalize", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	database := flags.String("database", "", "path to an EXISTING faucet SQLite database")
	apply := flags.Bool("apply", false, "explicitly authorize bounded IP normalization")
	backup := flags.Bool("backup-confirmed", false, "confirm consistent database backup exists")
	verifyOnly := flags.Bool("verify-only", false, "read-only schema verification; no apply or backup required")
	preview := flags.Bool("preview", false, "read-only paged summary of canonical, alias and invalid legacy IP evidence")
	checkNormalized := flags.Bool("check-normalized", false, "read-only check of residual IP aliases in a complete bounded range; fails if aliases or unfinished pages remain")
	after := flags.Int64("after-id", 0, "resume cursor from last successful page")
	through := flags.Int64("through-id", -1, "optional fixed high-water for preview or authorized apply (keep run bounded)")
	size := flags.Int("page-size", 256, "records per transaction (1 to 512)")
	maxPages := flags.Int("max-pages", 1, "maximum pages to commit (1 to 100)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("arguments: %w", err)
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *verifyOnly {
		if *apply || *backup || *preview || *checkNormalized {
			return errors.New("--verify-only must not be combined with other modes")
		}
		var invalid bool
		flags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "after-id", "through-id", "page-size", "max-pages":
				invalid = true
			}
		})
		if invalid {
			return errors.New("--verify-only does not accept page/cursor controls")
		}
	} else if *preview || *checkNormalized {
		if *apply || *backup || (*preview && *checkNormalized) {
			return errors.New("read-only --preview/--check-normalized cannot be combined with another operation or authorization")
		}
	} else if !*apply || !*backup {
		return errors.New("refusing to alter database: both --apply and --backup-confirmed are required")
	}
	providedThrough := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "through-id" {
			providedThrough = true
		}
	})
	if providedThrough && (*verifyOnly || *through < 0) {
		return errors.New("--through-id requires preview, check-normalized or apply and a nonnegative high-water")
	}
	if *checkNormalized && !providedThrough {
		return errors.New("--check-normalized requires explicit --through-id from the completed preview/apply window")
	}
	if providedThrough && *after > *through {
		return errors.New("--after-id cannot exceed --through-id")
	}
	if *database == "" {
		return errors.New("--database requires the path to an existing SQLite file")
	}
	if *size < 1 || *size > 512 || *after < 0 || *maxPages < 1 || *maxPages > 100 {
		return errors.New("invalid page-size, after-id or max-pages bound")
	}
	info, err := os.Lstat(*database)
	if err != nil {
		return fmt.Errorf("inspect database: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("database must be a regular file, not a directory or symlink")
	}
	if *verifyOnly {
		if err := sqlite.VerifyExistingAbuseIPMaintenanceContext(ctx, *database); err != nil {
			return fmt.Errorf("read-only verification: %w", err)
		}
		_, err := fmt.Fprintln(output, "verified=true mode=read-only migrations=complete selected-guards=verified target=verified")
		return err
	}
	if *preview || *checkNormalized {
		s, err := sqlite.OpenAbuseIPPreviewContext(ctx, *database)
		if err != nil {
			return fmt.Errorf("open readonly legacy IP preview: %w", err)
		}
		defer s.Close()
		throughID := *through
		if !providedThrough {
			throughID, err = s.LegacyAbuseSignalIPHighWater6207(ctx)
			if err != nil {
				return fmt.Errorf("read preview high-water: %w", err)
			}
		}
		cursor := *after
		var scanned, aliases, canonical, invalid int
		complete := false
		for i := 0; i < *maxPages; i++ {
			page, pageErr := s.PreviewLegacyAbuseSignalIPsThrough(ctx, cursor, *size, throughID)
			if pageErr != nil {
				return fmt.Errorf("preview page %d after cursor %d: %w", i+1, cursor, pageErr)
			}
			cursor = page.NextID
			scanned += page.Scanned
			aliases += page.WouldUpdate
			canonical += page.AlreadyCanonical
			invalid += page.Invalid
			complete = page.Complete
			if *checkNormalized {
				_, err = fmt.Fprintf(output, "check-page=%d scanned=%d remaining-aliases=%d invalid=%d next-id=%d complete=%t through-id=%d\n", i+1, page.Scanned, page.WouldUpdate, page.Invalid, cursor, page.Complete, throughID)
			} else {
				_, err = fmt.Fprintf(output, "preview-page=%d scanned=%d would-update=%d canonical=%d invalid=%d next-id=%d complete=%t through-id=%d\n", i+1, page.Scanned, page.WouldUpdate, page.AlreadyCanonical, page.Invalid, cursor, page.Complete, throughID)
			}
			if err != nil {
				return err
			}
			if complete {
				break
			}
		}
		if *checkNormalized {
			// Iter6233: only the explicitly scanned interval can be certified.
			// A truncated scan or even one residual alias must not return success.
			_, err = fmt.Fprintf(output, "check-total-scanned=%d remaining-aliases=%d invalid=%d range-after-id=%d next-id=%d complete=%t alias-free=%t through-id=%d\n", scanned, aliases, invalid, *after, cursor, complete, complete && aliases == 0, throughID)
			if err != nil {
				return err
			}
			if !complete {
				return errors.New("normalization postcheck incomplete: continue from next-id with same through-id; no complete range certified")
			}
			if aliases != 0 {
				return fmt.Errorf("normalization postcheck found %d remaining aliases in scanned range", aliases)
			}
			return nil
		}
		_, err = fmt.Fprintf(output, "preview-total-scanned=%d would-update=%d canonical=%d invalid=%d next-id=%d complete=%t through-id=%d\n", scanned, aliases, canonical, invalid, cursor, complete, throughID)
		return err
	}
	s, err := sqlite.OpenAbuseIPMaintenanceContext(ctx, *database)
	if err != nil {
		return fmt.Errorf("open existing maintenance database (without schema migration): %w", err)
	}
	defer s.Close()
	cursor := *after
	var totalScanned, totalUpdated int
	complete := false
	for i := 0; i < *maxPages; i++ {
		var page sqlite.LegacyAbuseIPNormalizationPage
		var pageErr error
		if providedThrough {
			page, pageErr = s.NormalizeLegacyAbuseSignalIPsThrough(ctx, cursor, *size, *through)
		} else {
			page, pageErr = s.NormalizeLegacyAbuseSignalIPs(ctx, cursor, *size)
		}
		if pageErr != nil {
			return fmt.Errorf("page %d after cursor %d: %w", i+1, cursor, pageErr)
		}
		cursor = page.NextID
		totalScanned += page.Scanned
		totalUpdated += page.Updated
		complete = page.Complete
		if providedThrough {
			_, err = fmt.Fprintf(output, "page=%d scanned=%d updated=%d next-id=%d complete=%t through-id=%d\n", i+1, page.Scanned, page.Updated, cursor, complete, *through)
		} else {
			_, err = fmt.Fprintf(output, "page=%d scanned=%d updated=%d next-id=%d complete=%t\n", i+1, page.Scanned, page.Updated, cursor, complete)
		}
		if err != nil {
			return err
		}
		if complete {
			break
		}
	}
	if providedThrough {
		_, err = fmt.Fprintf(output, "apply-total-scanned=%d updated=%d next-id=%d complete=%t through-id=%d\n", totalScanned, totalUpdated, cursor, complete, *through)
	} else {
		_, err = fmt.Fprintf(output, "apply-total-scanned=%d updated=%d next-id=%d complete=%t\n", totalScanned, totalUpdated, cursor, complete)
	}
	return err
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "abuse-ip-normalize:", err)
		os.Exit(1)
	}
}
