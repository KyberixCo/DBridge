package hardening

import (
	"bytes"
	"context"
	"flag"
	"io"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestLegacyConcurrentOpensFromSeparateProcesses(t *testing.T) {
	if args := flag.Args(); len(args) == 2 && args[0] == "legacy-open-peer" {
		var start [1]byte
		if _, err := io.ReadFull(os.Stdin, start[:]); err != nil {
			t.Fatal(err)
		}
		s, err := Open(args[1])
		if err != nil {
			t.Fatal(err)
		}
		defer s.Close()
		rule, err := s.GetRule("old")
		if err != nil || rule.Title != "Legacy" || rule.Content != "Keep this" || rule.Check != nil {
			t.Fatalf("legacy rule should be unchanged with no check: %+v, %v", rule, err)
		}
		return
	}
	if testing.Short() {
		t.Skip("starts OS processes")
	}

	path := seedLegacyRules(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	gateReader, gateWriter, err := os.Pipe()
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	defer gateReader.Close()
	defer gateWriter.Close()

	const peers = 8
	var cmds [peers]*exec.Cmd
	var outputs [peers]bytes.Buffer
	defer func() {
		cancel()
		for _, cmd := range cmds {
			if cmd != nil && cmd.ProcessState == nil {
				_ = cmd.Wait()
			}
		}
	}()
	for i := range cmds {
		cmd := exec.CommandContext(ctx, os.Args[0],
			"-test.run=^TestLegacyConcurrentOpensFromSeparateProcesses$", "--", "legacy-open-peer", path)
		cmd.Stdin = gateReader
		cmd.Stdout, cmd.Stderr = &outputs[i], &outputs[i]
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		cmds[i] = cmd
	}

	var release [peers]byte
	if _, err := gateWriter.Write(release[:]); err != nil {
		t.Fatal(err)
	}
	for i, cmd := range cmds {
		if err := cmd.Wait(); err != nil {
			t.Errorf("peer %d: %v: %s", i, err, outputs[i].String())
		}
	}
}
