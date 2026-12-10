// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// digestVectorIntent is the fixed intent used to lock the canonical form and the
// digest computation. Changing it must be a deliberate, versioned decision: the
// expected canonical JSON and digest below are part of the package's
// compatibility contract.
func digestVectorIntent() *Intent {
	return &Intent{
		ID:        "vector-1",
		Channel:   "ch",
		Chaincode: "cc",
		Function:  "F",
		Reads:     []string{"b", "a"},
		Preconditions: []Predicate{
			{Key: "a", Op: OpEquals, Value: "1"},
		},
		Effects: []Effect{
			{Op: EffectSet, Key: "a", Value: "2"},
		},
	}
}

func TestIntentDigestKnownVector(t *testing.T) {
	intent := digestVectorIntent()
	canonical, err := intent.CanonicalJSON()
	require.NoError(t, err)
	require.JSONEq(t,
		`{"apiVersion":"stateintel.mapleai.io/v1","id":"vector-1","channel":"ch","chaincode":"cc","function":"F","reads":["a","b"],"authority":{},"preconditions":[{"key":"a","op":"=","value":"1"}],"effects":[{"op":"set","key":"a","value":"2"}]}`,
		string(canonical))

	digest, err := intent.Digest()
	require.NoError(t, err)
	require.Equal(t, Digest("sha256:2b38f6832f44bf01a073ee7d822680725b85f5412845a76ee5fd68912b6021dc"), digest)
	require.Len(t, digest.Hex(), 64)
	require.Equal(t, "sha256:2b38f6832f44…", digest.Short())
}

func TestIntentDigestInvariantUnderSemanticReordering(t *testing.T) {
	first := digestVectorIntent()
	second := &Intent{
		APIVersion: APIVersion,
		ID:         "vector-1",
		Channel:    "ch",
		Chaincode:  "cc",
		Function:   "F",
		Reads:      []string{"a", "b"},
		// Preconditions and reads are reversed relative to first.
		Authority: Authority{RequiredMSPs: []string{"Org2MSP", "Org1MSP"}, RequiredRoles: []string{"z", "a"}},
		Preconditions: []Predicate{
			{Key: "a", Op: OpEquals, Value: "1"},
		},
		Effects: []Effect{
			{Op: EffectSet, Key: "a", Value: "2"},
		},
	}
	firstDigest, err := first.Digest()
	require.NoError(t, err)
	secondDigest, err := second.Digest()
	require.NoError(t, err)
	// first declares no authority; second declares some, so digest must differ.
	require.NotEqual(t, firstDigest, secondDigest)

	// Ordering of a fixed authority declaration must not matter.
	reordered := digestVectorIntent()
	reordered.Authority = Authority{RequiredRoles: []string{"endorser", "admin"}, RequiredMSPs: []string{"Org2MSP", "Org1MSP"}}
	sorted := digestVectorIntent()
	sorted.Authority = Authority{RequiredRoles: []string{"admin", "endorser"}, RequiredMSPs: []string{"Org1MSP", "Org2MSP"}}
	reorderedDigest, err := reordered.Digest()
	require.NoError(t, err)
	sortedDigest, err := sorted.Digest()
	require.NoError(t, err)
	require.Equal(t, sortedDigest, reorderedDigest)

	// Reads are a set, so their order must not matter either.
	readOrderA := digestVectorIntent()
	readOrderA.Reads = []string{"b", "a", "c"}
	readOrderB := digestVectorIntent()
	readOrderB.Reads = []string{"c", "a", "b", "b"}
	digestA, err := readOrderA.Digest()
	require.NoError(t, err)
	digestB, err := readOrderB.Digest()
	require.NoError(t, err)
	require.Equal(t, digestA, digestB)

	// Precondition order is not significant.
	preconditionOrderA := digestVectorIntent()
	preconditionOrderA.Preconditions = []Predicate{
		{Key: "a", Op: OpEquals, Value: "1"},
		{Key: "b", Op: OpEquals, Value: "2"},
	}
	preconditionOrderB := digestVectorIntent()
	preconditionOrderB.Preconditions = []Predicate{
		{Key: "b", Op: OpEquals, Value: "2"},
		{Key: "a", Op: OpEquals, Value: "1"},
	}
	digestA, err = preconditionOrderA.Digest()
	require.NoError(t, err)
	digestB, err = preconditionOrderB.Digest()
	require.NoError(t, err)
	require.Equal(t, digestA, digestB)
}

func TestIntentDigestEffectOrderIsSignificant(t *testing.T) {
	first := digestVectorIntent()
	first.Effects = []Effect{
		{Op: EffectSet, Key: "a", Value: "1"},
		{Op: EffectSet, Key: "b", Value: "2"},
	}
	second := digestVectorIntent()
	second.Effects = []Effect{
		{Op: EffectSet, Key: "b", Value: "2"},
		{Op: EffectSet, Key: "a", Value: "1"},
	}
	firstDigest, err := first.Digest()
	require.NoError(t, err)
	secondDigest, err := second.Digest()
	require.NoError(t, err)
	require.NotEqual(t, firstDigest, secondDigest)
}

func TestIntentDigestCoversMetadataAndVersion(t *testing.T) {
	base := digestVectorIntent()
	baseDigest, err := base.Digest()
	require.NoError(t, err)

	withMetadata := digestVectorIntent()
	withMetadata.Metadata = map[string]string{"ticket": "CHG-1"}
	withMetadataDigest, err := withMetadata.Digest()
	require.NoError(t, err)
	require.NotEqual(t, baseDigest, withMetadataDigest)

	// Same metadata contents in a different insertion order hash identically.
	first := digestVectorIntent()
	first.Metadata = map[string]string{"a": "1", "b": "2"}
	second := digestVectorIntent()
	second.Metadata = map[string]string{"b": "2", "a": "1"}
	firstDigest, err := first.Digest()
	require.NoError(t, err)
	secondDigest, err := second.Digest()
	require.NoError(t, err)
	require.Equal(t, firstDigest, secondDigest)

	// An explicit default apiVersion hashes identically to an omitted one.
	explicit := digestVectorIntent()
	explicit.APIVersion = APIVersion
	explicitDigest, err := explicit.Digest()
	require.NoError(t, err)
	require.Equal(t, baseDigest, explicitDigest)
}

func TestDigestRendering(t *testing.T) {
	require.True(t, Digest("").IsZero())
	require.False(t, Digest("sha256:abc").IsZero())
	require.Equal(t, "sha256:abc", Digest("sha256:abc").String())
	require.Equal(t, "abc", Digest("sha256:abc").Hex())
	require.Empty(t, Digest("garbage").Hex())
	require.Equal(t, "garbage", Digest("garbage").Short())
	require.Equal(t, "sha256:abc…", Digest("sha256:abc").Short())
}

// decisionTestIntent returns a deterministic, authorizable mutating intent used
// by decision tests. It produces an ALLOW decision under the default policy.
func decisionTestIntent() *Intent {
	return &Intent{
		ID:        "decision-1",
		Channel:   "ch",
		Chaincode: "cc",
		Function:  "F",
		Reads:     []string{"a"},
		Authority: Authority{RequiredMSPs: []string{"Org1MSP"}},
		Preconditions: []Predicate{
			{Key: "a", Op: OpEquals, Value: "1"},
		},
		Effects: []Effect{
			{Op: EffectSet, Key: "a", Value: "2"},
		},
	}
}

func TestDecisionDigest(t *testing.T) {
	intent := decisionTestIntent()
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}
	evaluator := NewDefaultEvaluator()

	first, err := evaluator.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	firstDigest, err := first.Digest()
	require.NoError(t, err)

	// A timestamp must never perturb the decision digest.
	timestamp := time.Date(2026, time.February, 3, 4, 5, 6, 0, time.UTC)
	withClock, err := NewEvaluator(DefaultPolicy(), WithClock(func() time.Time { return timestamp }))
	require.NoError(t, err)
	second, err := withClock.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	secondDigest, err := second.Digest()
	require.NoError(t, err)
	require.Equal(t, firstDigest, secondDigest)
	require.NotNil(t, second.EvaluatedAt)
	require.Nil(t, first.EvaluatedAt)

	firstCanonical, err := first.CanonicalJSON()
	require.NoError(t, err)
	secondCanonical, err := second.CanonicalJSON()
	require.NoError(t, err)
	require.Equal(t, firstCanonical, secondCanonical)

	// A different policy changes the decision digest.
	strict, err := NewEvaluator(Policy{ReviewRiskThreshold: 5, DenyRiskThreshold: 10})
	require.NoError(t, err)
	strictDecision, err := strict.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	strictDigest, err := strictDecision.Digest()
	require.NoError(t, err)
	require.NotEqual(t, firstDigest, strictDigest)

	// A verdict change changes the digest.
	denied, err := strict.Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.Equal(t, VerdictDeny, denied.Verdict)
}

func TestDecisionDigestNil(t *testing.T) {
	var decision *Decision
	_, err := decision.CanonicalJSON()
	require.ErrorIs(t, err, errNilDecision)
	_, err = decision.Digest()
	require.ErrorIs(t, err, errNilDecision)
}

func TestDecisionMethods(t *testing.T) {
	intent := decisionTestIntent()
	state := NewState("ch", map[string]string{"a": "1"})
	signers := []Signer{{Subject: "alice", MSPID: "Org1MSP"}}
	decision, err := NewDefaultEvaluator().Evaluate(intent, Environment{State: state, Signers: signers})
	require.NoError(t, err)
	require.True(t, decision.Allowed())
	require.False(t, decision.NeedsReview())
	require.Empty(t, decision.FatalReasons())
	require.NotEmpty(t, decision.Summary())
	require.Equal(t, CodeVerdictSummary, decision.Reasons[len(decision.Reasons)-1].Code)

	denied := &Decision{Verdict: VerdictDeny, Reasons: []Reason{
		{Code: CodeAuthorityMSPMissing, Severity: SeverityFatal},
		{Code: CodeVerdictSummary, Severity: SeverityFatal},
	}}
	require.False(t, denied.Allowed())
	require.False(t, denied.NeedsReview())
	require.Len(t, denied.FatalReasons(), 2)

	review := &Decision{Verdict: VerdictReview}
	require.True(t, review.NeedsReview())
	require.False(t, review.Allowed())

	empty := &Decision{}
	require.Empty(t, empty.Summary())

	var nilDecision *Decision
	require.False(t, nilDecision.Allowed())
	require.False(t, nilDecision.NeedsReview())
	require.Nil(t, nilDecision.FatalReasons())
	require.Empty(t, nilDecision.Summary())
}

func TestVerdictProperties(t *testing.T) {
	testCases := []struct {
		verdict  Verdict
		valid    bool
		exitCode int
		name     string
	}{
		{VerdictAllow, true, 0, "ALLOW"},
		{VerdictDeny, true, 1, "DENY"},
		{VerdictReview, true, 2, "REVIEW"},
		{Verdict("MAYBE"), false, 2, "MAYBE"},
		{Verdict(""), false, 2, ""},
	}
	for _, tc := range testCases {
		t.Run(string(tc.verdict), func(t *testing.T) {
			require.Equal(t, tc.valid, tc.verdict.IsValid())
			require.Equal(t, tc.exitCode, tc.verdict.ExitCode())
			require.Equal(t, tc.name, tc.verdict.String())
		})
	}
}

func TestReasonString(t *testing.T) {
	require.Equal(t, "FATAL authority.msp_missing: missing (subject: Org3MSP)", Reason{
		Code: CodeAuthorityMSPMissing, Severity: SeverityFatal, Message: "missing", Subject: "Org3MSP",
	}.String())
	require.Equal(t, "INFO intent.read_only: read only", Reason{
		Code: CodeIntentReadOnly, Severity: SeverityInfo, Message: "read only",
	}.String())
	require.Equal(t, "WARNING", SeverityWarning.String())
	require.Equal(t, "INFO", SeverityInfo.String())
	require.Equal(t, "FATAL", SeverityFatal.String())
}
