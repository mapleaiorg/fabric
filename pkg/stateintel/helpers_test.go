// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// readTestdata reads a file from the package testdata directory.
func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return data
}

// decodeTestdataIntent decodes and validates a testdata intent.
func decodeTestdataIntent(t *testing.T, name string) *Intent {
	t.Helper()
	intent, err := DecodeIntent(readTestdata(t, name))
	require.NoError(t, err)
	require.NoError(t, intent.Validate())
	return intent
}

// decodeTestdataState decodes a testdata state snapshot.
func decodeTestdataState(t *testing.T, name string) *StateSnapshot {
	t.Helper()
	state, err := DecodeState(readTestdata(t, name))
	require.NoError(t, err)
	return state
}

// decodeTestdataSigners decodes testdata authority evidence.
func decodeTestdataSigners(t *testing.T, name string) []Signer {
	t.Helper()
	signers, err := DecodeSigners(readTestdata(t, name))
	require.NoError(t, err)
	return signers
}

// reasonCodes returns the codes of the decision reasons in order.
func reasonCodes(decision *Decision) []ReasonCode {
	codes := make([]ReasonCode, 0, len(decision.Reasons))
	for _, reason := range decision.Reasons {
		codes = append(codes, reason.Code)
	}
	return codes
}

// severities returns the severities of the decision reasons in order.
func severities(decision *Decision) []Severity {
	out := make([]Severity, 0, len(decision.Reasons))
	for _, reason := range decision.Reasons {
		out = append(out, reason.Severity)
	}
	return out
}

// problemFields returns the fields of the problems in order.
func problemFields(problems []Problem) []string {
	fields := make([]string, 0, len(problems))
	for _, problem := range problems {
		fields = append(fields, problem.Field)
	}
	return fields
}
