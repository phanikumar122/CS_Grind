package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"csgrind/backend/internal/db"
	"csgrind/backend/internal/repositories"
	"csgrind/backend/internal/services"
)

const usage = `usage:
  admin create-admin --email EMAIL [--name NAME]

The password is read interactively from the terminal (or stdin when piped).
DATABASE_URL must be set in the environment.
`

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] != "create-admin" {
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}

	flags := flag.NewFlagSet("create-admin", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	email := flags.String("email", "", "admin email address")
	name := flags.String("name", "Admin", "admin display name")
	if err := flags.Parse(args[1:]); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected arguments: %v", flags.Args())
	}
	if strings.TrimSpace(*email) == "" {
		return errors.New("--email is required")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}

	reader := newPasswordReader(stdin, stderr)
	password, err := reader.Read("Password: ")
	if err != nil {
		return fmt.Errorf("read password: %w", err)
	}
	confirm, err := reader.Read("Confirm password: ")
	if err != nil {
		return fmt.Errorf("read password confirmation: %w", err)
	}
	if password != confirm {
		return errors.New("passwords do not match")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	admin, err := services.NewAdminService(repositories.New(pool)).CreateAdmin(ctx, *name, *email, password)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "created admin: %s (%s)\n", admin.Email, admin.ID)
	return nil
}

type passwordReader struct {
	in   io.Reader
	out  io.Writer
	file *os.File
	br   *bufio.Reader
}

func newPasswordReader(in io.Reader, out io.Writer) *passwordReader {
	pr := &passwordReader{in: in, out: out}
	if f, ok := in.(*os.File); ok {
		pr.file = f
	}
	pr.br = bufio.NewReader(in)
	return pr
}

func (p *passwordReader) Read(prompt string) (string, error) {
	if p.file != nil && term.IsTerminal(int(p.file.Fd())) {
		fmt.Fprint(p.out, prompt)
		bytes, err := term.ReadPassword(int(p.file.Fd()))
		fmt.Fprintln(p.out)
		if err != nil {
			return "", err
		}
		return string(bytes), nil
	}

	_, _ = fmt.Fprint(p.out, prompt)
	line, err := p.br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	if errors.Is(err, io.EOF) && line == "" {
		return "", errors.New("no password provided on stdin")
	}
	return strings.TrimRight(line, "\r\n"), nil
}
