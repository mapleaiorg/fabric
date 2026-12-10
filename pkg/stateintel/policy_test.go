// Copyright MapleAI and contributors 2026.
// SPDX-License-Identifier: Apache-2.0

package stateintel

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultPolicy(t *testing.T) {
	policy := DefaultPolicy()
	require.Equal(t, DefaultReviewRiskThreshold, policy.ReviewRiskThreshold)
	require.Equal(t, DefaultDenyRiskThreshold, policy.DenyRiskThreshold)
	require.Equal(t, DefaultMaxEffects, policy.MaxEffects)
	require.False(t, policy.AllowUnauthorized)
	require.Empty(t, policy.ProtectedKeyPrefixes)
	require.NoError(t, policy.Validate())
	require.NoError(t, Policy{}.Validate())
}

func TestPolicyValidation(t *testing.T) {
	testCases := []struct {
		name      string
		policy    Policy
		wantField string
		wantErr   bool
	}{
		{"zero value uses defaults", Policy{}, "", false},
		{"custom thresholds", Policy{ReviewRiskThreshold: 10, DenyRiskThreshold: 20, MaxEffects: 1}, "", false},
		{"negative review", Policy{ReviewRiskThreshold: -1}, "policy.reviewRiskThreshold", true},
		{"review above max", Policy{ReviewRiskThreshold: MaxRiskScore + 1}, "policy.reviewRiskThreshold", true},
		{"negative deny", Policy{DenyRiskThreshold: -1}, "policy.denyRiskThreshold", true},
		{"deny above max", Policy{DenyRiskThreshold: MaxRiskScore + 1}, "policy.denyRiskThreshold", true},
		{"negative max effects", Policy{MaxEffects: -1}, "policy.maxEffects", true},
		{"review not below deny", Policy{ReviewRiskThreshold: 60, DenyRiskThreshold: 50}, "policy.reviewRiskThreshold", true},
		{"review equal to deny", Policy{ReviewRiskThreshold: 50, DenyRiskThreshold: 50}, "policy.reviewRiskThreshold", true},
		{"empty protected prefix", Policy{ProtectedKeyPrefixes: []string{""}}, "policy.protectedKeyPrefixes[0]", true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.policy.Validate()
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			var validationErr *ValidationError
			require.ErrorAs(t, err, &validationErr)
			require.Equal(t, tc.wantField, validationErr.Problems[0].Field)
		})
	}
}

func TestNewEvaluatorRejectsEmptyProtectedPrefix(t *testing.T) {
	evaluator, err := NewEvaluator(Policy{
		ProtectedKeyPrefixes: []string{"z.", "a.", ""},
	})
	require.Error(t, err)
	require.Nil(t, evaluator)
	var validationErr *ValidationError
	require.ErrorAs(t, err, &validationErr)
	require.Equal(t, "policy.protectedKeyPrefixes[2]", validationErr.Problems[0].Field)
}

func TestNewEvaluatorAppliesDefaultsAndSortsPrefixes(t *testing.T) {
	evaluator, err := NewEvaluator(Policy{
		ProtectedKeyPrefixes: []string{"z.", "a.", "z."},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"a.", "z."}, evaluator.Policy().ProtectedKeyPrefixes)

	zero, err := NewEvaluator(Policy{})
	require.NoError(t, err)
	require.Equal(t, DefaultPolicy(), zero.Policy())

	invalid, err := NewEvaluator(Policy{ReviewRiskThreshold: 90, DenyRiskThreshold: 10})
	require.Error(t, err)
	require.Nil(t, invalid)
}

func TestNewEvaluatorOptions(t *testing.T) {
	var nilOption Option
	evaluator, err := NewEvaluator(DefaultPolicy(), nilOption, WithClock(nil))
	require.NoError(t, err)
	require.Nil(t, evaluator.now)

	fixed := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	evaluator, err = NewEvaluator(DefaultPolicy(), WithClock(func() time.Time { return fixed }))
	require.NoError(t, err)
	require.NotNil(t, evaluator.now)
	require.Equal(t, fixed, evaluator.now())
}

func TestPolicyProtectedPrefix(t *testing.T) {
	policy := Policy{ProtectedKeyPrefixes: []string{"system.", "treasury.locked"}}
	prefix, ok := policy.protectedPrefix("system.audit")
	require.True(t, ok)
	require.Equal(t, "system.", prefix)

	prefix, ok = policy.protectedPrefix("treasury.locked.balance")
	require.True(t, ok)
	require.Equal(t, "treasury.locked", prefix)

	_, ok = policy.protectedPrefix("treasury.balance")
	require.False(t, ok)

	_, ok = policy.protectedPrefix("system")
	require.False(t, ok)
}

func TestEvaluatorPolicyOnNil(t *testing.T) {
	var evaluator *Evaluator
	require.Equal(t, Policy{}, evaluator.Policy())
}
