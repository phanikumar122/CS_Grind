package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"csgrind/backend/internal/db/migrate"
)

const usage = `usage:
  migrate up
  migrate down [-steps N | -all]
  migrate version

DATABASE_URL must be set in the environment.
`

func main() {
	if err := run(os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
}

func run(args []string, getenv func(string) string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}

	databaseURL := getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	switch args[0] {
	case "up":
		status, err := migrate.Up(databaseURL)
		if err != nil {
			return err
		}
		return printStatus(stdout, status)

	case "down":
		fs := flag.NewFlagSet("down", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		steps := fs.Int("steps", 1, "number of migrations to revert")
		all := fs.Bool("all", false, "revert every applied migration")
		if err := fs.Parse(args[1:]); err != nil {
			return fmt.Errorf("parse down flags: %w", err)
		}
		if fs.NArg() > 0 {
			return fmt.Errorf("unexpected arguments: %v", fs.Args())
		}
		if *all {
			*steps = 0
		} else if *steps < 1 {
			return errors.New("-steps must be at least 1 (or use -all)")
		}
		status, err := migrate.DownSteps(databaseURL, *steps)
		if err != nil {
			return err
		}
		return printStatus(stdout, status)

	case "version":
		status, err := migrate.Version(databaseURL)
		if err != nil {
			return err
		}
		return printStatus(stdout, status)

	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func printStatus(w io.Writer, status migrate.Status) error {
	_, err := fmt.Fprintf(w, "version=%d dirty=%t\n", status.Version, status.Dirty)
	return err
}
