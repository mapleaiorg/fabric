// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/mapleaiorg/fabric/common/metadata"
	"github.com/spf13/cobra"
)

// Process exit codes used by every command. They are part of the CLI contract
// and are documented in 'maple --help' and in the state intelligence guide.
const (
	// exitOK means the command completed and, for 'intel eval', the verdict is
	// ALLOW.
	exitOK = 0
	// exitDeny means 'intel eval' produced a DENY verdict.
	exitDeny = 1
	// exitReviewOrError means 'intel eval' produced a REVIEW verdict, or any
	// command failed with an error.
	exitReviewOrError = 2
)

// exitCodeError carries a process exit code that is not itself an error
// condition. 'maple intel eval' uses it to report DENY and REVIEW verdicts
// without printing an "Error:" line: the decision has already been rendered.
type exitCodeError struct {
	code int
}

// Error implements the error interface.
func (e exitCodeError) Error() string {
	return fmt.Sprintf("exit status %d", e.code)
}

// NewRootCommand builds the complete maple command tree. stdout and stderr are
// injected so that the command tree can be exercised from tests.
func NewRootCommand(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:   "maple",
		Short: "MapleAI Fabric programmable state intelligence toolkit",
		Long: `maple is the command-line toolkit for MapleAI Fabric's programmable state
intelligence layer. It evaluates declarative, auditable "state intents" against
a permissioned state snapshot and explicit authority evidence, entirely
offline. It never contacts a peer, submits a transaction, or changes consensus.

An intent pins a channel, chaincode and function, declares the state it reads,
the preconditions that must hold, the authority that must have signed off, and
the effects it proposes. Evaluation is deterministic and yields an ALLOW, DENY
or REVIEW decision with a risk score, ordered reasons and a canonical SHA-256
digest for audit.

Common commands:
  maple version                         print version and build metadata
  maple banner                          print the MapleAI Fabric banner
  maple intel eval -f intent.yaml -s state.json
  maple intel lint -f intent.yaml
  maple intel digest -f intent.yaml

Exit codes:
  0  success (and ALLOW for 'intel eval')
  1  'intel eval' returned DENY, or 'intel lint' found fatal problems
  2  'intel eval' returned REVIEW, or the command failed

Exit codes are part of the automation contract: scripts may branch on them
without parsing output.`,
		Version:       metadata.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(
		newVersionCommand(),
		newBannerCommand(stdout),
		newIntelCommand(stdout, stderr),
	)
	return root
}

// Execute runs the maple command tree with args and returns the process exit
// code. Error diagnostics are written to stderr; verdict exit codes are silent.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := NewRootCommand(stdout, stderr)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return exitOK
	}
	if exitErr, ok := errors.AsType[exitCodeError](err); ok {
		return exitErr.code
	}
	fmt.Fprintf(stderr, "Error: %v\n", err)
	return exitReviewOrError
}
