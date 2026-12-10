// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io"
	"time"

	"github.com/mapleaiorg/fabric/pkg/stateintel"
	"github.com/spf13/cobra"
)

// newEvalCommand returns the 'maple intel eval' command.
func newEvalCommand(stdout io.Writer) *cobra.Command {
	var (
		intentFile        string
		stateFile         string
		authorityFile     string
		outputFormat      string
		nowFlag           string
		reviewThreshold   int
		denyThreshold     int
		maxEffects        int
		allowUnauthorized bool
		protectedPrefixes []string
	)

	cmd := &cobra.Command{
		Use:   "eval",
		Short: "Evaluate an intent and print the resulting decision",
		Long: `Evaluate a state intent against a state snapshot and explicit authority
evidence, then print the deterministic decision: ALLOW, DENY or REVIEW with a
risk score, ordered reasons, canonical intent and state digests, and the policy
that produced it.

Evaluation is entirely offline. The state snapshot and the authority evidence
must be supplied by the caller; this command never contacts a peer. Without
authority evidence any intent that requires authority is denied, because
authority can never be assumed.

Exit codes:
  0  ALLOW
  1  DENY
  2  REVIEW, or the command failed (invalid input, unreadable file, bad flags)

Policy thresholds are configurable; zero values select the package defaults
(review at risk 40, deny at risk 80, at most 32 effects).`,
		Example: `  # Evaluate the sample transfer intent.
  maple intel eval -f intent_transfer.yaml -s state.json -a signers.yaml

  # Machine-readable output for an audit pipeline.
  maple intel eval -f intent.yaml -s state.json -o json

  # Escalate earlier: review at risk 10, deny at risk 20.
  maple intel eval -f intent.yaml -s state.json --review-threshold 10 --deny-threshold 20

  # Record a deterministic evaluation timestamp (excluded from all digests).
  maple intel eval -f intent.yaml -s state.json --now 2026-01-02T15:04:05Z`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := validateOutputFormat(outputFormat); err != nil {
				return err
			}
			intent, err := loadIntent(intentFile)
			if err != nil {
				return err
			}
			state, err := loadState(stateFile)
			if err != nil {
				return err
			}
			var signers []stateintel.Signer
			if authorityFile != "" {
				signers, err = loadSigners(authorityFile)
				if err != nil {
					return err
				}
			}

			policy := stateintel.Policy{
				ReviewRiskThreshold:  reviewThreshold,
				DenyRiskThreshold:    denyThreshold,
				MaxEffects:           maxEffects,
				AllowUnauthorized:    allowUnauthorized,
				ProtectedKeyPrefixes: protectedPrefixes,
			}
			var options []stateintel.Option
			if nowFlag != "" {
				evaluatedAt, err := time.Parse(time.RFC3339, nowFlag)
				if err != nil {
					return fmt.Errorf("invalid --now value %q: expected RFC3339, for example 2026-01-02T15:04:05Z", nowFlag)
				}
				options = append(options, stateintel.WithClock(func() time.Time { return evaluatedAt }))
			}
			evaluator, err := stateintel.NewEvaluator(policy, options...)
			if err != nil {
				return fmt.Errorf("invalid policy: %w", err)
			}
			decision, err := evaluator.Evaluate(intent, stateintel.Environment{
				State:   state,
				Signers: signers,
			})
			if err != nil {
				return err
			}

			if outputFormat == outputJSON {
				if err := writeJSON(stdout, decision); err != nil {
					return err
				}
			} else if err := writeDecisionTable(stdout, decision); err != nil {
				return err
			}

			switch decision.Verdict {
			case stateintel.VerdictAllow:
				return nil
			case stateintel.VerdictDeny:
				return exitCodeError{code: exitDeny}
			default:
				return exitCodeError{code: exitReviewOrError}
			}
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&intentFile, "file", "f", "", "path to the intent document (JSON or YAML, required)")
	flags.StringVarP(&stateFile, "state", "s", "", "path to the state snapshot document (JSON or YAML, required)")
	flags.StringVarP(&authorityFile, "authority", "a", "", "path to authority evidence (JSON or YAML signer document)")
	flags.StringVarP(&outputFormat, "output", "o", outputTable, "output format: table or json")
	flags.StringVar(&nowFlag, "now", "", "optional RFC3339 evaluation timestamp recorded in the decision (excluded from digests)")
	flags.IntVar(&reviewThreshold, "review-threshold", 0, "risk score at which a decision becomes REVIEW (0 selects the default)")
	flags.IntVar(&denyThreshold, "deny-threshold", 0, "risk score at which a decision becomes DENY (0 selects the default)")
	flags.IntVar(&maxEffects, "max-effects", 0, "maximum number of proposed effects (0 selects the default)")
	flags.BoolVar(&allowUnauthorized, "allow-unauthorized", false, "allow intents that declare no authority requirements (scored as high risk)")
	flags.StringSliceVar(&protectedPrefixes, "protected-prefix", nil, "key prefix that intents must never write; may be repeated")
	_ = cmd.MarkFlagRequired("file")
	_ = cmd.MarkFlagRequired("state")
	return cmd
}
