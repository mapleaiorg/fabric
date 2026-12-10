// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"io"

	"github.com/spf13/cobra"
)

// newIntelCommand returns the 'maple intel' command group.
func newIntelCommand(stdout, stderr io.Writer) *cobra.Command {
	intel := &cobra.Command{
		Use:   "intel",
		Short: "Evaluate, lint and digest programmable state intents",
		Long: `Work with programmable state intents: declarative, auditable proposals to
mutate permissioned shared state under explicit authority.

Subcommands:
  eval     evaluate an intent against a state snapshot and authority evidence
  lint     report structural problems and advisory warnings for an intent
  digest   print the canonical SHA-256 digest of an intent

All subcommands are offline and deterministic: they read files, never contact a
peer, and never submit a transaction.`,
		Args: cobra.NoArgs,
	}
	intel.AddCommand(
		newEvalCommand(stdout),
		newLintCommand(stdout),
		newDigestCommand(stdout),
	)
	return intel
}
