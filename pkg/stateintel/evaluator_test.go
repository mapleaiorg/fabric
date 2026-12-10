// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEvaluateSampleVerdicts(t *testing.T) {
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
			decision, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
			require.NoError(t, err)
			require.Equal(t, tc.verdict, decision.Verdict)
			require.Equal(t, tc.risk, decision.RiskScore)
			require.Equal(t, tc.verdict.ExitCode(), decision.Verdict.ExitCode())
			require.NotEmpty(t, decision.Reasons)
			require.Equal(t, CodeVerdictSummary, decision.Reasons[len(decision.Reasons)-1].Code)
			require.False(t, decision.IntentDigest.IsZero())
			require.False(t, decision.StateDigest.IsZero())
			require.Equal(t, intent.ReadSet(), decision.ReadSet)
			require.Equal(t, DefaultPolicy(), decision.Policy)
		})
	}
}

func TestEvaluateTransferDecisionContent(t *testing.T) {
	intent := decodeTestdataIntent(t, "intent_transfer.yaml")
	state := decodeTestdataState(t, "state.json")
	signers := decodeTestdataSigners(t, "signers.yaml")

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.True(t, decision.Allowed())
	require.Equal(t, []ReasonCode{
		CodeAuthoritySatisfied,
		CodePreconditionSatisfied,
		CodePreconditionSatisfied,
		CodePreconditionSatisfied,
		CodePreconditionSatisfied,
		CodePolicyRiskFactors,
		CodeVerdictSummary,
	}, reasonCodes(decision))
	require.Equal(t, []Severity{
		SeverityInfo, SeverityInfo, SeverityInfo, SeverityInfo, SeverityInfo, SeverityInfo, SeverityInfo,
	}, severities(decision))

	require.Equal(t,
		"ALLOW: 0 fatal, 0 warning, 6 info finding(s); risk 20/100 (review >= 40, deny >= 80)",
		decision.Summary())

	intentDigest, err := intent.Digest()
	require.NoError(t, err)
	require.Equal(t, intentDigest, decision.IntentDigest)
	stateDigest, err := state.Digest()
	require.NoError(t, err)
	require.Equal(t, stateDigest, decision.StateDigest)

	riskReason := decision.Reasons[5]
	require.Equal(t, CodePolicyRiskFactors, riskReason.Code)
	require.Contains(t, riskReason.Message, "mutating intent +10")
	require.Contains(t, riskReason.Message, "effect breadth (2 effects) +10")
}

func TestEvaluateReviewDecisionContent(t *testing.T) {
	intent := decodeTestdataIntent(t, "intent_review.yaml")
	state := decodeTestdataState(t, "state.json")
	signers := decodeTestdataSigners(t, "signers.yaml")

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.True(t, decision.NeedsReview())
	require.Equal(t, VerdictReview, decision.Verdict)
	require.Equal(t, 45, decision.RiskScore)
	require.Equal(t, []ReasonCode{
		CodeAuthoritySatisfied,
		CodePolicyRiskFactors,
		CodePolicyRiskReview,
		CodeVerdictSummary,
	}, reasonCodes(decision))
	require.Contains(t, decision.Reasons[1].Message, "no preconditions +10")
	require.Contains(t, decision.Summary(), "REVIEW")
}

func TestEvaluateDenyDecisionContent(t *testing.T) {
	intent := decodeTestdataIntent(t, "intent_deny.yaml")
	state := decodeTestdataState(t, "state.json")
	signers := decodeTestdataSigners(t, "signers.yaml")

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Equal(t, []ReasonCode{
		CodeAuthorityMSPMissing,
		CodeAuthorityRoleMissing,
		CodeAuthorityQuorumUnmet,
		CodePreconditionSatisfied,
		CodePreconditionSatisfied,
		CodePolicyRiskFactors,
		CodeVerdictSummary,
	}, reasonCodes(decision))
	require.Len(t, decision.FatalReasons(), 4, "three authority findings plus the summary")
	require.Equal(t, SeverityFatal, decision.Reasons[len(decision.Reasons)-1].Severity)
	require.Contains(t, decision.Summary(), "DENY: 3 fatal")
}

func TestEvaluateMissingReadSetKey(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a", "missing.key"}
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Contains(t, reasonCodes(decision), CodeStateReadMissing)
}

func TestEvaluateAbsentReadSetKeyIsAllowedWhenAssertedAbsent(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a", "optional.key"}
	intent.Preconditions = append(intent.Preconditions,
		Predicate{Key: "optional.key", Op: OpAbsent})
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictAllow, decision.Verdict)
	require.NotContains(t, reasonCodes(decision), CodeStateReadMissing)
}

func TestEvaluateChannelMismatch(t *testing.T) {
	intent := decisionTestIntent()
	state := NewState("otherchannel", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Equal(t, CodeStateChannelMismatch, decision.Reasons[0].Code)
	require.Equal(t, SeverityFatal, decision.Reasons[0].Severity)
}

func TestEvaluatePolicyEscalation(t *testing.T) {
	intent := decisionTestIntent()
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}
	env := Environment{State: state, Signers: signers}

	testCases := []struct {
		name     string
		policy   Policy
		verdict  Verdict
		risk     int
		wantCode ReasonCode
	}{
		{"default allow", DefaultPolicy(), VerdictAllow, 15, ""},
		{"review band", Policy{ReviewRiskThreshold: 10, DenyRiskThreshold: 20}, VerdictReview, 15, CodePolicyRiskReview},
		{"deny band", Policy{ReviewRiskThreshold: 5, DenyRiskThreshold: 10}, VerdictDeny, 15, CodePolicyRiskDeny},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			evaluator, err := NewEvaluator(tc.policy)
			require.NoError(t, err)
			decision, err := evaluator.Evaluate(intent, env)
			require.NoError(t, err)
			require.Equal(t, tc.verdict, decision.Verdict)
			require.Equal(t, tc.risk, decision.RiskScore)
			require.Equal(t, tc.policy.ReviewRiskThreshold, decision.Policy.ReviewRiskThreshold)
			if tc.wantCode == "" {
				require.NotContains(t, reasonCodes(decision), CodePolicyRiskReview)
				require.NotContains(t, reasonCodes(decision), CodePolicyRiskDeny)
				return
			}
			require.Contains(t, reasonCodes(decision), tc.wantCode)
		})
	}
}

func TestEvaluateEffectsLimit(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a", "b"}
	intent.Effects = []Effect{
		{Op: EffectSet, Key: "a", Value: "2"},
		{Op: EffectSet, Key: "b", Value: "3"},
	}
	evaluator, err := NewEvaluator(Policy{MaxEffects: 1})
	require.NoError(t, err)
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := evaluator.Evaluate(intent, Environment{
		State:   NewState("ch", map[string]string{"a": "1", "b": "3"}),
		Signers: signers,
	})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Contains(t, reasonCodes(decision), CodePolicyEffectsLimit)
}

func TestEvaluateProtectedKey(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a", "system.audit"}
	intent.Effects = append(intent.Effects, Effect{Op: EffectSet, Key: "system.audit", Value: "x"})
	evaluator, err := NewEvaluator(Policy{ProtectedKeyPrefixes: []string{"system."}})
	require.NoError(t, err)
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := evaluator.Evaluate(intent, Environment{
		State:   NewState("ch", map[string]string{"a": "1"}),
		Signers: signers,
	})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Contains(t, reasonCodes(decision), CodePolicyProtectedKey)
}

func TestEvaluateUnscopedAndDuplicateEffects(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a"}
	intent.Effects = []Effect{
		{Op: EffectSet, Key: "a", Value: "2"},
		{Op: EffectSet, Key: "a", Value: "3"},
		{Op: EffectSet, Key: "unscoped.key", Value: "x"},
	}
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{
		State:   NewState("ch", map[string]string{"a": "1"}),
		Signers: signers,
	})
	require.NoError(t, err)
	require.Equal(t, VerdictAllow, decision.Verdict)
	require.Equal(t, 35, decision.RiskScore)
	require.Equal(t, []ReasonCode{
		CodeAuthoritySatisfied,
		CodePreconditionSatisfied,
		CodeEffectDuplicate,
		CodeEffectUnscoped,
		CodePolicyRiskFactors,
		CodeVerdictSummary,
	}, reasonCodes(decision))
	require.Contains(t, decision.Reasons[4].Message, "unscoped effects (1) +5")
	require.Contains(t, decision.Reasons[4].Message, "duplicate effects (1) +5")
}

func TestEvaluateDeleteEffectsRisk(t *testing.T) {
	intent := decisionTestIntent()
	intent.Reads = []string{"a", "b"}
	intent.Effects = []Effect{
		{Op: EffectSet, Key: "a", Value: "2"},
		{Op: EffectDelete, Key: "b"},
	}
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{
		State:   NewState("ch", map[string]string{"a": "1", "b": "2"}),
		Signers: signers,
	})
	require.NoError(t, err)
	require.Equal(t, VerdictAllow, decision.Verdict)
	// 10 base + 10 breadth + 15 delete = 35.
	require.Equal(t, 35, decision.RiskScore)
	require.Contains(t, decision.Reasons[len(decision.Reasons)-2].Message, "delete effects (1 deletes) +15")
}

func TestEvaluateRiskScoreCap(t *testing.T) {
	intent := &Intent{
		ID:        "risky",
		Channel:   "ch",
		Chaincode: "cc",
		Function:  "F",
		Reads:     []string{"k1", "k2", "k3", "k4", "k5", "k6", "k7", "k8", "k9", "k10"},
		Effects: []Effect{
			{Op: EffectSet, Key: "k1", Value: "1"},
			{Op: EffectSet, Key: "k2", Value: "1"},
			{Op: EffectSet, Key: "k3", Value: "1"},
			{Op: EffectSet, Key: "k4", Value: "1"},
			{Op: EffectSet, Key: "k5", Value: "1"},
			{Op: EffectDelete, Key: "k6"},
			{Op: EffectDelete, Key: "k7"},
			{Op: EffectDelete, Key: "k8"},
			{Op: EffectDelete, Key: "k9"},
			{Op: EffectDelete, Key: "k10"},
		},
	}
	evaluator, err := NewEvaluator(Policy{AllowUnauthorized: true, MaxEffects: 100})
	require.NoError(t, err)
	state := NewState("ch", map[string]string{
		"k1": "0", "k2": "0", "k3": "0", "k4": "0", "k5": "0",
		"k6": "0", "k7": "0", "k8": "0", "k9": "0", "k10": "0",
	})
	decision, err := evaluator.Evaluate(intent, Environment{State: state})
	require.NoError(t, err)
	require.Equal(t, MaxRiskScore, decision.RiskScore)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Contains(t, reasonCodes(decision), CodePolicyRiskDeny)
	require.Contains(t, reasonCodes(decision), CodeAuthorityNoneDeclared)
}

func TestEvaluateUnauthorizedMutation(t *testing.T) {
	intent := &Intent{
		ID:        "unauthorized",
		Channel:   "ch",
		Chaincode: "cc",
		Function:  "F",
		Reads:     []string{"a"},
		Preconditions: []Predicate{
			{Key: "a", Op: OpEquals, Value: "1"},
		},
		Effects: []Effect{{Op: EffectSet, Key: "a", Value: "2"}},
	}
	state := NewState("ch", map[string]string{"a": "1"})

	t.Run("denied by default", func(t *testing.T) {
		decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state})
		require.NoError(t, err)
		require.Equal(t, VerdictDeny, decision.Verdict)
		require.Equal(t, CodeAuthorityNoneDeclared, decision.Reasons[0].Code)
		require.Equal(t, SeverityFatal, decision.Reasons[0].Severity)
	})

	t.Run("scored when policy allows", func(t *testing.T) {
		evaluator, err := NewEvaluator(Policy{AllowUnauthorized: true})
		require.NoError(t, err)
		decision, err := evaluator.Evaluate(intent, Environment{State: state})
		require.NoError(t, err)
		// 10 base + 5 breadth + 40 unauthorised = 55 -> REVIEW under defaults.
		require.Equal(t, 55, decision.RiskScore)
		require.Equal(t, VerdictReview, decision.Verdict)
		require.Equal(t, CodeAuthorityNoneDeclared, decision.Reasons[0].Code)
		require.Equal(t, SeverityWarning, decision.Reasons[0].Severity)
		require.Contains(t, reasonCodes(decision), CodePolicyRiskReview)
	})

	t.Run("read-only intents carry no unauthorised risk", func(t *testing.T) {
		readOnly := &Intent{
			ID:        "readonly",
			Channel:   "ch",
			Chaincode: "cc",
			Function:  "F",
			Reads:     []string{"a"},
			Preconditions: []Predicate{
				{Key: "a", Op: OpEquals, Value: "1"},
			},
		}
		evaluator, err := NewEvaluator(Policy{AllowUnauthorized: true})
		require.NoError(t, err)
		decision, err := evaluator.Evaluate(readOnly, Environment{State: state})
		require.NoError(t, err)
		require.Equal(t, 0, decision.RiskScore)
		require.Equal(t, VerdictAllow, decision.Verdict)
		require.Contains(t, reasonCodes(decision), CodeIntentReadOnly)
	})
}

func TestEvaluateErrors(t *testing.T) {
	valid := decisionTestIntent()
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	t.Run("nil evaluator", func(t *testing.T) {
		var evaluator *Evaluator
		_, err := evaluator.Evaluate(valid, Environment{State: state, Signers: signers})
		require.ErrorContains(t, err, "evaluator")
	})

	t.Run("nil intent", func(t *testing.T) {
		_, err := NewDefaultEvaluator().Evaluate(nil, Environment{State: state})
		require.ErrorContains(t, err, "intent")
	})

	t.Run("invalid intent", func(t *testing.T) {
		invalid := decisionTestIntent()
		invalid.ID = ""
		_, err := NewDefaultEvaluator().Evaluate(invalid, Environment{State: state, Signers: signers})
		var validationErr *ValidationError
		require.ErrorAs(t, err, &validationErr)
	})

	t.Run("nil state", func(t *testing.T) {
		_, err := NewDefaultEvaluator().Evaluate(valid, Environment{Signers: signers})
		require.ErrorContains(t, err, "state")
	})

	t.Run("invalid state", func(t *testing.T) {
		_, err := NewDefaultEvaluator().Evaluate(valid, Environment{State: &StateSnapshot{}, Signers: signers})
		var validationErr *ValidationError
		require.ErrorAs(t, err, &validationErr)
	})

	t.Run("invalid signers", func(t *testing.T) {
		_, err := NewDefaultEvaluator().Evaluate(valid, Environment{
			State:   state,
			Signers: []Signer{{}},
		})
		var validationErr *ValidationError
		require.ErrorAs(t, err, &validationErr)
	})
}

func TestEvaluateClock(t *testing.T) {
	intent := decisionTestIntent()
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}

	fixed := time.Date(2026, time.March, 4, 5, 6, 7, 0, time.FixedZone("UTC+8", 8*60*60))
	evaluator, err := NewEvaluator(DefaultPolicy(), WithClock(func() time.Time { return fixed }))
	require.NoError(t, err)
	decision, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.NotNil(t, decision.EvaluatedAt)
	require.Equal(t, fixed.UTC(), *decision.EvaluatedAt)
	require.Equal(t, time.UTC, decision.EvaluatedAt.Location())

	untimed, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Nil(t, untimed.EvaluatedAt)
}

func TestEvaluateDeterminism(t *testing.T) {
	intent := decodeTestdataIntent(t, "intent_transfer.yaml")
	state := decodeTestdataState(t, "state.json")
	signers := decodeTestdataSigners(t, "signers.yaml")
	evaluator := NewDefaultEvaluator()

	intentCanonical, err := intent.CanonicalJSON()
	require.NoError(t, err)

	var wantDigest Digest
	for attempt := range 20 {
		decision, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
		require.NoError(t, err)
		digest, err := decision.Digest()
		require.NoError(t, err)
		if attempt == 0 {
			wantDigest = digest
			continue
		}
		require.Equal(t, wantDigest, digest)
	}

	// Evaluation must not mutate its inputs.
	afterIntentCanonical, err := intent.CanonicalJSON()
	require.NoError(t, err)
	require.Equal(t, intentCanonical, afterIntentCanonical)

	// Concurrent evaluations produce identical decisions.
	const workers = 16
	digests := make(chan Digest, workers)
	failures := make(chan error, workers)
	var waitGroup sync.WaitGroup
	for range workers {
		waitGroup.Go(func() {
			decision, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
			if err != nil {
				failures <- err
				return
			}
			digest, err := decision.Digest()
			if err != nil {
				failures <- err
				return
			}
			digests <- digest
		})
	}
	waitGroup.Wait()
	close(digests)
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
	for digest := range digests {
		require.Equal(t, wantDigest, digest)
	}
}

func TestEvaluateReasonOrderAcrossPhases(t *testing.T) {
	intent := &Intent{
		ID:        "many-findings",
		Channel:   "wrong-channel",
		Chaincode: "cc",
		Function:  "F",
		Reads:     []string{"asset:A.owner", "missing.declared"},
		Authority: Authority{
			RequiredMSPs:  []string{"Org9MSP"},
			RequiredRoles: []string{"nobody"},
			Quorum:        5,
		},
		Preconditions: []Predicate{
			{Key: "asset:A.owner", Op: OpEquals, Value: "bob"},
			{Key: "extra.key", Op: OpAbsent},
			{Key: "missing.declared", Op: OpExists},
		},
		Effects: []Effect{
			{Op: EffectSet, Key: "asset:A.owner", Value: "carol"},
			{Op: EffectSet, Key: "asset:A.owner", Value: "dave"},
			{Op: EffectSet, Key: "protected.key", Value: "x"},
		},
	}
	state := NewState("supplychain", map[string]string{"asset:A.owner": "alice"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}
	evaluator, err := NewEvaluator(Policy{ProtectedKeyPrefixes: []string{"protected."}})
	require.NoError(t, err)

	decision, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Equal(t, []ReasonCode{
		CodeStateChannelMismatch,
		CodeStateReadMissing,
		CodeAuthorityMSPMissing,
		CodeAuthorityRoleMissing,
		CodeAuthorityQuorumUnmet,
		CodePreconditionFailed,
		CodePreconditionUnscoped,
		CodePreconditionSatisfied,
		CodePreconditionFailed,
		CodeEffectDuplicate,
		CodeEffectUnscoped,
		CodePolicyProtectedKey,
		CodePolicyRiskFactors,
		CodeVerdictSummary,
	}, reasonCodes(decision))
	require.Equal(t, CodeStateReadMissing, decision.Reasons[1].Code)
	require.Equal(t, "missing.declared", decision.Reasons[1].Subject)
	require.Equal(t, CodePolicyProtectedKey, decision.Reasons[len(decision.Reasons)-3].Code)
	require.Equal(t, SeverityFatal, decision.Reasons[len(decision.Reasons)-1].Severity)
}

func TestEvaluateAllowsStatementsForStateChannelMismatch(t *testing.T) {
	// A state snapshot with an empty channel is invalid, so the only way to
	// exercise the mismatch path is with two populated channels; this test
	// documents that a mismatch is a decision, not an error.
	intent := decisionTestIntent()
	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{
		State: NewState("channel-b", map[string]string{"a": "1"}),
	})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, decision.Verdict)
	require.Equal(t, CodeStateChannelMismatch, decision.Reasons[0].Code)
}
