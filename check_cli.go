package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"oramcp/backend/hardening"
	"oramcp/backend/repocheck"
)

func runCheckCLI(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, open func() (*hardening.Store, error)) int {
	fs := flag.NewFlagSet("dbridge check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("path", ".", "Git worktree or a directory inside it")
	staged := fs.Bool("staged", false, "check only staged changes from the Git index")
	approve := fs.String("approve-command", "", "interactively approve the command in a rule by ID")
	revoke := fs.String("revoke-command", "", "revoke the local command approval for a rule ID")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: dbridge check [--staged | --approve-command <rule-id> | --revoke-command <rule-id>] [--path <dir>]")
		fs.PrintDefaults()
		fmt.Fprintln(fs.Output(), "Exit status: 0 no MUST violations; 1 MUST violations; 2 check incomplete.")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 || (*approve != "" && *revoke != "") || (*staged && (*approve != "" || *revoke != "")) {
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
	if *approve != "" {
		rule, err := store.GetRule(*approve)
		if err != nil {
			return fail(err)
		}
		if rule.Check == nil || rule.Check.Kind != hardening.CheckCommand {
			return fail(errors.New("rule does not define a command check"))
		}
		if f, ok := stdin.(*os.File); ok {
			info, err := f.Stat()
			if err != nil || info.Mode()&os.ModeCharDevice == 0 {
				return fail(errors.New("interactive terminal required to approve a command"))
			}
		}
		if stdin == nil {
			return fail(errors.New("interactive terminal required to approve a command"))
		}
		argv, _ := json.Marshal(rule.Check.Argv)
		fmt.Fprintf(stderr, "Repository: %q\nRule: %q\nCommand: %s\nThis command runs with your local permissions. Type the rule ID %q to approve: ", repo.Root, rule.Title, argv, rule.ID)
		answer, err := bufio.NewReader(io.LimitReader(stdin, 4096)).ReadString('\n')
		if err != nil || strings.TrimSpace(answer) != rule.ID {
			return fail(errors.New("command not approved"))
		}
		if err := repo.ApproveCommand(ctx, store, rule); err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "Approved command for this repository and rule version.")
		return 0
	}
	if *revoke != "" {
		if err := repo.RevokeCommand(ctx, store, *revoke); err != nil {
			return fail(err)
		}
		fmt.Fprintln(stdout, "Revoked local command approval.")
		return 0
	}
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
