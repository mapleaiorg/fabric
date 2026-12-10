// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/mapleaiorg/fabric/pkg/stateintel"
)

// Output formats accepted by the -o/--output flag of the intel subcommands.
const (
	outputJSON  = "json"
	outputTable = "table"
)

// validateOutputFormat rejects unknown output formats.
func validateOutputFormat(format string) error {
	switch format {
	case outputJSON, outputTable:
		return nil
	default:
		return fmt.Errorf("unsupported output format %q (supported: json, table)", format)
	}
}

// writeJSON writes v as indented JSON followed by a newline.
func writeJSON(w io.Writer, v any) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

// writeDecisionTable renders a decision for humans.
func writeDecisionTable(w io.Writer, decision *stateintel.Decision) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "Intent:\t%s\n", decision.IntentID)
	fmt.Fprintf(tw, "Channel:\t%s\n", decision.Channel)
	fmt.Fprintf(tw, "Verdict:\t%s\n", decision.Verdict)
	fmt.Fprintf(tw, "Risk score:\t%d/%d\n", decision.RiskScore, stateintel.MaxRiskScore)
	fmt.Fprintf(tw, "Intent digest:\t%s\n", decision.IntentDigest)
	fmt.Fprintf(tw, "State digest:\t%s\n", decision.StateDigest)
	fmt.Fprintf(tw, "Policy:\treview >= %d, deny >= %d, max effects %d, allow unauthorised %t\n",
		decision.Policy.ReviewRiskThreshold,
		decision.Policy.DenyRiskThreshold,
		decision.Policy.MaxEffects,
		decision.Policy.AllowUnauthorized,
	)
	if decision.EvaluatedAt != nil {
		fmt.Fprintf(tw, "Evaluated at:\t%s\n", decision.EvaluatedAt.Format("2006-01-02T15:04:05Z07:00"))
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	reasonTable := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(reasonTable, "SEVERITY\tCODE\tSUBJECT\tMESSAGE")
	for _, reason := range decision.Reasons {
		subject := reason.Subject
		if subject == "" {
			subject = "-"
		}
		fmt.Fprintf(reasonTable, "%s\t%s\t%s\t%s\n", reason.Severity, reason.Code, subject, reason.Message)
	}
	return reasonTable.Flush()
}

// writeLintTable renders lint findings for humans. When there are no findings it
// prints an explicit OK line so that success is obvious in a terminal.
func writeLintTable(w io.Writer, report lintReport) error {
	if len(report.Problems) == 0 {
		_, err := fmt.Fprintf(w, "OK: intent %q is structurally valid; no lint problems found\n", report.IntentID)
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintf(tw, "Intent:\t%s\n", report.IntentID)
	fmt.Fprintf(tw, "Problems:\t%d (%d fatal)\n", len(report.Problems), report.FatalCount)
	fmt.Fprintln(tw, "SEVERITY\tFIELD\tMESSAGE")
	for _, problem := range report.Problems {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", problem.Severity, problem.Field, problem.Message)
	}
	return tw.Flush()
}

// lintReport is the machine-readable form of `maple intel lint` output.
type lintReport struct {
	IntentID   string               `json:"intentId"`
	Valid      bool                 `json:"valid"`
	FatalCount int                  `json:"fatalCount"`
	Problems   []stateintel.Problem `json:"problems"`
}

// digestReport is the machine-readable form of `maple intel digest` output.
type digestReport struct {
	IntentID   string `json:"intentId"`
	APIVersion string `json:"apiVersion"`
	Digest     string `json:"digest"`
}

// normalizeProblems returns a non-nil problem slice so that JSON output always
// contains an array.
func normalizeProblems(problems []stateintel.Problem) []stateintel.Problem {
	if problems == nil {
		return []stateintel.Problem{}
	}
	return problems
}

// summarizeCounts returns the number of problems with the given severity.
func summarizeCounts(problems []stateintel.Problem) (fatal, warning, info int) {
	for _, problem := range problems {
		switch problem.Severity {
		case stateintel.SeverityFatal:
			fatal++
		case stateintel.SeverityWarning:
			warning++
		default:
			info++
		}
	}
	return fatal, warning, info
}
