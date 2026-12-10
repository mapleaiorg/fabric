// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestTestdataGoldenDecisions pins the decisions produced for the sample
// documents under the default policy. These fixtures double as the CLI
// walkthrough examples in docs/source/state-intelligence.md.
func TestTestdataGoldenDecisions(t *testing.T) {
	state := decodeTestdataState(t, "state.json")
	signers := decodeTestdataSigners(t, "signers.yaml")
	evaluator := NewDefaultEvaluator()

	testCases := []struct {
		intentFile string
		verdict    Verdict
		risk       int
	}{
		{"intent_transfer.yaml", VerdictAllow, 20},
		{"intent_readonly.json", VerdictAllow, 0},
		{"intent_review.yaml", VerdictReview, 45},
		{"intent_deny.yaml", VerdictDeny, 20},
	}
	for _, tc := range testCases {
		t.Run(tc.intentFile, func(t *testing.T) {
			intent := decodeTestdataIntent(t, tc.intentFile)
			first, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
			require.NoError(t, err)
			second, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
			require.NoError(t, err)

			require.Equal(t, tc.verdict, first.Verdict)
			require.Equal(t, tc.risk, first.RiskScore)

			firstDigest, err := first.Digest()
			require.NoError(t, err)
			secondDigest, err := second.Digest()
			require.NoError(t, err)
			require.Equal(t, firstDigest, secondDigest)

			// Re-decoding the same document yields the same intent digest.
			redecoded := decodeTestdataIntent(t, tc.intentFile)
			redecodedDigest, err := redecoded.Digest()
			require.NoError(t, err)
			decodedDigest, err := intent.Digest()
			require.NoError(t, err)
			require.Equal(t, decodedDigest, redecodedDigest)
		})
	}
}

func TestTestdataInvalidIntentLint(t *testing.T) {
	intent, err := DecodeIntent(readTestdata(t, "intent_invalid.yaml"))
	require.NoError(t, err)
	problems := Lint(intent)
	require.NotEmpty(t, problems)

	var fatalFields, warningFields []string
	for _, problem := range problems {
		switch problem.Severity {
		case SeverityFatal:
			fatalFields = append(fatalFields, problem.Field)
		case SeverityWarning:
			warningFields = append(warningFields, problem.Field)
		}
	}
	require.Equal(t, []string{
		"channel",
		"preconditions[0].op",
		"preconditions[1].value",
		"preconditions[2].value",
		"effects[0].value",
		"authority.quorum",
	}, fatalFields)
	require.Equal(t, []string{
		"preconditions[0].key",
		"preconditions[1].key",
		"preconditions[2].key",
		"effects[0].key",
		"authority.requiredMSPs",
	}, warningFields)

	// The sample is intentionally invalid, so validation and hashing must fail.
	require.Error(t, intent.Validate())
	_, err = intent.Digest()
	require.Error(t, err)
}
