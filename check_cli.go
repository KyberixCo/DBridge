package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"

	"oramcp/backend/hardening"
	"oramcp/backend/repocheck"
)

func runCheckCLI(ctx context.Context, args []string, _ io.Reader, stdout, stderr io.Writer, open func() (*hardening.Store, error)) int {
	fs := flag.NewFlagSet("dbridge check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("path", ".", "Git worktree or a directory inside it")
	staged := fs.Bool("staged", false, "check only staged changes from the Git index")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: dbridge check [--staged] [--path <dir>]")
		fs.PrintDefaults()
		fmt.Fprintln(fs.Output(), "Exit status: 0 no MUST violations; 1 MUST violations; 2 check incomplete.")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fs.Usage()
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "dbridge check: %v\n", err)
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	repo, err := repocheck.OpenRepository(ctx, *path)
	if err != nil {
		return fail(err)
	}
	store, err := open()
	if err != nil {
		return fail(err)
	}
	defer store.Close()
	findings, err := repo.Evaluate(ctx, store, *staged)
	if err != nil {
		return fail(err)
	}
	exit := 0
	for _, f := range findings {
		fmt.Fprintf(stdout, "%s %q %q\n", strings.ToUpper(f.Rule.Severity), f.Path, f.Rule.Title)
		if f.Rule.Severity == hardening.SeverityMust {
			exit = 1
		}
	}
	return exit
}
