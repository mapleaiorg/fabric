// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"

	"github.com/mapleaiorg/fabric/pkg/stateintel"
	"github.com/spf13/cobra"
)

// newLintCommand returns the 'maple intel lint' command.
func newLintCommand(stdout io.Writer) *cobra.Command {
	var (
		intentFile   string
		outputFormat string
	)
	cmd := &cobra.Command{
		Use:   "lint",
		Short: "Report structural problems and advisory warnings for an intent",
		Long: `Check an intent document against the state intent schema and report every
structural problem plus deterministic advisory warnings (missing preconditions,
writes outside the declared read-set, duplicate declarations, ...).

Lint is static: it does not read state and therefore cannot compute risk or a
verdict. Use 'maple intel eval' for a full decision.

Exit codes:
  0  no fatal problems (warnings may still have been reported)
  1  at least one fatal problem
  2  the command failed (unreadable file, malformed document)`,
		Example: `  maple intel lint -f intent.yaml
  maple intel lint -f intent.yaml -o json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateOutputFormat(outputFormat); err != nil {
				return err
			}
			intent, err := loadIntent(intentFile)
			if err != nil {
				return err
			}
			problems := stateintel.Lint(intent)
			fatal, _, _ := summarizeCounts(problems)
			report := lintReport{
				IntentID:   intent.ID,
				Valid:      fatal == 0,
				FatalCount: fatal,
				Problems:   normalizeProblems(problems),
			}
			if outputFormat == outputJSON {
				if err := writeJSON(stdout, report); err != nil {
					return err
				}
			} else if err := writeLintTable(stdout, report); err != nil {
				return err
			}
			if fatal > 0 {
				return exitCodeError{code: exitDeny}
			}
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&intentFile, "file", "f", "", "path to the intent document (JSON or YAML, required)")
	flags.StringVarP(&outputFormat, "output", "o", outputTable, "output format: table or json")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

// newDigestCommand returns the 'maple intel digest' command.
func newDigestCommand(stdout io.Writer) *cobra.Command {
	var (
		intentFile   string
		outputFormat string
	)
	cmd := &cobra.Command{
		Use:   "digest",
		Short: "Print the canonical SHA-256 digest of an intent",
		Long: `Print the canonical, domain-separated SHA-256 digest of a valid intent.

The digest is the audit address of the intent: it is stable across JSON/YAML
formatting and across reordering of the semantically unordered fields (reads,
preconditions, required MSP IDs and required roles). Effect order is significant
because it is the order in which effects are applied. Invalid intents are
rejected rather than hashed; use 'maple intel lint' to see why.

Exit codes:
  0  digest printed
  2  the intent is invalid or the command failed`,
		Example: `  maple intel digest -f intent.yaml
  maple intel digest -f intent.yaml -o json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := validateOutputFormat(outputFormat); err != nil {
				return err
			}
			intent, err := loadIntent(intentFile)
			if err != nil {
				return err
			}
			digest, err := intent.Digest()
			if err != nil {
				return fmt.Errorf("cannot digest intent: %w", err)
			}
			if outputFormat == outputJSON {
				return writeJSON(stdout, digestReport{
					IntentID:   intent.ID,
					APIVersion: stateintel.APIVersion,
					Digest:     digest.String(),
				})
			}
			_, err = fmt.Fprintf(stdout, "%s  %s\n", digest, intent.ID)
			return err
		},
	}
	flags := cmd.Flags()
	flags.StringVarP(&intentFile, "file", "f", "", "path to the intent document (JSON or YAML, required)")
	flags.StringVarP(&outputFormat, "output", "o", outputTable, "output format: text or json")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}
