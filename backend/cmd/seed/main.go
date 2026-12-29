package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"syscall"
	"time"

	"csgrind/backend/internal/db"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/resourcecatalogue"
	"csgrind/backend/internal/seed"
	"csgrind/backend/seeds"
)

const connectTimeout = 10 * time.Second

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fsFlags := flag.NewFlagSet("seed", flag.ContinueOnError)
	fsFlags.SetOutput(io.Discard)
	dir := fsFlags.String("dir", "", "seed directory to read instead of the embedded set")
	validateOnly := fsFlags.Bool("validate-only", false, "validate the seed set without a database connection")
	quotesOnly := fsFlags.Bool("quotes-only", false, "validate/load only quotes.yaml (no curriculum files required)")
	if err := fsFlags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if fsFlags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", fsFlags.Args())
	}

	var seedFS fs.FS = seeds.FS
	if *dir != "" {
		info, err := os.Stat(*dir)
		if err != nil {
			return fmt.Errorf("seed directory: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("seed directory %q is not a directory", *dir)
		}
		seedFS = os.DirFS(*dir)
	}

	var bundle *seed.Bundle
	var quotesFile seed.QuotesFile
	var quotesDigest string
	if *quotesOnly {
		var err error
		quotesFile, quotesDigest, err = seed.LoadQuotesFS(seedFS)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "quotes valid: quotes=%d\n", len(quotesFile.Quotes))
	} else {
		var err error
		bundle, err = seed.LoadFS(seedFS)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "seed valid: curriculum_files=%d schedule_days=%d quotes=%d\n",
			len(bundle.Curriculum), countDays(bundle), len(bundle.Quotes.Quotes))
	}
	if *validateOnly {
		return nil
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required unless -validate-only is set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	connectCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	pool, err := db.Open(connectCtx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	loader := seed.NewLoader(repositories.New(pool))
	if *quotesOnly {
		count, err := loader.LoadQuotes(ctx, quotesFile, quotesDigest)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "quotes loaded: quotes=%d\n", count)
		fmt.Fprintf(stdout, "digest: quotes=%s\n", quotesDigest)
		return nil
	}

	summary, err := loader.Load(ctx, bundle)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "seed loaded: subjects=%d topics=%d subtopics=%d schedule_days=%d quotes=%d\n",
		summary.Subjects, summary.Topics, summary.Subtopics, summary.ScheduleDays, summary.Quotes)
	fmt.Fprintf(stdout, "digests: curriculum=%s quotes=%s\n", bundle.CurriculumDigest, bundle.QuotesDigest)
	if *dir == "" {
		catalogue, err := resourcecatalogue.Embedded()
		if err != nil {
			return err
		}
		result, err := resourcecatalogue.Load(ctx, repositories.New(pool), catalogue)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "resources loaded: resources=%d links=%d preserved=%d\n", result.Resources, result.Bindings, result.Skipped)
	}
	return nil
}

func countDays(bundle *seed.Bundle) int {
	total := 0
	for i := range bundle.Curriculum {
		total += len(bundle.Curriculum[i].Days)
	}
	return total
}
