// resources validates or loads the verified, editorial resource catalogue.
package main

import (
	"context"
	"csgrind/backend/internal/db"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/resourcecatalogue"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "resources:", err)
		os.Exit(1)
	}
}
func run() error {
	file := flag.String("file", "", "alternate reviewed catalogue JSON")
	apply := flag.Bool("apply", false, "load the catalogue into DATABASE_URL; otherwise validate only")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected arguments")
	}
	catalogue, err := resourcecatalogue.Embedded()
	if *file != "" {
		data, readErr := os.ReadFile(*file)
		if readErr != nil {
			return readErr
		}
		catalogue, err = resourcecatalogue.Parse(data)
	}
	if err != nil {
		return err
	}
	fmt.Printf("catalogue valid: resources=%d mapping_groups=%d\n", len(catalogue.Resources), len(catalogue.Bindings))
	if !*apply {
		return nil
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is required with -apply")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.Open(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	summary, err := resourcecatalogue.Load(ctx, repositories.New(pool), catalogue)
	if err != nil {
		return err
	}
	fmt.Printf("catalogue loaded: resources=%d links=%d preserved_unapproved_or_deleted=%d\n", summary.Resources, summary.Bindings, summary.Skipped)
	return nil
}
